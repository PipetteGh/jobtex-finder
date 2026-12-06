"use client";

import React, { useEffect, useState } from "react";
import { AlertTriangle, Bot, MessageSquare, Plus, Send, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { apiFetch, formatDateTime } from "@/lib/api";

export default function ChatPage() {
  const [convs, setConvs] = useState<any[]>([]);
  const [agents, setAgents] = useState<any[]>([]);
  const [agentFilter, setAgentFilter] = useState("");
  const [activeConv, setActiveConv] = useState<any>(null);
  const [messages, setMessages] = useState<any[]>([]);
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [profileReady, setProfileReady] = useState(true);
  const [profileReadyMsg, setProfileReadyMsg] = useState("");

  const loadConvs = async () => {
    const [cRes, aRes, candRes] = await Promise.all([
      apiFetch<{ conversations: any[] }>("/api/chat/conversations").catch(() => ({ conversations: [] })),
      apiFetch<{ agents: any[] }>("/api/agent-definitions").catch(() => ({ agents: [] })),
      apiFetch<{ profile_ready?: boolean; profile_ready_message?: string }>("/api/candidate").catch(() => ({ profile_ready: true, profile_ready_message: "" })),
    ]);
    const list = cRes.conversations || [];
    setConvs(list);
    setAgents(aRes.agents || []);
    if (typeof candRes.profile_ready === "boolean") {
      setProfileReady(candRes.profile_ready);
      setProfileReadyMsg(candRes.profile_ready_message || "");
    }
    if (!activeConv && list.length > 0) {
      selectConv(list[0]);
    }
  };

  const selectConv = async (conv: any) => {
    setActiveConv(conv);
    const res = await apiFetch<{ messages: any[] }>(`/api/chat/conversations/${conv.id}/messages`).catch(() => ({ messages: [] }));
    setMessages(res.messages || []);
  };

  useEffect(() => {
    loadConvs();
  }, []);

  const newConversation = async () => {
    const agentKey = agentFilter || "main_brain";
    const created = await apiFetch<any>("/api/chat/conversations", {
      method: "POST",
      body: JSON.stringify({ title: `Session with ${agentKey}`, agent_key: agentKey }),
    });
    await loadConvs();
    await selectConv(created);
  };

  const deleteConversation = async (id: string) => {
    await apiFetch(`/api/chat/conversations/${id}`, { method: "DELETE" });
    if (activeConv?.id === id) {
      setActiveConv(null);
      setMessages([]);
    }
    await loadConvs();
  };

  const sendMessage = async (e: React.FormEvent) => {
    e.preventDefault();
    const text = draft.trim();
    if (!text) return;
    setSending(true);
    setErrorMsg(null);
    const optimisticId = `opt-${Date.now()}`;
    setMessages((prev) => [
      ...prev,
      { id: optimisticId, role: "user", agent_key: "operator", content: text, created_at: new Date().toISOString() },
    ]);
    setDraft("");
    try {
      let target = activeConv;
      if (!target) {
        target = await apiFetch<any>("/api/chat/conversations", {
          method: "POST",
          body: JSON.stringify({ title: text.slice(0, 48), agent_key: agentFilter || "main_brain" }),
        });
        setActiveConv(target);
      }
      await apiFetch(`/api/chat/conversations/${target.id}/messages`, {
        method: "POST",
        body: JSON.stringify({ content: text }),
      });
      await loadConvs();
      await selectConv(target);
    } catch (err: any) {
      setErrorMsg(err?.message || "Failed to send message. Ensure backend is running and you are signed in.");
      setDraft(text);
      setMessages((prev) => prev.filter((m) => m.id !== optimisticId));
    } finally {
      setSending(false);
    }
  };

  const visibleConvs = agentFilter ? convs.filter((c) => c.agent_key === agentFilter) : convs;

  return (
    <div className="grid grid-cols-1 lg:grid-cols-4 gap-4 h-[calc(100vh-7.5rem)]">
      {/* Left Conversation List (ARTEX Chat Layout) */}
      <div className="card p-3 flex flex-col gap-3 overflow-hidden">
        <Button onClick={newConversation} className="w-full">
          <Plus className="w-4 h-4 mr-1.5" /> New conversation
        </Button>

        <select className="input-field text-xs" value={agentFilter} onChange={(e) => setAgentFilter(e.target.value)}>
          <option value="">All agents ({agents.length})</option>
          {agents.map((a) => (
            <option key={a.agent_key} value={a.agent_key}>
              {a.name} ({a.agent_type})
            </option>
          ))}
        </select>

        <div className="text-[11px] text-muted-foreground px-1">{visibleConvs.length} total</div>

        <div className="flex-1 overflow-y-auto space-y-1.5">
          {visibleConvs.length === 0 ? (
            <div className="text-xs text-muted-foreground text-center py-8">
              Start a conversation with Main Brain, Adaptive Planner, or any custom/auto-spawned agent.
            </div>
          ) : (
            visibleConvs.map((c) => (
              <div
                key={c.id}
                onClick={() => selectConv(c)}
                className={`p-2.5 rounded-lg border cursor-pointer transition group ${
                  activeConv?.id === c.id ? "border-foreground/30 bg-muted" : "border-transparent hover:bg-muted/60"
                }`}
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <div className="text-xs font-medium truncate">{c.title}</div>
                    <div className="text-[10px] text-muted-foreground mt-0.5 flex items-center gap-1.5">
                      <span className="font-mono">{c.agent_key}</span> · {c.message_count ?? 0} msgs
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      deleteConversation(c.id);
                    }}
                    className="opacity-0 group-hover:opacity-100 text-muted-foreground hover:text-destructive p-0.5"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Right Chat Thread */}
      <div className="lg:col-span-3 card flex flex-col overflow-hidden">
        <div className="px-4 py-3 border-b border-border flex items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-xs">
            <Bot className="w-4 h-4 text-muted-foreground" />
            <span className="font-semibold">{activeConv?.title || "Jobtex-Finder Multi-Agent Chat"}</span>
            {activeConv && <Badge variant="secondary" className="font-mono text-[10px]">{activeConv.agent_key}</Badge>}
          </div>
          <span className="text-[11px] text-muted-foreground">Live workspace-grounded replies</span>
        </div>

        {!profileReady && (
          <div className="mx-4 mt-3 p-3 rounded-lg border border-amber-500/40 bg-amber-500/10 text-amber-900 dark:text-amber-200 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div className="flex items-start gap-2">
              <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5 text-amber-600 dark:text-amber-400" />
              <div>
                <span className="font-semibold">Profile / CV Required for Job Search: </span>
                {profileReadyMsg || "Upload your CV, link LinkedIn, or fill in your candidate details before asking agents to search or apply for jobs."}
              </div>
            </div>
            <a href="/candidate" className="btn-primary !px-2.5 !py-1 text-xs shrink-0">
              Upload CV / Profile →
            </a>
          </div>
        )}

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {messages.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center text-center text-muted-foreground gap-2">
              <MessageSquare className="w-8 h-8 opacity-40" />
              <div className="text-sm font-medium text-foreground">Chat with any Jobtex-Finder Agent</div>
              <p className="text-xs max-w-md">
                Ask Main Brain to audit pending applications, request strategy pivots from Adaptive Planner, or collaborate with custom and auto-spawned specialist workers.
              </p>
            </div>
          ) : (
            messages.map((m) => {
              const isUser = m.role === "user";
              return (
                <div key={m.id} className={`flex flex-col ${isUser ? "items-end" : "items-start"} gap-1`}>
                  <div
                    className={`max-w-[82%] rounded-xl px-3.5 py-2.5 text-sm whitespace-pre-wrap ${
                      isUser ? "bg-primary text-primary-foreground" : "bg-muted text-foreground border border-border"
                    }`}
                  >
                    {m.content}
                    {Array.isArray(m.tool_events) && m.tool_events.length > 0 && (
                      <div className="mt-2 pt-2 border-t border-border/60 flex flex-wrap gap-2">
                        {m.tool_events.map((ev: any, idx: number) => (
                          <a
                            key={idx}
                            href="/tasks"
                            className="inline-flex items-center gap-1.5 text-xs font-medium px-2.5 py-1 rounded-md bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:underline"
                          >
                            Task Launched: {ev.name || ev.task_id?.slice(0, 8)} ({ev.status || "running"}) →
                          </a>
                        ))}
                      </div>
                    )}
                  </div>
                  <div className="text-[10px] text-muted-foreground px-1 flex items-center gap-2">
                    <span>{isUser ? "Operator" : m.agent_key}</span>
                    {m.model_used && <span className="font-mono">· {m.model_used}</span>}
                    <span>· {formatDateTime(m.created_at)}</span>
                  </div>
                </div>
              );
            })
          )}
        </div>

        {errorMsg && (
          <div className="mx-3 mb-2 px-3 py-2 rounded-md bg-destructive/10 text-destructive text-xs border border-destructive/30">
            {errorMsg}
          </div>
        )}
        <form onSubmit={sendMessage} className="p-3 border-t border-border flex gap-2">
          <Input
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            placeholder="Type a directive or question (Enter to send)…"
            disabled={sending}
          />
          <Button type="submit" disabled={sending || !draft.trim()}>
            <Send className="w-4 h-4" />
          </Button>
        </form>
      </div>
    </div>
  );
}
