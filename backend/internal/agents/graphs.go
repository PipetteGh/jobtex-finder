package agents

import (
	"context"
	"fmt"
	"net/url"
	"strings"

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

// DomainRecognition represents a recalled cross-task domain/ATS recognition pattern.
type DomainRecognition struct {
	Domain       string `json:"domain"`
	Employer     string `json:"employer"`
	BestStrategy string `json:"best_strategy"`
	SuccessCount int    `json:"success_count"`
	FailureCount int    `json:"failure_count"`
	LastOutcome  string `json:"last_outcome"`
	LastLesson   string `json:"last_lesson"`
}

func normalizeRecognitionDomain(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = strings.ToLower(u.Hostname())
		}
	}
	s = strings.TrimPrefix(s, "www.")
	if idx := strings.IndexByte(s, '/'); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

// RecognizeDomain performs instant O(1) cross-task pattern recognition for a career site / ATS domain.
func (g *GraphService) RecognizeDomain(ctx context.Context, rawHostOrURL string) (*DomainRecognition, bool) {
	dom := normalizeRecognitionDomain(rawHostOrURL)
	if dom == "" || g == nil || g.store == nil || g.store.Pool == nil {
		return nil, false
	}
	var content string
	var meta map[string]any
	err := g.store.Pool.QueryRow(ctx, `
		SELECT content, COALESCE(metadata, '{}'::jsonb)
		FROM agent_memory
		WHERE scope='domain_pattern' AND memory_key=$1
		LIMIT 1
	`, "domain:"+dom).Scan(&content, &meta)
	if err != nil {
		return nil, false
	}
	rec := &DomainRecognition{
		Domain:     dom,
		LastLesson: content,
	}
	if v, ok := meta["employer"].(string); ok {
		rec.Employer = v
	}
	if v, ok := meta["best_strategy"].(string); ok {
		rec.BestStrategy = v
	}
	if v, ok := meta["last_outcome"].(string); ok {
		rec.LastOutcome = v
	}
	if v, ok := meta["success_count"].(float64); ok {
		rec.SuccessCount = int(v)
	}
	if v, ok := meta["failure_count"].(float64); ok {
		rec.FailureCount = int(v)
	}
	return rec, true
}

// RecordDomainRecognition persists a cross-task learning outcome so future workers recognize the domain on attempt #1.
func (g *GraphService) RecordDomainRecognition(ctx context.Context, taskID, rawHostOrURL, employer, strategy, outcome, lesson string) {
	dom := normalizeRecognitionDomain(rawHostOrURL)
	if dom == "" || g == nil || g.store == nil || g.store.Pool == nil {
		return
	}
	existing, found := g.RecognizeDomain(ctx, dom)
	succ := 0
	fail := 0
	best := strings.TrimSpace(strategy)
	if found && existing != nil {
		succ = existing.SuccessCount
		fail = existing.FailureCount
		if existing.BestStrategy != "" && outcome != "submitted" {
			best = existing.BestStrategy
		}
	}
	if outcome == "submitted" {
		succ++
		if strings.TrimSpace(strategy) != "" {
			best = strings.TrimSpace(strategy)
		}
	} else {
		fail++
	}
	if strings.TrimSpace(lesson) == "" {
		lesson = fmt.Sprintf("Domain %s (%s): outcome=%s via strategy=%s (success=%d, failure=%d)", dom, employer, outcome, best, succ, fail)
	}
	var tid *string
	if strings.TrimSpace(taskID) != "" {
		t := strings.TrimSpace(taskID)
		tid = &t
	}
	g.SaveMemory(ctx, "domain_pattern", tid, "domain:"+dom, lesson, map[string]any{
		"domain":        dom,
		"employer":      strings.TrimSpace(employer),
		"best_strategy": best,
		"success_count": succ,
		"failure_count": fail,
		"last_outcome":  outcome,
	})
}

// RecallMemory queries persistent cross-task agent_memory records by optional scope and keyword.
func (g *GraphService) RecallMemory(ctx context.Context, scope, query string, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	scope = strings.TrimSpace(scope)
	query = strings.TrimSpace(query)
	rows, err := g.store.Pool.Query(ctx, `
		SELECT scope, memory_key, content, COALESCE(metadata, '{}'::jsonb), updated_at
		FROM agent_memory
		WHERE ($1 = '' OR scope = $1)
		  AND ($2 = '' OR memory_key ILIKE '%' || $2 || '%' OR content ILIKE '%' || $2 || '%')
		ORDER BY updated_at DESC
		LIMIT $3
	`, scope, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var sc, mk, content string
		var meta map[string]any
		var ts any
		if rows.Scan(&sc, &mk, &content, &meta, &ts) == nil {
			out = append(out, map[string]any{
				"scope":      sc,
				"memory_key": mk,
				"content":    content,
				"metadata":   meta,
				"updated_at": ts,
			})
		}
	}
	return out, rows.Err()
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

// GetDualGraph returns the ARTEX task-scoped Exploration Graph plus ONLY the Candidate Graph entities anchored to that specific task.
func (g *GraphService) GetDualGraph(ctx context.Context, candidateID, taskID string) (map[string]any, error) {
	candNodes := []map[string]any{}
	candEdges := []map[string]any{}
	expNodes := []map[string]any{}
	expEdges := []map[string]any{}
	anchors := []map[string]any{}

	// Resolve taskID strictly within the current candidate's own tasks (multi-tenant isolation!)
	if taskID == "" && candidateID != "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT id FROM tasks WHERE candidate_id=$1 ORDER BY updated_at DESC LIMIT 1`, candidateID).Scan(&taskID)
	} else if taskID != "" && candidateID != "" {
		var owned bool
		_ = g.store.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1 AND candidate_id=$2)`, taskID, candidateID).Scan(&owned)
		if !owned {
			taskID = ""
		}
	}

	var taskTitle, taskStatus string
	if taskID != "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT name, status FROM tasks WHERE id=$1`, taskID).Scan(&taskTitle, &taskStatus)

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
					expEdges = append(expEdges, map[string]any{"id": id, "source": s, "target": t, "relation": r, "label": r})
				}
			}
		}
		if rows, err := g.store.Pool.Query(ctx, `SELECT id, exploration_node_id, candidate_node_id, anchor_type FROM exploration_anchors WHERE task_id=$1 LIMIT 250`, taskID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, eID, cID, at string
				if rows.Scan(&id, &eID, &cID, &at) == nil {
					anchors = append(anchors, map[string]any{
						"id": id, "source": eID, "target": cID,
						"exploration_node_id": eID, "candidate_node_id": cID,
						"anchor_type": at, "label": at,
					})
				}
			}
		}
		// Include ONLY candidate graph nodes anchored to THIS specific task (never dump global unrelated applications!)
		if candidateID != "" {
			if rows, err := g.store.Pool.Query(ctx, `
				SELECT id, node_type, entity_ref_id, label, properties
				FROM candidate_graph_nodes
				WHERE candidate_id=$1
				  AND (id IN (SELECT candidate_node_id FROM exploration_anchors WHERE task_id=$2) OR node_type='Candidate')
				ORDER BY node_type, label LIMIT 120
			`, candidateID, taskID); err == nil {
				defer rows.Close()
				for rows.Next() {
					var id, nt, ref, lbl string
					var props map[string]any
					if rows.Scan(&id, &nt, &ref, &lbl, &props) == nil {
						candNodes = append(candNodes, map[string]any{"id": id, "graph": "candidate", "node_type": nt, "entity_ref_id": ref, "label": lbl, "properties": props})
					}
				}
			}
			if rows, err := g.store.Pool.Query(ctx, `
				SELECT id, source_node_id, target_node_id, relation
				FROM candidate_graph_edges
				WHERE candidate_id=$1
				  AND source_node_id IN (SELECT candidate_node_id FROM exploration_anchors WHERE task_id=$2 UNION SELECT id FROM candidate_graph_nodes WHERE candidate_id=$1 AND node_type='Candidate')
				  AND target_node_id IN (SELECT candidate_node_id FROM exploration_anchors WHERE task_id=$2 UNION SELECT id FROM candidate_graph_nodes WHERE candidate_id=$1 AND node_type='Candidate')
				LIMIT 250
			`, candidateID, taskID); err == nil {
				defer rows.Close()
				for rows.Next() {
					var id, s, t, r string
					if rows.Scan(&id, &s, &t, &r) == nil {
						candEdges = append(candEdges, map[string]any{"id": id, "source": s, "target": t, "relation": r, "label": r})
					}
				}
			}
		}
	}

	return map[string]any{
		"task_id":           taskID,
		"task_name":         taskTitle,
		"task_status":       taskStatus,
		"candidate_id":      candidateID,
		"candidate_nodes":   candNodes,
		"candidate_edges":   candEdges,
		"exploration_nodes": expNodes,
		"exploration_edges": expEdges,
		"anchors":           anchors,
	}, nil
}

// GetMemoryOverview returns task-scoped summary counts strictly isolated to the current user's candidate & selected task.
func (g *GraphService) GetMemoryOverview(ctx context.Context, candidateID, taskID string) map[string]any {
	if taskID == "" && candidateID != "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT id FROM tasks WHERE candidate_id=$1 ORDER BY updated_at DESC LIMIT 1`, candidateID).Scan(&taskID)
	}
	var cNodes, cEdges, eNodes, eEdges, anchorCnt, memCnt, traceCnt int
	if taskID != "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM candidate_graph_nodes WHERE candidate_id::text=$1 AND (id IN (SELECT candidate_node_id FROM exploration_anchors WHERE task_id=$2) OR node_type='Candidate')`, candidateID, taskID).Scan(&cNodes)
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_nodes WHERE task_id=$1`, taskID).Scan(&eNodes)
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_edges WHERE task_id=$1`, taskID).Scan(&eEdges)
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM exploration_anchors WHERE task_id=$1`, taskID).Scan(&anchorCnt)
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM worker_traces WHERE task_id=$1`, taskID).Scan(&traceCnt)
	}
	if candidateID != "" {
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM candidate_graph_edges WHERE candidate_id::text=$1`, candidateID).Scan(&cEdges)
		_ = g.store.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM agent_memory WHERE scope_id=$1 OR scope_id=$2`, candidateID, taskID).Scan(&memCnt)
	}
	return map[string]any{
		"task_id":            taskID,
		"candidate_nodes":    cNodes,
		"candidate_edges":    cEdges,
		"exploration_nodes":  eNodes,
		"exploration_edges":  eEdges,
		"anchors":            anchorCnt,
		"long_term_memories": memCnt,
		"memories":           memCnt,
		"worker_traces":      traceCnt,
	}
}
