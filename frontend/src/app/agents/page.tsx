"use client";

import React, { useEffect, useState } from "react";
import { Bot, Search, Terminal } from "lucide-react";
import AgentCopilotConsole from "@/components/AgentCopilotConsole";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceDescription,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "@/components/ui/trace";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function AgentsPage() {
  const [core, setCore] = useState<any[]>([]);
  const [workers, setWorkers] = useState<any[]>([]);
  const [traces, setTraces] = useState<any[]>([]);
  const [selectedId, setSelectedId] = useState("");
  const [traceQuery, setTraceQuery] = useState("");

  const load = async () => {
    const res = await apiFetch<{ core_agents: any[]; workers: any[] }>("/api/agents").catch(() => ({ core_agents: [], workers: [] }));
    setCore(res.core_agents || []);
    setWorkers(res.workers || []);
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 4000);
    return () => clearInterval(t);
  }, []);

  const loadTraces = async (agentId: string) => {
    setSelectedId(agentId);
    const res = await apiFetch<{ traces: any[] }>(`/api/agents/${encodeURIComponent(agentId)}/traces`).catch(() => ({ traces: [] }));
    setTraces(res.traces || []);
  };

  const filteredTraces = traces.filter(
    (tr) => !traceQuery || `${tr.message} ${tr.worker_id} ${tr.agent_role}`.toLowerCase().includes(traceQuery.toLowerCase())
  );

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">AI Agents Studio & Worker Pool</h1>
        <p className="text-sm text-muted-foreground">
          Interactive AI SDK agent workspace alongside live operational state of Main Brain, Goal Agent, Planner, Auditor, and concurrent Workers.
        </p>
      </div>

      {/* Flagship @shadcn/helpers/ai-sdk + AI Elements Interactive Studio */}
      <AgentCopilotConsole
        liveTraces={traces}
        onTaskDispatched={() => {
          void load();
          void loadTraces("planner");
        }}
      />

      {/* Core Autonomous Agent Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3.5">
        {core.map((a) => (
          <Card
            key={a.id}
            size="sm"
            onClick={() => loadTraces(a.role)}
            className="cursor-pointer hover:ring-teal-500/60 transition"
          >
            <CardHeader className="pb-1">
              <div className="flex items-center justify-between gap-2">
                <CardTitle className="text-sm flex items-center gap-1.5">
                  <Bot className="w-4 h-4 text-teal-500" /> {a.name}
                </CardTitle>
                <span className={`badge ${statusColor(a.status)}`}>{a.status}</span>
              </div>
            </CardHeader>
            <CardContent>
              <CardDescription className="text-xs leading-relaxed">{a.description}</CardDescription>
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Live Worker Pool & Collapsible shadcn Trace Inspector */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm">Active & Historical Worker Instances ({workers.length})</CardTitle>
            <CardDescription className="text-xs">Click any worker to inspect its persisted execution traces</CardDescription>
          </CardHeader>
          <CardContent>
            {workers.length === 0 ? (
              <div className="text-xs text-muted-foreground py-6 text-center">
                No workers spawned yet. Dispatch a mission above or start a task to activate the concurrent worker pool.
              </div>
            ) : (
              <div className="space-y-2 max-h-96 overflow-y-auto">
                {workers.map((w) => (
                  <div
                    key={w.id}
                    onClick={() => loadTraces(w.id)}
                    className={`p-3 rounded-lg bg-muted/60 cursor-pointer border transition ${
                      selectedId === w.id ? "border-teal-500" : "border-transparent hover:border-border"
                    }`}
                  >
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-mono font-semibold">{w.id}</span>
                      <span className={`badge ${statusColor(w.status)}`}>{w.status}</span>
                    </div>
                    <div className="text-[11px] text-muted-foreground mt-1">
                      Role: {w.role} · Heartbeat: {formatDateTime(w.last_heartbeat)}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <div className="flex items-center justify-between gap-2">
              <div>
                <CardTitle className="text-sm">Shared Execution Traces {selectedId ? `(${selectedId})` : ""}</CardTitle>
                <CardDescription className="text-xs">Full-text searchable cross-worker memory</CardDescription>
              </div>
              <div className="relative w-48">
                <Search className="w-3.5 h-3.5 absolute left-2.5 top-2.5 text-muted-foreground" />
                <Input
                  className="pl-8 h-8 text-xs"
                  value={traceQuery}
                  onChange={(e) => setTraceQuery(e.target.value)}
                  placeholder="Filter traces…"
                />
              </div>
            </div>
          </CardHeader>
          <CardContent>
            <div className="space-y-2 max-h-96 overflow-y-auto">
              {filteredTraces.length === 0 ? (
                <div className="text-muted-foreground text-xs py-6 text-center">
                  Click an agent or worker to inspect its persisted execution traces.
                </div>
              ) : (
                filteredTraces.map((tr) => (
                  <Trace key={tr.id} className="p-2.5 rounded-lg bg-muted/60">
                    <TraceCollapsible>
                      <TraceCollapsibleTrigger>
                        <TraceLine status={tr.event_type?.includes("fail") ? "error" : undefined}>
                          <TraceIcon>
                            <Terminal className="size-3.5 text-teal-500" />
                          </TraceIcon>
                          <TraceTitle className="text-xs text-foreground">{tr.message}</TraceTitle>
                          <TraceDescription className="text-[11px]">{tr.agent_role}</TraceDescription>
                        </TraceLine>
                      </TraceCollapsibleTrigger>
                      <TraceCollapsibleContent className="text-[11px] font-mono">
                        <div>Worker: {tr.worker_id} · {formatDateTime(tr.created_at)}</div>
                        {tr.data && Object.keys(tr.data).length > 0 && (
                          <pre className="mt-1 rounded bg-background p-2 overflow-x-auto">{JSON.stringify(tr.data, null, 2)}</pre>
                        )}
                      </TraceCollapsibleContent>
                    </TraceCollapsible>
                  </Trace>
                ))
              )}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
