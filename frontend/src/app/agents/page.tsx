"use client";

import React, { useEffect, useState } from "react";
import { Bot, Plus, Save, Search, Sparkles, Terminal, Trash2 } from "lucide-react";
import AgentCopilotConsole from "@/components/AgentCopilotConsole";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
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
  const [definitions, setDefinitions] = useState<any[]>([]);
  const [workers, setWorkers] = useState<any[]>([]);
  const [traces, setTraces] = useState<any[]>([]);
  const [selectedId, setSelectedId] = useState("");
  const [traceQuery, setTraceQuery] = useState("");

  // Custom Agent Creator & Prompt Editor (ARTEX-parity)
  const [showCreate, setShowCreate] = useState(false);
  const [newKey, setNewKey] = useState("");
  const [newName, setNewName] = useState("");
  const [newDesc, setNewDesc] = useState("");
  const [newPrompt, setNewPrompt] = useState("");
  const [editing, setEditing] = useState<any>(null);
  const [editPrompt, setEditPrompt] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [editEnabled, setEditEnabled] = useState(true);
  const [msg, setMsg] = useState("");

  const load = async () => {
    const [defsRes, agRes] = await Promise.all([
      apiFetch<{ agents: any[] }>("/api/agent-definitions").catch(() => ({ agents: [] })),
      apiFetch<{ workers: any[] }>("/api/agents").catch(() => ({ workers: [] })),
    ]);
    setDefinitions(defsRes.agents || []);
    setWorkers(agRes.workers || []);
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 5000);
    return () => clearInterval(t);
  }, []);

  const loadTraces = async (agentId: string) => {
    setSelectedId(agentId);
    const res = await apiFetch<{ traces: any[] }>(`/api/agents/${encodeURIComponent(agentId)}/traces`).catch(() => ({ traces: [] }));
    setTraces(res.traces || []);
  };

  const openEditor = (agent: any) => {
    setEditing(agent);
    setEditPrompt(agent.system_prompt || "");
    setEditDesc(agent.description || "");
    setEditEnabled(agent.enabled !== false);
    void loadTraces(agent.agent_key);
  };

  const createAgent = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/agent-definitions", {
        method: "POST",
        body: JSON.stringify({
          agent_key: newKey.trim().toLowerCase(),
          name: newName.trim(),
          description: newDesc.trim(),
          system_prompt: newPrompt.trim(),
          allowed_tools: ["discover_portal", "vacancy_match_score", "generate_tailored_cv"],
        }),
      });
      setShowCreate(false);
      setNewKey("");
      setNewName("");
      setNewDesc("");
      setNewPrompt("");
      setMsg("Custom agent created and ready for Chat & autonomous tasks.");
      await load();
    } catch (err: any) {
      setMsg(`Create error: ${err.message}`);
    }
  };

  const saveAgentEdit = async () => {
    if (!editing) return;
    setMsg("");
    try {
      await apiFetch(`/api/agent-definitions/${encodeURIComponent(editing.agent_key)}`, {
        method: "PUT",
        body: JSON.stringify({ description: editDesc, system_prompt: editPrompt, enabled: editEnabled }),
      });
      setMsg(`Updated agent "${editing.name}" configuration.`);
      await load();
    } catch (err: any) {
      setMsg(`Save error: ${err.message}`);
    }
  };

  const deleteAgent = async (key: string) => {
    setMsg("");
    try {
      await apiFetch(`/api/agent-definitions/${encodeURIComponent(key)}`, { method: "DELETE" });
      if (editing?.agent_key === key) setEditing(null);
      setMsg(`Deleted custom/auto-spawned agent "${key}".`);
      await load();
    } catch (err: any) {
      setMsg(`Delete error: ${err.message}`);
    }
  };

  const filteredTraces = traces.filter(
    (tr) => !traceQuery || `${tr.message} ${tr.worker_id} ${tr.agent_role}`.toLowerCase().includes(traceQuery.toLowerCase())
  );

  const autoSpawnedCount = definitions.filter((a) => a.agent_type === "auto_spawned").length;

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight">Agent Directory, Auto-Spawned Workers &amp; AI Studio</h1>
          <p className="text-sm text-muted-foreground">
            Manage built-in agents, create custom specialists, inspect workers auto-created by the Adaptive Planner loop, and run interactive AI SDK workflows.
          </p>
        </div>
        <Button size="sm" onClick={() => setShowCreate(!showCreate)}>
          <Plus className="w-4 h-4 mr-1.5" /> Create agent
        </Button>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      {showCreate && (
        <form onSubmit={createAgent} className="card p-4 space-y-3">
          <div className="font-semibold text-sm">Create Custom Recruitment Agent</div>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-2.5 text-xs">
            <Input value={newKey} onChange={(e) => setNewKey(e.target.value)} placeholder="agent_key (e.g. dach_visa_scout)" className="font-mono" required />
            <Input value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="Display Name (e.g. DACH Visa Scout)" required />
            <Input value={newDesc} onChange={(e) => setNewDesc(e.target.value)} placeholder="One-line purpose" required />
          </div>
          <Textarea
            value={newPrompt}
            onChange={(e) => setNewPrompt(e.target.value)}
            placeholder="System prompt & operational instructions for this specialist…"
            className="text-xs min-h-[90px]"
          />
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setShowCreate(false)}>Cancel</Button>
            <Button type="submit" size="sm">Create Agent</Button>
          </div>
        </form>
      )}

      <Tabs defaultValue="directory" className="space-y-4">
        <TabsList>
          <TabsTrigger value="directory">Agent List ({definitions.length} · {autoSpawnedCount} auto-spawned)</TabsTrigger>
          <TabsTrigger value="studio">AI SDK Interactive Studio</TabsTrigger>
          <TabsTrigger value="workers">Live Worker Pool &amp; Traces ({workers.length})</TabsTrigger>
        </TabsList>

        {/* TAB 1: ARTEX-Style Agent Directory + Inline Prompt/Config Editor */}
        <TabsContent value="directory" className="space-y-4">
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base">Agent list</CardTitle>
              <CardDescription>{definitions.length} total (Built-in, Custom &amp; Adaptive Auto-Spawned)</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {definitions.map((a) => (
                  <div
                    key={a.agent_key}
                    onClick={() => openEditor(a)}
                    className={`group relative rounded-lg border p-4 cursor-pointer transition hover:border-foreground/40 space-y-2 ${
                      editing?.agent_key === a.agent_key ? "border-foreground/50 bg-muted/50" : "bg-card"
                    }`}
                  >
                    <div className="flex flex-wrap items-center gap-1.5 pr-6">
                      {a.agent_type === "auto_spawned" ? (
                        <Sparkles className="w-4 h-4 text-purple-600 dark:text-purple-400" />
                      ) : (
                        <Bot className="w-4 h-4 text-muted-foreground" />
                      )}
                      <span className="text-sm font-medium">{a.name}</span>
                      <span className="font-mono text-[11px] text-muted-foreground">{a.agent_key}</span>
                    </div>
                    <div className="flex flex-wrap gap-1.5">
                      <Badge variant={a.agent_type === "builtin" ? "secondary" : "outline"} className="text-[10px]">
                        {a.agent_type === "auto_spawned" ? "Auto-Spawned" : a.agent_type === "custom" ? "Custom" : "Built-in"}
                      </Badge>
                      {a.strategy_tag && <Badge variant="outline" className="text-[10px] font-mono">{a.strategy_tag}</Badge>}
                      {!a.enabled && <Badge variant="destructive" className="text-[10px]">Disabled</Badge>}
                    </div>
                    <p className="text-xs text-muted-foreground line-clamp-2 min-h-8">{a.description || "(no description)"}</p>
                    <div className="flex flex-wrap gap-1.5 text-[10px] text-muted-foreground">
                      <span className="rounded border border-border px-1.5 py-0.5">Tools {(a.allowed_tools || []).length}</span>
                      <span className="rounded border border-border px-1.5 py-0.5">Runs {a.runs_count ?? 0}</span>
                    </div>
                    {a.agent_type !== "builtin" && (
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          deleteAgent(a.agent_key);
                        }}
                        className="absolute top-3 right-3 text-muted-foreground hover:text-destructive opacity-0 group-hover:opacity-100 transition"
                        title="Delete agent"
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>

          {editing && (
            <Card>
              <CardHeader className="pb-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <CardTitle className="text-sm">Edit Agent Configuration: {editing.name} ({editing.agent_key})</CardTitle>
                    <CardDescription className="text-xs">Modify description, system prompt, and active status persisted in PostgreSQL</CardDescription>
                  </div>
                  <div className="flex items-center gap-3">
                    <div className="flex items-center gap-2 text-xs">
                      <span>Enabled</span>
                      <Switch checked={editEnabled} onCheckedChange={setEditEnabled} />
                    </div>
                    <Button size="sm" onClick={saveAgentEdit}>
                      <Save className="w-3.5 h-3.5 mr-1.5" /> Save Changes
                    </Button>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="space-y-3 text-xs">
                <div>
                  <label className="font-medium block mb-1">Description</label>
                  <Input value={editDesc} onChange={(e) => setEditDesc(e.target.value)} />
                </div>
                <div>
                  <label className="font-medium block mb-1">System Prompt</label>
                  <Textarea value={editPrompt} onChange={(e) => setEditPrompt(e.target.value)} className="font-mono text-xs min-h-[120px]" />
                </div>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        {/* TAB 2: @shadcn/helpers/ai-sdk Interactive Studio */}
        <TabsContent value="studio">
          <AgentCopilotConsole
            liveTraces={traces}
            onTaskDispatched={() => {
              void load();
              void loadTraces("planner");
            }}
          />
        </TabsContent>

        {/* TAB 3: Live Worker Pool & Collapsible shadcn Traces */}
        <TabsContent value="workers">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">Active &amp; Historical Worker Instances ({workers.length})</CardTitle>
                <CardDescription className="text-xs">Includes static pool workers and dynamically auto-spawned strategy specialists</CardDescription>
              </CardHeader>
              <CardContent>
                {workers.length === 0 ? (
                  <div className="text-xs text-muted-foreground py-6 text-center">No workers spawned yet.</div>
                ) : (
                  <div className="space-y-2 max-h-96 overflow-y-auto">
                    {workers.map((w) => (
                      <div
                        key={w.id}
                        onClick={() => loadTraces(w.id)}
                        className={`p-3 rounded-lg bg-muted/60 cursor-pointer border transition ${
                          selectedId === w.id ? "border-foreground/40" : "border-transparent hover:border-border"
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
                    <Input className="pl-8 h-8 text-xs" value={traceQuery} onChange={(e) => setTraceQuery(e.target.value)} placeholder="Filter traces…" />
                  </div>
                </div>
              </CardHeader>
              <CardContent>
                <div className="space-y-2 max-h-96 overflow-y-auto">
                  {filteredTraces.length === 0 ? (
                    <div className="text-muted-foreground text-xs py-6 text-center">Select a worker to inspect traces.</div>
                  ) : (
                    filteredTraces.map((tr) => (
                      <Trace key={tr.id} className="p-2.5 rounded-lg bg-muted/60">
                        <TraceCollapsible>
                          <TraceCollapsibleTrigger>
                            <TraceLine status={tr.event_type?.includes("fail") ? "error" : undefined}>
                              <TraceIcon><Terminal className="size-3.5" /></TraceIcon>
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
        </TabsContent>
      </Tabs>
    </div>
  );
}
