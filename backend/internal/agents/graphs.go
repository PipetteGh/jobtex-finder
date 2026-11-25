package agents

import (
	"context"

	"github.com/jobtex-finder/backend/internal/db"
)

// GraphService manages the Dual-Graph Memory Architecture:
// 1) Candidate & Opportunity Graph (shared)
// 2) Exploration & Execution Graph (per task)
// linked via persistent exploration_anchors.
type GraphService struct {
	store *db.Store
}

func NewGraphService(store *db.Store) *GraphService {
	return &GraphService{store: store}
}

// AddExplorationNode records a reasoning/execution node in a task's Exploration Graph.
func (g *GraphService) AddExplorationNode(ctx context.Context, taskID, nodeType, refID, label, status, workerID string, props map[string]any) string {
	if props == nil {
		props = map[string]any{}
	}
	if status == "" {
		status = "active"
	}
	var id string
	_ = g.store.Pool.QueryRow(ctx, `
		INSERT INTO exploration_nodes (task_id, node_type, entity_ref_id, label, status, worker_id, properties)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id
	`, taskID, nodeType, refID, label, status, workerID, props).Scan(&id)
	return id
}

// AddExplorationEdge connects two nodes in the Exploration Graph.
func (g *GraphService) AddExplorationEdge(ctx context.Context, taskID, srcID, dstID, relation string) {
	if srcID == "" || dstID == "" {
		return
	}
	_, _ = g.store.Pool.Exec(ctx, `
		INSERT INTO exploration_edges (task_id, source_node_id, target_node_id, relation)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
	`, taskID, srcID, dstID, relation)
}

// AnchorToCandidateEntity links an Exploration Graph node to a Candidate & Opportunity Graph node.
func (g *GraphService) AnchorToCandidateEntity(ctx context.Context, taskID, expNodeID, candidateID, candNodeType, candRefID, anchorType string) {
	if expNodeID == "" || candidateID == "" || candRefID == "" {
		return
	}
	var candNodeID string
	if err := g.store.Pool.QueryRow(ctx, `
		SELECT id FROM candidate_graph_nodes WHERE candidate_id=$1 AND node_type=$2 AND entity_ref_id=$3 LIMIT 1
	`, candidateID, candNodeType, candRefID).Scan(&candNodeID); err != nil {
		return
	}
	_, _ = g.store.Pool.Exec(ctx, `
		INSERT INTO exploration_anchors (task_id, exploration_node_id, candidate_node_id, anchor_type)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
	`, taskID, expNodeID, candNodeID, nonEmpty(anchorType, "references"))
}

// SaveMemory writes or updates a shared long-term agent memory entry.
func (g *GraphService) SaveMemory(ctx context.Context, scope string, taskID *string, key, content string, meta map[string]any) {
	if meta == nil {
		meta = map[string]any{}
	}
	_, _ = g.store.Pool.Exec(ctx, `
		INSERT INTO agent_memory (scope, task_id, memory_key, content, metadata, updated_at)
		VALUES ($1,$2,$3,$4,$5,NOW())
		ON CONFLICT (scope, memory_key) DO UPDATE SET content=EXCLUDED.content, metadata=EXCLUDED.metadata, updated_at=NOW()
	`, scope, taskID, key, content, meta)
}

// SearchWorkerTraces lets workers search each other's shared execution traces for reusable observations.
func (g *GraphService) SearchWorkerTraces(ctx context.Context, taskID, query string, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 30
	}
	var rowsQuery string
	var args []any
	if query != "" {
		rowsQuery = `
			SELECT id, worker_id, agent_role, event_type, message, data, created_at
			FROM worker_traces
			WHERE task_id=$1 AND (to_tsvector('english', message) @@ plainto_tsquery('english', $2) OR message ILIKE '%' || $2 || '%')
			ORDER BY created_at DESC LIMIT $3`
		args = []any{taskID, query, limit}
	} else {
		rowsQuery = `
			SELECT id, worker_id, agent_role, event_type, message, data, created_at
			FROM worker_traces WHERE task_id=$1 ORDER BY created_at DESC LIMIT $2`
		args = []any{taskID, limit}
	}
	rows, err := g.store.Pool.Query(ctx, rowsQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id, wid, role, etype, msg string
		var data map[string]any
		var ts any
		if rows.Scan(&id, &wid, &role, &etype, &msg, &data, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "worker_id": wid, "agent_role": role,
				"event_type": etype, "message": msg, "data": data, "created_at": ts,
			})
		}
	}
	return out, rows.Err()
}

// GetDualGraph returns both graphs plus persistent cross-graph anchors for the React Flow visual explorer.
func (g *GraphService) GetDualGraph(ctx context.Context, candidateID, taskID string) (map[string]any, error) {
	candNodes := []map[string]any{}
	candEdges := []map[string]any{}
	expNodes := []map[string]any{}
	expEdges := []map[string]any{}
	anchors := []map[string]any{}

	if candidateID != "" {
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, node_type, entity_ref_id, label, properties FROM candidate_graph_nodes WHERE candidate_id=$1 ORDER BY node_type, label LIMIT 250`, candidateID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, nt, ref, lbl string
				var props map[string]any
				if rows.Scan(&id, &nt, &ref, &lbl, &props) == nil {
					candNodes = append(candNodes, map[string]any{"id": id, "graph": "candidate", "node_type": nt, "entity_ref_id": ref, "label": lbl, "properties": props})
				}
			}
		}
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, source_node_id, target_node_id, relation FROM candidate_graph_edges WHERE candidate_id=$1 LIMIT 400`, candidateID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, s, t, r string
				if rows.Scan(&id, &s, &t, &r) == nil {
					candEdges = append(candEdges, map[string]any{"id": id, "source": s, "target": t, "label": r})
				}
			}
		}
	}

	if taskID == "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT id FROM tasks ORDER BY updated_at DESC LIMIT 1`).Scan(&taskID)
	}
	if taskID != "" {
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, node_type, entity_ref_id, label, status, worker_id, properties FROM exploration_nodes WHERE task_id=$1 ORDER BY created_at ASC LIMIT 250`, taskID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, nt, ref, lbl, st, wid string
				var props map[string]any
				if rows.Scan(&id, &nt, &ref, &lbl, &st, &wid, &props) == nil {
					expNodes = append(expNodes, map[string]any{"id": id, "graph": "exploration", "node_type": nt, "entity_ref_id": ref, "label": lbl, "status": st, "worker_id": wid, "properties": props})
				}
			}
		}
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, source_node_id, target_node_id, relation FROM exploration_edges WHERE task_id=$1 LIMIT 400`, taskID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, s, t, r string
				if rows.Scan(&id, &s, &t, &r) == nil {
					expEdges = append(expEdges, map[string]any{"id": id, "source": s, "target": t, "label": r})
				}
			}
		}
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, exploration_node_id, candidate_node_id, anchor_type FROM exploration_anchors WHERE task_id=$1 LIMIT 250`, taskID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, eID, cID, at string
				if rows.Scan(&id, &eID, &cID, &at) == nil {
					anchors = append(anchors, map[string]any{"id": id, "source": eID, "target": cID, "label": at})
				}
			}
		}
	}

	return map[string]any{
		"task_id":           taskID,
		"candidate_id":      candidateID,
		"candidate_nodes":   candNodes,
		"candidate_edges":   candEdges,
		"exploration_nodes": expNodes,
		"exploration_edges": expEdges,
		"anchors":           anchors,
	}, nil
}

// GetMemoryOverview returns summary counts for both graphs and long-term agent memory.
func (g *GraphService) GetMemoryOverview(ctx context.Context, candidateID string) map[string]any {
	var cNodes, cEdges, eNodes, eEdges, anchorCnt, memCnt, traceCnt int
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM candidate_graph_nodes WHERE ($1='' OR candidate_id::text=$1)`, candidateID).Scan(&cNodes)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM candidate_graph_edges WHERE ($1='' OR candidate_id::text=$1)`, candidateID).Scan(&cEdges)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_nodes`).Scan(&eNodes)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_edges`).Scan(&eEdges)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_anchors`).Scan(&anchorCnt)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM agent_memory`).Scan(&memCnt)
	_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM worker_traces`).Scan(&traceCnt)
	return map[string]any{
		"candidate_nodes":   cNodes,
		"candidate_edges":   cEdges,
		"exploration_nodes": eNodes,
		"exploration_edges": eEdges,
		"anchors":           anchorCnt,
		"memories":          memCnt,
		"worker_traces":     traceCnt,
	}
}
