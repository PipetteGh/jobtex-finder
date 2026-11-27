"use client";

import React, { useEffect, useMemo, useState } from "react";
import { Background, Controls, Edge, MiniMap, Node, Position, ReactFlow } from "@xyflow/react";
import { Network, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { apiFetch } from "@/lib/api";

const CAND_LANE_ORDER: Record<string, number> = {
  Candidate: 0,
  CV: 1,
  Document: 1,
  Employer: 2,
  JobPortal: 2,
  Vacancy: 3,
  Skill: 4,
};

const EXP_LANE_ORDER: Record<string, number> = {
  Goal: 0,
  Observation: 1,
  Intent: 2,
  Fact: 3,
  StrategyPivot: 3,
  Application: 4,
  Evidence: 5,
  Error: 5,
};

function layoutByLane(
  items: any[],
  laneOrder: Record<string, number>,
  startX: number,
  colsPerLane: number,
  colGap: number,
  rowGap: number
) {
  const buckets = new Map<number, any[]>();
  for (const item of items) {
    const lane = laneOrder[item.node_type] ?? 4;
    if (!buckets.has(lane)) buckets.set(lane, []);
    buckets.get(lane)!.push(item);
  }
  const sortedLanes = Array.from(buckets.keys()).sort((a, b) => a - b);
  const placed: Array<{ item: any; x: number; y: number }> = [];
  let curY = 40;
  for (const lane of sortedLanes) {
    const group = buckets.get(lane)!;
    const cols = group.length > 9 ? Math.min(7, Math.max(colsPerLane, Math.ceil(Math.sqrt(group.length)))) : colsPerLane;
    group.forEach((item, idx) => {
      const col = idx % cols;
      const subRow = Math.floor(idx / cols);
      placed.push({
        item,
        x: startX + col * colGap,
        y: curY + subRow * rowGap,
      });
    });
    const rowsUsed = Math.max(1, Math.ceil(group.length / cols));
    curY += rowsUsed * rowGap + 28;
  }
  return placed;
}

export default function GraphExplorerPage() {
  const [graph, setGraph] = useState<any>(null);
  const [overview, setOverview] = useState<any>(null);
  const [tasks, setTasks] = useState<any[]>([]);
  const [taskId, setTaskId] = useState("");
  const [selectedNode, setSelectedNode] = useState<any>(null);
  const [graphFilter, setGraphFilter] = useState<"exploration" | "all" | "candidate">("exploration");
  const [isDark, setIsDark] = useState(false);

  useEffect(() => {
    const syncTheme = () => setIsDark(document.documentElement.classList.contains("dark"));
    syncTheme();
    const obs = new MutationObserver(syncTheme);
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
    return () => obs.disconnect();
  }, []);

  const load = async (tid?: string) => {
    const q = tid ? `?task_id=${tid}` : "";
    const [g, ov, ts] = await Promise.all([
      apiFetch<any>(`/api/memory/graph${q}`).catch(() => null),
      apiFetch<any>(`/api/memory/overview${q}`).catch(() => null),
      apiFetch<{ tasks: any[] }>("/api/tasks").catch(() => ({ tasks: [] })),
    ]);
    setGraph(g);
    setOverview(ov);
    setTasks(ts.tasks || []);
    if (!tid && g?.task_id) {
      setTaskId(g.task_id);
    }
  };

  useEffect(() => {
    load(taskId);
  }, [taskId]);

  const { nodes, edges } = useMemo(() => {
    if (!graph) return { nodes: [] as Node[], edges: [] as Edge[] };
    const nList: Node[] = [];
    const eList: Edge[] = [];
    const candIncluded = new Set<string>();
    const expIncluded = new Set<string>();

    if (graphFilter === "all" || graphFilter === "candidate") {
      const placedCand = layoutByLane(graph.candidate_nodes || [], CAND_LANE_ORDER, 40, 3, 270, 118);
      for (const { item: cn, x, y } of placedCand) {
        const nid = `c-${cn.id}`;
        candIncluded.add(nid);
        nList.push({
          id: nid,
          position: { x, y },
          sourcePosition: Position.Bottom,
          targetPosition: Position.Top,
          data: { label: `[${cn.node_type}] ${cn.label}`, raw: cn, graph: "Candidate Graph" },
          style: isDark
            ? { background: "#0d3b36", color: "#f8fafc", border: "1px solid #14b8a6", borderRadius: 8, fontSize: 11, padding: "8px 10px", width: 240, lineHeight: 1.35 }
            : { background: "#ffffff", color: "#0f172a", border: "1px solid #0d9488", borderLeft: "4px solid #0d9488", borderRadius: 8, fontSize: 11, padding: "8px 10px", width: 240, lineHeight: 1.35, boxShadow: "0 1px 3px rgba(0,0,0,0.06)" },
        });
      }
    }

    if (graphFilter === "all" || graphFilter === "exploration") {
      const startX = graphFilter === "exploration" ? 40 : 1980;
      const placedExp = layoutByLane(graph.exploration_nodes || [], EXP_LANE_ORDER, startX, 3, 280, 124);
      for (const { item: en, x, y } of placedExp) {
        const nid = `e-${en.id}`;
        expIncluded.add(nid);
        const isPivot = en.node_type === "StrategyPivot";
        nList.push({
          id: nid,
          position: { x, y },
          sourcePosition: Position.Bottom,
          targetPosition: Position.Top,
          data: { label: `[${en.node_type}] ${en.label || en.summary || ""}`, raw: en, graph: "Exploration Graph" },
          style: isDark
            ? { background: isPivot ? "#3b1d4a" : "#1e293b", color: "#f8fafc", border: isPivot ? "1px solid #a855f7" : "1px solid #6366f1", borderRadius: 8, fontSize: 11, padding: "8px 10px", width: 250, lineHeight: 1.35 }
            : { background: "#ffffff", color: "#0f172a", border: isPivot ? "1px solid #9333ea" : "1px solid #6366f1", borderLeft: isPivot ? "4px solid #9333ea" : "4px solid #6366f1", borderRadius: 8, fontSize: 11, padding: "8px 10px", width: 250, lineHeight: 1.35, boxShadow: "0 1px 3px rgba(0,0,0,0.06)" },
        });
      }
    }

    (graph.candidate_edges || []).forEach((ce: any) => {
      const s = `c-${ce.source}`;
      const t = `c-${ce.target}`;
      if (candIncluded.has(s) && candIncluded.has(t)) {
        eList.push({
          id: `ce-${ce.id}`,
          type: "smoothstep",
          source: s,
          target: t,
          label: ce.relation,
          style: { stroke: "#0d9488", strokeWidth: 1.3 },
          labelStyle: { fontSize: 9, fill: isDark ? "#cbd5e1" : "#475569" },
        });
      }
    });

    (graph.exploration_edges || []).forEach((ee: any) => {
      const s = `e-${ee.source}`;
      const t = `e-${ee.target}`;
      if (expIncluded.has(s) && expIncluded.has(t)) {
        eList.push({
          id: `ee-${ee.id}`,
          type: "smoothstep",
          source: s,
          target: t,
          label: ee.relation,
          style: { stroke: "#6366f1", strokeWidth: 1.3 },
          labelStyle: { fontSize: 9, fill: isDark ? "#cbd5e1" : "#475569" },
        });
      }
    });

    (graph.anchors || []).forEach((an: any) => {
      const s = `e-${an.exploration_node_id}`;
      const t = `c-${an.candidate_node_id}`;
      if (expIncluded.has(s) && candIncluded.has(t)) {
        eList.push({
          id: `an-${an.id}`,
          type: "smoothstep",
          source: s,
          target: t,
          label: `anchor:${an.anchor_type}`,
          animated: true,
          style: { stroke: "#d97706", strokeDasharray: "5 5", strokeWidth: 1.5 },
          labelStyle: { fontSize: 9, fill: "#d97706" },
        });
      }
    });

    return { nodes: nList, edges: eList };
  }, [graph, graphFilter, isDark]);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Network className="w-5 h-5" /> Task Exploration Graph Explorer (ARTEX)
          </h1>
          <p className="text-sm text-muted-foreground">
            Scoped to the selected task: Indigo = Exploration Graph (Goal → Observations → Facts → Applications → Evidence) · Purple = Adaptive Strategy Pivots · Teal = Task-Anchored Candidate Entities.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="inline-flex rounded-lg border border-border bg-muted/50 p-0.5 text-xs">
            {(["exploration", "all", "candidate"] as const).map((f) => (
              <button
                key={f}
                type="button"
                onClick={() => setGraphFilter(f)}
                className={`px-2.5 py-1 rounded-md transition ${
                  graphFilter === f ? "bg-background font-medium shadow-xs" : "text-muted-foreground hover:text-foreground"
                }`}
              >
                {f === "exploration" ? "Task Exploration" : f === "all" ? "Task + Anchors" : "Anchored Entities"}
              </button>
            ))}
          </div>
          <select className="input-field !w-64 text-xs" value={taskId} onChange={(e) => setTaskId(e.target.value)}>
            {tasks.length === 0 ? (
              <option value="">No tasks created yet</option>
            ) : (
              tasks.map((t) => (
                <option key={t.id} value={t.id}>{t.name} ({t.status})</option>
              ))
            )}
          </select>
          <Button variant="outline" size="sm" onClick={() => load(taskId)}>
            <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
          </Button>
        </div>
      </div>

      {overview && (
        <div className="grid grid-cols-2 md:grid-cols-7 gap-2.5 text-xs">
          <div className="card p-3"><div className="text-muted-foreground">Candidate Nodes</div><div className="text-lg font-bold text-teal-600 dark:text-teal-400">{overview.candidate_nodes ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Candidate Edges</div><div className="text-lg font-bold">{overview.candidate_edges ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Exploration Nodes</div><div className="text-lg font-bold text-indigo-600 dark:text-indigo-400">{overview.exploration_nodes ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Exploration Edges</div><div className="text-lg font-bold">{overview.exploration_edges ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Cross Anchors</div><div className="text-lg font-bold text-amber-600 dark:text-amber-400">{overview.anchors ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Long-Term Mem</div><div className="text-lg font-bold">{overview.long_term_memories ?? 0}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Shared Traces</div><div className="text-lg font-bold">{overview.worker_traces ?? 0}</div></div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-4 gap-4">
        <div className="lg:col-span-3 card overflow-hidden" style={{ height: 600, background: isDark ? "#0d1117" : "#f4f5f8" }}>
          <ReactFlow
            key={`${graphFilter}-${taskId}-${nodes.length}`}
            nodes={nodes}
            edges={edges}
            fitView
            fitViewOptions={{ padding: 0.14 }}
            minZoom={0.2}
            maxZoom={1.6}
            colorMode={isDark ? "dark" : "light"}
            onNodeClick={(_, node) => setSelectedNode(node.data)}
          >
            <Background color={isDark ? "#1f2937" : "#d4d4d8"} gap={22} />
            <Controls />
            <MiniMap
              bgColor={isDark ? "#0f1623" : "#ffffff"}
              maskColor={isDark ? "rgba(9, 13, 22, 0.72)" : "rgba(244, 245, 248, 0.72)"}
              nodeColor={(n) => (n.id.startsWith("c-") ? "#0d9488" : "#6366f1")}
              style={{ borderRadius: 8, border: isDark ? "1px solid #334155" : "1px solid #e4e4e7" }}
            />
          </ReactFlow>
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Node Provenance &amp; Properties</h2>
          {!selectedNode ? (
            <div className="text-xs text-muted-foreground">Click any node in the graph to inspect its type, worker attribution, strategy rationale, and properties.</div>
          ) : (
            <div className="space-y-2 text-xs">
              <div className="badge bg-muted text-foreground">{selectedNode.graph}</div>
              <div className="font-semibold">{selectedNode.label}</div>
              <pre className="p-2.5 rounded bg-muted text-[11px] overflow-auto max-h-96">
                {JSON.stringify(selectedNode.raw, null, 2)}
              </pre>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
