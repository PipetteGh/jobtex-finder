"use client";

import React, { useEffect, useMemo, useState } from "react";
import { Background, Controls, Edge, MiniMap, Node, ReactFlow } from "@xyflow/react";
import { apiFetch } from "@/lib/api";

export default function GraphExplorerPage() {
  const [graph, setGraph] = useState<any>(null);
  const [overview, setOverview] = useState<any>(null);
  const [tasks, setTasks] = useState<any[]>([]);
  const [taskId, setTaskId] = useState("");
  const [selectedNode, setSelectedNode] = useState<any>(null);

  const load = async (tid = taskId) => {
    const [g, o, t] = await Promise.all([
      apiFetch(`/api/memory/graph${tid ? `?task_id=${tid}` : ""}`).catch(() => null),
      apiFetch("/api/memory/overview").catch(() => null),
      apiFetch<{ tasks: any[] }>("/api/tasks").catch(() => ({ tasks: [] })),
    ]);
    if (g) setGraph(g);
    if (o) setOverview(o);
    setTasks(t.tasks || []);
  };

  useEffect(() => {
    load();
  }, []);

  const { nodes, edges } = useMemo(() => {
    const rfNodes: Node[] = [];
    const rfEdges: Edge[] = [];
    if (!graph) return { nodes: rfNodes, edges: rfEdges };

    const cNodes = graph.candidate_nodes || [];
    const eNodes = graph.exploration_nodes || [];

    cNodes.forEach((n: any, idx: number) => {
      const col = idx % 3;
      const row = Math.floor(idx / 3);
      rfNodes.push({
        id: n.id,
        position: { x: col * 240 + 20, y: row * 105 + 20 },
        data: { label: `[${n.node_type}] ${n.label}`, raw: n },
        style: {
          background: "#0f766e",
          color: "#ffffff",
          border: "1px solid #2dd4bf",
          borderRadius: 10,
          fontSize: 11,
          padding: 8,
          width: 210,
        },
      });
    });

    eNodes.forEach((n: any, idx: number) => {
      const col = idx % 3;
      const row = Math.floor(idx / 3);
      rfNodes.push({
        id: n.id,
        position: { x: col * 240 + 780, y: row * 105 + 20 },
        data: { label: `[${n.node_type}] ${n.label}`, raw: n },
        style: {
          background: "#1e293b",
          color: "#f8fafc",
          border: "1px solid #6366f1",
          borderRadius: 10,
          fontSize: 11,
          padding: 8,
          width: 215,
        },
      });
    });

    (graph.candidate_edges || []).forEach((e: any) => {
      rfEdges.push({ id: `c-${e.id}`, source: e.source, target: e.target, label: e.label, style: { stroke: "#14b8a6" } });
    });
    (graph.exploration_edges || []).forEach((e: any) => {
      rfEdges.push({ id: `e-${e.id}`, source: e.source, target: e.target, label: e.label, animated: true, style: { stroke: "#818cf8" } });
    });
    (graph.anchors || []).forEach((a: any) => {
      rfEdges.push({
        id: `a-${a.id}`,
        source: a.source,
        target: a.target,
        label: `anchor:${a.label}`,
        style: { stroke: "#f59e0b", strokeDasharray: "6 3" },
      });
    });
    return { nodes: rfNodes, edges: rfEdges };
  }, [graph]);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Dual-Graph Memory Explorer</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Teal nodes = Candidate & Opportunity Graph · Indigo nodes = Task Exploration Graph · Dashed amber = Persistent Anchors.
          </p>
        </div>
        <select
          className="input-field !w-64 text-xs"
          value={taskId}
          onChange={(e) => {
            setTaskId(e.target.value);
            load(e.target.value);
          }}
        >
          <option value="">Latest Task Exploration Graph</option>
          {tasks.map((t) => (
            <option key={t.id} value={t.id}>{t.name}</option>
          ))}
        </select>
      </div>

      {overview && (
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-2.5 text-xs">
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Candidate Nodes</div><div className="text-lg font-bold text-teal-500">{overview.candidate_nodes}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Candidate Edges</div><div className="text-lg font-bold">{overview.candidate_edges}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Exploration Nodes</div><div className="text-lg font-bold text-indigo-400">{overview.exploration_nodes}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Exploration Edges</div><div className="text-lg font-bold">{overview.exploration_edges}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Cross Anchors</div><div className="text-lg font-bold text-amber-500">{overview.anchors}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Long-Term Mem</div><div className="text-lg font-bold">{overview.memories}</div></div>
          <div className="card p-3"><div className="text-[var(--fg-muted)]">Shared Traces</div><div className="text-lg font-bold">{overview.worker_traces}</div></div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-4 gap-4">
        <div className="card lg:col-span-3 h-[560px] overflow-hidden">
          <ReactFlow
            nodes={nodes}
            edges={edges}
            fitView
            colorMode="dark"
            onNodeClick={(_e, node) => setSelectedNode((node.data as any)?.raw)}
          >
            <Background color="#334155" gap={20} />
            <Controls />
            <MiniMap
              style={{ backgroundColor: "#0f1623", border: "1px solid #273449" }}
              maskColor="rgba(9, 13, 22, 0.72)"
              nodeColor={(n) => ((n.data as any)?.raw?.graph === "candidate" ? "#14b8a6" : "#6366f1")}
            />
          </ReactFlow>
        </div>

        <div className="card p-4 space-y-2 text-xs">
          <h2 className="font-semibold text-sm">Node Provenance & Properties</h2>
          {!selectedNode ? (
            <div className="text-[var(--fg-muted)]">Click any node in the graph to inspect its type, worker attribution, and properties.</div>
          ) : (
            <div className="space-y-2">
              <div><strong>Graph:</strong> {selectedNode.graph}</div>
              <div><strong>Type:</strong> {selectedNode.node_type}</div>
              <div><strong>Label:</strong> {selectedNode.label}</div>
              {selectedNode.worker_id && <div><strong>Worker:</strong> {selectedNode.worker_id}</div>}
              <pre className="p-2 rounded bg-[var(--surface-muted)] overflow-auto max-h-72 text-[11px]">
                {JSON.stringify(selectedNode.properties || {}, null, 2)}
              </pre>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
