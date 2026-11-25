"use client";

import React, { useEffect, useMemo, useState } from "react";
import { Background, Controls, Edge, MiniMap, Node, ReactFlow } from "@xyflow/react";
import { Network } from "lucide-react";
import { apiFetch } from "@/lib/api";

export default function GraphExplorerPage() {
  const [graph, setGraph] = useState<any>(null);
  const [overview, setOverview] = useState<any>(null);
  const [tasks, setTasks] = useState<any[]>([]);
  const [taskId, setTaskId] = useState("");
  const [selectedNode, setSelectedNode] = useState<any>(null);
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
      apiFetch(`/api/memory/graph${q}`).catch(() => null),
      apiFetch("/api/memory/overview").catch(() => null),
      apiFetch<{ tasks: any[] }>("/api/tasks").catch(() => ({ tasks: [] })),
    ]);
    setGraph(g);
    setOverview(ov);
    setTasks(ts.tasks || []);
  };

  useEffect(() => {
    load(taskId);
  }, [taskId]);

  const { nodes, edges } = useMemo(() => {
    if (!graph) return { nodes: [] as Node[], edges: [] as Edge[] };
    const nList: Node[] = [];
    const eList: Edge[] = [];

    (graph.candidate_nodes || []).forEach((cn: any, idx: number) => {
      nList.push({
        id: `c-${cn.id}`,
        position: { x: 40 + (idx % 3) * 235, y: 40 + Math.floor(idx / 3) * 86 },
        data: { label: `[${cn.node_type}] ${cn.label}`, raw: cn, graph: "Candidate Graph" },
        style: isDark
          ? { background: "#0d3b36", color: "#f8fafc", border: "1px solid #14b8a6", borderRadius: 8, fontSize: 11, padding: 8, width: 215 }
          : { background: "#ffffff", color: "#0f172a", border: "1px solid #0d9488", borderLeft: "4px solid #0d9488", borderRadius: 8, fontSize: 11, padding: 8, width: 215, boxShadow: "0 1px 2px rgba(0,0,0,0.04)" },
      });
    });

    (graph.exploration_nodes || []).forEach((en: any, idx: number) => {
      const isPivot = en.node_type === "StrategyPivot";
      nList.push({
        id: `e-${en.id}`,
        position: { x: 800 + (idx % 3) * 245, y: 40 + Math.floor(idx / 3) * 90 },
        data: { label: `[${en.node_type}] ${en.label || en.summary || ""}`, raw: en, graph: "Exploration Graph" },
        style: isDark
          ? { background: isPivot ? "#3b1d4a" : "#1e293b", color: "#f8fafc", border: isPivot ? "1px solid #a855f7" : "1px solid #6366f1", borderRadius: 8, fontSize: 11, padding: 8, width: 225 }
          : { background: "#ffffff", color: "#0f172a", border: isPivot ? "1px solid #9333ea" : "1px solid #6366f1", borderLeft: isPivot ? "4px solid #9333ea" : "4px solid #6366f1", borderRadius: 8, fontSize: 11, padding: 8, width: 225, boxShadow: "0 1px 2px rgba(0,0,0,0.04)" },
      });
    });

    (graph.candidate_edges || []).forEach((ce: any) => {
      eList.push({
        id: `ce-${ce.id}`,
        source: `c-${ce.source}`,
        target: `c-${ce.target}`,
        label: ce.relation,
        style: { stroke: "#0d9488" },
        labelStyle: { fontSize: 9, fill: isDark ? "#cbd5e1" : "#475569" },
      });
    });

    (graph.exploration_edges || []).forEach((ee: any) => {
      eList.push({
        id: `ee-${ee.id}`,
        source: `e-${ee.source}`,
        target: `e-${ee.target}`,
        label: ee.relation,
        style: { stroke: "#6366f1" },
        labelStyle: { fontSize: 9, fill: isDark ? "#cbd5e1" : "#475569" },
      });
    });

    (graph.anchors || []).forEach((an: any) => {
      eList.push({
        id: `an-${an.id}`,
        source: `e-${an.exploration_node_id}`,
        target: `c-${an.candidate_node_id}`,
        label: `anchor:${an.anchor_type}`,
        animated: true,
        style: { stroke: "#d97706", strokeDasharray: "5 5" },
        labelStyle: { fontSize: 9, fill: "#d97706" },
      });
    });

    return { nodes: nList, edges: eList };
  }, [graph, isDark]);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Network className="w-5 h-5" /> Dual-Graph Memory Explorer
          </h1>
          <p className="text-sm text-muted-foreground">
            Teal = Candidate &amp; Opportunity Graph · Indigo = Task Exploration Graph · Purple = Adaptive Strategy Pivots · Amber dashed = Cross-Graph Anchors.
          </p>
        </div>
        <select className="input-field !w-64 text-xs" value={taskId} onChange={(e) => setTaskId(e.target.value)}>
          <option value="">Latest Task Exploration Graph</option>
          {tasks.map((t) => (
            <option key={t.id} value={t.id}>{t.name} ({t.status})</option>
          ))}
        </select>
      </div>

      {overview && (
        <div className="grid grid-cols-2 md:grid-cols-7 gap-2.5 text-xs">
          <div className="card p-3"><div className="text-muted-foreground">Candidate Nodes</div><div className="text-lg font-bold text-teal-600 dark:text-teal-400">{overview.candidate_nodes}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Candidate Edges</div><div className="text-lg font-bold">{overview.candidate_edges}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Exploration Nodes</div><div className="text-lg font-bold text-indigo-600 dark:text-indigo-400">{overview.exploration_nodes}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Exploration Edges</div><div className="text-lg font-bold">{overview.exploration_edges}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Cross Anchors</div><div className="text-lg font-bold text-amber-600 dark:text-amber-400">{overview.anchors}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Long-Term Mem</div><div className="text-lg font-bold">{overview.long_term_memories}</div></div>
          <div className="card p-3"><div className="text-muted-foreground">Shared Traces</div><div className="text-lg font-bold">{overview.worker_traces}</div></div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-4 gap-4">
        <div className="lg:col-span-3 card overflow-hidden" style={{ height: 580, background: isDark ? "#0d1117" : "#f4f5f8" }}>
          <ReactFlow
            nodes={nodes}
            edges={edges}
            fitView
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
