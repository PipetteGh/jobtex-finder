"use client";

import Link from "next/link";
import React, { useEffect, useMemo, useState } from "react";
import {
  ArrowLeft,
  Brain,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Clock,
  Compass,
  ExternalLink,
  GitBranch,
  History,
  ListTodo,
  Loader2,
  MessageCircleQuestion,
  Pause,
  Play,
  Radio,
  RotateCcw,
  Send,
  Sparkles,
  Square,
  Terminal,
  Trash2,
  X,
  XCircle,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

interface TaskWorkspaceProps {
  taskId: string;
  onBack: () => void;
  onTaskAction: (id: string, action: "start" | "pause" | "resume" | "cancel" | "delete") => Promise<void>;
}

type WorkspaceTab = "sessions" | "overview" | "vacancies" | "applications" | "approvals" | "graph";

export default function TaskWorkspace({ taskId, onBack, onTaskAction }: TaskWorkspaceProps) {
  const [detail, setDetail] = useState<any>(null);
  const [approaches, setApproaches] = useState<any[]>([]);
  const [events, setEvents] = useState<any[]>([]);
  const [applications, setApplications] = useState<any[]>([]);
  const [approvals, setApprovals] = useState<any[]>([]);
  const [otpCodes, setOtpCodes] = useState<Record<string, string>>({});
  const [sideQuestions, setSideQuestions] = useState<any[]>([]);
  const [llmStats, setLlmStats] = useState<any>(null);
  const [activeTab, setActiveTab] = useState<WorkspaceTab>("sessions");
  const [selectedSession, setSelectedSession] = useState<string>("planner");
  const [expandedRows, setExpandedRows] = useState<Record<string, boolean>>({});
  const [todoOpen, setTodoOpen] = useState(false);
  const [btwOpen, setBtwOpen] = useState(false);
  const [btwInput, setBtwInput] = useState("");
  const [btwBusy, setBtwBusy] = useState(false);
  const [steerNote, setSteerNote] = useState("");
  const [steerOpen, setSteerOpen] = useState(false);
  const [sseLive, setSseLive] = useState(false);

  const loadAll = async () => {
    const [d, ap, ev, appsRes, apprRes, sq, usage] = await Promise.all([
      apiFetch<any>(`/api/tasks/${taskId}`).catch(() => null),
      apiFetch<{ approaches: any[] }>(`/api/tasks/${taskId}/approaches`).catch(() => ({ approaches: [] })),
      apiFetch<{ events: any[] }>("/api/events/recent").catch(() => ({ events: [] })),
      apiFetch<{ applications: any[] }>("/api/applications").catch(() => ({ applications: [] })),
      apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] })),
      apiFetch<{ items: any[] }>(`/api/tasks/${taskId}/side-questions`).catch(() => ({ items: [] })),
      apiFetch<any>("/api/llm/usage/analytics").catch(() => null),
    ]);
    if (d) setDetail(d);
    setApproaches(ap.approaches || []);
    setEvents((ev.events || []).filter((e: any) => !e.task_id || e.task_id === taskId));
    setApplications((appsRes.applications || []).filter((a: any) => a.task_id === taskId));
    setApprovals(apprRes.approvals || []);
    setSideQuestions(sq.items || []);
    if (usage) setLlmStats(usage);
  };

  useEffect(() => {
    loadAll();
    const timer = setInterval(loadAll, 2500);
    let es: EventSource | null = null;
    try {
      const tok = typeof window !== "undefined" ? localStorage.getItem("jobtex_token") || "" : "";
      const url = tok ? `/api/events/stream?token=${encodeURIComponent(tok)}` : "/api/events/stream";
      es = new EventSource(url);
      es.onopen = () => setSseLive(true);
      es.onerror = () => setSseLive(false);
      es.onmessage = (m) => {
        try {
          const parsed = JSON.parse(m.data);
          if (parsed && (!parsed.task_id || parsed.task_id === taskId)) {
            setEvents((prev) => [...prev.slice(-199), parsed]);
          }
        } catch {}
      };
    } catch {}
    return () => {
      clearInterval(timer);
      if (es) es.close();
    };
  }, [taskId]);

  const task = detail?.task;
  const intents: any[] = detail?.intents || [];
  const todos: any[] = detail?.todo || [];

  // Default to first running intent if available, else planner
  useEffect(() => {
    if (selectedSession === "planner" && intents.length > 0) {
      const running = intents.find((i) => i.status === "running");
      if (running) setSelectedSession(`intent:${running.id}`);
    }
  }, [intents.length]);

  const plannerEvents = useMemo(
    () =>
      events.filter(
        (e) =>
          e.agent_role === "planner" ||
          e.agent_role === "main_brain" ||
          e.event_type === "intents_dispatched" ||
          e.event_type === "strategy_pivot" ||
          e.event_type === "worker_auto_spawned",
      ),
    [events],
  );

  const systemEvents = useMemo(
    () =>
      events.filter(
        (e) =>
          e.event_type === "task_started" ||
          e.event_type === "task_completed" ||
          e.event_type === "budget_limit" ||
          e.severity === "warning" ||
          e.severity === "error" ||
          String(e.event_type || "").includes("approval"),
      ),
    [events],
  );

  const activeIntent = useMemo(() => {
    if (!selectedSession.startsWith("intent:")) return null;
    const id = selectedSession.slice(7);
    return intents.find((i) => i.id === id) || null;
  }, [selectedSession, intents]);

  const activeSessionRows = useMemo(() => {
    if (selectedSession === "planner") {
      return [
        ...approaches.map((a) => ({
          id: `ap-${a.id}`,
          tool: "Planner",
          cmd: `Approach #${a.approach_num}: ${a.title} (${a.strategy_key})`,
          ok: a.status !== "failed",
          input: `Strategy: ${a.strategy_key}\nSpawned Worker: ${a.spawned_worker_key || "core pool"}\nIntents Dispatched: ${a.intents_dispatched ?? 0}`,
          output: a.rationale || "Active strategy approach.",
          ts: a.created_at,
        })),
        ...plannerEvents.map((e, i) => ({
          id: `pe-${e.id || i}`,
          tool: e.event_type || "Planner",
          cmd: e.message,
          ok: e.severity !== "error",
          input: `Agent: ${e.agent_role || "planner"}\nEvent: ${e.event_type}`,
          output: e.data ? JSON.stringify(e.data, null, 2) : e.message,
          ts: e.timestamp,
        })),
      ];
    }
    if (selectedSession === "system") {
      return systemEvents.map((e, i) => ({
        id: `se-${e.id || i}`,
        tool: e.event_type || "System",
        cmd: e.message,
        ok: e.severity !== "error",
        input: `Severity: ${e.severity || "info"}\nWorker: ${e.worker_id || "system"}`,
        output: e.data ? JSON.stringify(e.data, null, 2) : e.message,
        ts: e.timestamp,
      }));
    }
    if (activeIntent) {
      const matchedEvs = events.filter(
        (e) =>
          e.data?.intent_id === activeIntent.id ||
          (activeIntent.claimed_by && e.worker_id === activeIntent.claimed_by),
      );
      const baseRow = {
        id: `int-${activeIntent.id}`,
        tool: toolLabelForIntent(activeIntent.intent_type),
        cmd: activeIntent.title,
        ok: activeIntent.status !== "failed",
        input: JSON.stringify(activeIntent.payload || {}, null, 2),
        output: activeIntent.error_message
          ? `ERROR: ${activeIntent.error_message}`
          : activeIntent.result_summary
            ? JSON.stringify(activeIntent.result_summary, null, 2)
            : `Status: ${activeIntent.status} (${activeIntent.claimed_by || activeIntent.worker_role})`,
        ts: activeIntent.updated_at || activeIntent.created_at,
      };
      const evRows = matchedEvs.slice(-25).map((e, idx) => ({
        id: `iev-${e.id || idx}`,
        tool: toolLabelForEvent(e.event_type),
        cmd: e.message,
        ok: e.severity !== "error",
        input: `Worker: ${e.worker_id || activeIntent.worker_role}\nEvent: ${e.event_type}`,
        output: e.data ? JSON.stringify(e.data, null, 2) : e.message,
        ts: e.timestamp,
      }));
      return [baseRow, ...evRows];
    }
    return [];
  }, [selectedSession, approaches, plannerEvents, systemEvents, activeIntent, events]);

  const toggleRow = (id: string) => setExpandedRows((prev) => ({ ...prev, [id]: !prev[id] }));

  const runIntentAction = async (intentId: string, action: "pause" | "resume" | "retry" | "cancel" | "steer", note?: string) => {
    try {
      await apiFetch(`/api/tasks/${taskId}/intents/${intentId}/${action}`, {
        method: "POST",
        body: action === "steer" ? JSON.stringify({ note }) : undefined,
      });
      emitToast({ title: `Intent ${action}`, message: `Applied "${action}" cleanly.`, variant: "success" });
      setSteerOpen(false);
      setSteerNote("");
      await loadAll();
    } catch (err: any) {
      emitToast({ title: "Intent Action Failed", message: err.message, variant: "error" });
    }
  };

  const askSideQuestion = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!btwInput.trim()) return;
    setBtwBusy(true);
    try {
      await apiFetch(`/api/tasks/${taskId}/side-questions`, {
        method: "POST",
        body: JSON.stringify({ question: btwInput.trim() }),
      });
      setBtwInput("");
      emitToast({ title: "Side Question Answered", message: "Read-only /btw snapshot updated.", variant: "success" });
      await loadAll();
    } catch (err: any) {
      emitToast({ title: "/btw Failed", message: err.message, variant: "error" });
    } finally {
      setBtwBusy(false);
    }
  };

  const decideApproval = async (id: string, decision: "approved" | "rejected") => {
    try {
      await apiFetch(`/api/approvals/${id}/decide`, {
        method: "POST",
        body: JSON.stringify({ decision, note: `Operator ${decision} from Task Workspace` }),
      });
      emitToast({
        title: decision === "approved" ? "Approved & Applying" : "Rejected",
        message: `Approval ${id.slice(0, 8)} marked ${decision}.`,
        variant: decision === "approved" ? "success" : "warning",
      });
      await loadAll();
    } catch (err: any) {
      emitToast({ title: "Approval Error", message: err.message, variant: "error" });
    }
  };

  const fmtCompact = (n: number) => {
    if (!n) return "0";
    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000) return `${Math.round(n / 1_000)}k`;
    return String(n);
  };

  const taskUsage = useMemo(() => {
    const byTask: any[] = llmStats?.by_task || [];
    return byTask.find((row) => row.task_id === taskId) || null;
  }, [llmStats, taskId]);

  const totalIn = Number(taskUsage?.input_tokens ?? llmStats?.totals?.input_tokens ?? task?.tokens_used ?? 0);
  const totalCache = Number(taskUsage?.cache_read_tokens ?? llmStats?.totals?.cache_read_tokens ?? 0);
  const totalOut = Number(taskUsage?.output_tokens ?? llmStats?.totals?.output_tokens ?? 0);
  const activeModel = llmStats?.by_model?.[0]?.model_id || llmStats?.by_model?.[0]?.provider_name || "Ollama gemma4:12b";

  if (!task) {
    return (
      <div className="card p-8 text-center text-sm text-[var(--fg-muted)] flex items-center justify-center gap-2">
        <Loader2 className="w-4 h-4 animate-spin text-teal-500" /> Loading task workspace…
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Top ARTEX-Style Workspace Header */}
      <div className="space-y-2 pb-3 border-b border-[var(--border)]">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0">
            <Button variant="ghost" size="sm" onClick={onBack} className="h-8 px-2">
              <ArrowLeft className="w-4 h-4" />
            </Button>
            <h1 className="text-lg font-bold tracking-tight truncate">{task.name}</h1>
            <span className="inline-flex items-center justify-center px-2 py-0.5 rounded-md bg-[var(--surface-muted)] text-xs font-mono text-[var(--fg-muted)]">
              {intents.length}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md border border-[var(--border)] bg-[var(--surface)] text-xs font-medium">
              <Brain className="w-3.5 h-3.5 text-teal-500" /> {task.submission_policy}
            </span>
            <span
              className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-medium ${
                task.status === "running"
                  ? "bg-sky-500/15 text-sky-600 dark:text-sky-400"
                  : task.status === "completed"
                    ? "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400"
                    : "bg-[var(--surface-muted)] text-[var(--fg-muted)]"
              }`}
            >
              <span className={`w-1.5 h-1.5 rounded-full ${task.status === "running" ? "bg-sky-500 animate-pulse" : "bg-current"}`} />
              {task.status === "running" ? "Exploring" : task.status}
            </span>
            {task.status === "running" ? (
              <Button variant="outline" size="sm" className="h-8 text-xs" onClick={() => onTaskAction(task.id, "pause")}>
                <Pause className="w-3.5 h-3.5 mr-1" /> Pause
              </Button>
            ) : (
              <Button size="sm" className="h-8 text-xs" onClick={() => onTaskAction(task.id, "start")}>
                <Play className="w-3.5 h-3.5 mr-1" /> Start
              </Button>
            )}
            {(task.status === "running" || task.status === "paused") && (
              <Button variant="outline" size="sm" className="h-8 text-xs" onClick={() => onTaskAction(task.id, "cancel")}>
                <Square className="w-3.5 h-3.5 mr-1" /> Stop
              </Button>
            )}
            <Button
              variant="outline"
              size="sm"
              className="h-8 px-2 text-rose-500"
              onClick={async () => {
                await onTaskAction(task.id, "delete");
              }}
              title="Delete task"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>
        <p className="text-xs text-[var(--fg-muted)] line-clamp-1 pl-9">{task.instruction}</p>

        {/* Horizontal Sub-Navigation Tabs */}
        <div className="flex flex-wrap items-center gap-1 pt-2 pl-2">
          {(
            [
              { id: "sessions", label: "Sessions" },
              { id: "overview", label: "Overview" },
              { id: "vacancies", label: `Vacancies (${task.progress_summary?.vacancies_discovered ?? 0})` },
              { id: "applications", label: `Applications (${applications.length})` },
              { id: "approvals", label: `Approvals (${approvals.length})` },
              { id: "graph", label: "Exploration graph" },
            ] as { id: WorkspaceTab; label: string }[]
          ).map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setActiveTab(t.id)}
              className={`px-3 py-1.5 rounded-md text-xs font-medium transition ${
                activeTab === t.id
                  ? "bg-[var(--surface-muted)] text-[var(--fg)] font-semibold shadow-2xs"
                  : "text-[var(--fg-muted)] hover:text-[var(--fg)] hover:bg-[var(--surface-muted)]/50"
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      {/* TAB 1: SESSIONS (ARTEX Two-Column Split View) */}
      {activeTab === "sessions" && (
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
          {/* Left Sessions Sidebar */}
          <div className="lg:col-span-4 xl:col-span-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] overflow-hidden">
            <div className="p-3.5 border-b border-[var(--border)] space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-[var(--fg)]">Sessions</span>
                <span className="inline-flex items-center gap-1 text-[11px] font-medium text-emerald-600 dark:text-emerald-400">
                  <span className={`w-1.5 h-1.5 rounded-full ${sseLive || task.status === "running" ? "bg-emerald-500 animate-pulse" : "bg-slate-400"}`} />
                  {task.status === "running" ? "Live" : "Idle"}
                </span>
              </div>
              <div className="text-[11px] text-[var(--fg-muted)] flex flex-wrap items-center gap-1.5">
                <span>Task total ·</span>
                <span>In</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalIn)}</span>
                <span>Cache</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalCache)}</span>
                <span>Out</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalOut)}</span>
              </div>
            </div>

            <div className="p-2 space-y-3 max-h-[600px] overflow-y-auto">
              {/* Planner */}
              <div className="space-y-1">
                <div className="px-2 flex items-center gap-1.5 text-[11px] font-medium text-[var(--fg-muted)]">
                  <Brain className="w-3.5 h-3.5" /> Planner
                </div>
                <button
                  type="button"
                  onClick={() => setSelectedSession("planner")}
                  className={`w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs text-left transition ${
                    selectedSession === "planner" ? "bg-[var(--surface-muted)] font-semibold" : "hover:bg-[var(--surface-muted)]/60"
                  }`}
                >
                  <span className="truncate">Planner · situational analysis</span>
                  <span className="px-1.5 py-0.5 rounded-full bg-sky-500/15 text-sky-600 dark:text-sky-400 text-[10px] font-mono">
                    {approaches.length || plannerEvents.length}
                  </span>
                </button>
              </div>

              {/* System Audit */}
              <div className="space-y-1">
                <div className="px-2 flex items-center gap-1.5 text-[11px] font-medium text-[var(--fg-muted)]">
                  <History className="w-3.5 h-3.5" /> System audit
                </div>
                <button
                  type="button"
                  onClick={() => setSelectedSession("system")}
                  className={`w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs text-left transition ${
                    selectedSession === "system" ? "bg-[var(--surface-muted)] font-semibold" : "hover:bg-[var(--surface-muted)]/60"
                  }`}
                >
                  <span className="truncate">System events · audit &amp; approvals</span>
                  {systemEvents.length > 0 && (
                    <span className="px-1.5 py-0.5 rounded-full bg-[var(--surface-muted)] text-[10px] font-mono">
                      {systemEvents.length}
                    </span>
                  )}
                </button>
              </div>

              {/* Workers */}
              <div className="space-y-1">
                <div className="px-2 flex items-center justify-between text-[11px] font-medium text-[var(--fg-muted)]">
                  <span className="flex items-center gap-1.5"><Radio className="w-3.5 h-3.5" /> Workers ({intents.length})</span>
                </div>
                <div className="space-y-1">
                  {intents.slice(0, 60).map((it, idx) => {
                    const key = `intent:${it.id}`;
                    const isSel = selectedSession === key;
                    return (
                      <button
                        key={it.id}
                        type="button"
                        onClick={() => setSelectedSession(key)}
                        className={`w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs text-left transition ${
                          isSel ? "bg-[var(--surface-muted)] font-semibold" : "hover:bg-[var(--surface-muted)]/60"
                        }`}
                      >
                        <div className="flex items-center gap-2 min-w-0">
                          {it.status === "completed" ? (
                            <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                          ) : it.status === "running" ? (
                            <Loader2 className="w-3.5 h-3.5 text-sky-500 animate-spin shrink-0" />
                          ) : it.status === "failed" || it.status === "cancelled" ? (
                            <XCircle className="w-3.5 h-3.5 text-rose-500 shrink-0" />
                          ) : (
                            <Clock className="w-3.5 h-3.5 text-amber-500 shrink-0" />
                          )}
                          <span className="text-[10px] font-mono text-[var(--fg-muted)] shrink-0">#{intents.length - idx}</span>
                          <span className="truncate">{it.title}</span>
                        </div>
                        {it.status === "running" && (
                          <span className="px-1.5 py-0.5 rounded-full bg-sky-500/15 text-sky-600 dark:text-sky-400 text-[10px] shrink-0">
                            • Live
                          </span>
                        )}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
          </div>

          {/* Right Worker Execution Session Panel */}
          <div className="lg:col-span-8 xl:col-span-9 rounded-xl border border-[var(--border)] bg-[var(--surface)] overflow-hidden flex flex-col">
            {/* Session Header */}
            <div className="p-3.5 border-b border-[var(--border)] flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-semibold">
                  {selectedSession === "planner"
                    ? "Planner · situational analysis"
                    : selectedSession === "system"
                      ? "System audit · events & approvals"
                      : "Worker execution session"}
                </span>
                <Button variant="outline" size="sm" className="h-7 text-xs gap-1" onClick={() => setBtwOpen((v) => !v)}>
                  <MessageCircleQuestion className="w-3.5 h-3.5" /> Side question
                </Button>
                <span className="px-2.5 py-1 rounded-md border border-[var(--border)] bg-[var(--surface-muted)]/60 text-xs font-medium">
                  {activeModel}
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-2 text-[11px] text-[var(--fg-muted)]">
                <span>input</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalIn)}</span>
                <span>cache</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalCache)}</span>
                <span>output</span>
                <span className="px-1.5 py-0.5 rounded bg-[var(--surface-muted)] font-mono font-semibold text-[var(--fg)]">{fmtCompact(totalOut)}</span>
              </div>
            </div>

            {/* Optional /btw Side Question Drawer */}
            {btwOpen && (
              <div className="p-3 border-b border-[var(--border)] bg-[var(--surface-muted)]/40 space-y-2">
                <form onSubmit={askSideQuestion} className="flex gap-2">
                  <Input
                    value={btwInput}
                    onChange={(e) => setBtwInput(e.target.value)}
                    placeholder="Ask a read-only /btw question about this running task without pausing workers…"
                    className="h-8 text-xs"
                    disabled={btwBusy}
                  />
                  <Button type="submit" size="sm" className="h-8 text-xs" disabled={btwBusy || !btwInput.trim()}>
                    <Send className="w-3.5 h-3.5 mr-1" /> Ask
                  </Button>
                </form>
                {sideQuestions.length > 0 && (
                  <div className="space-y-1.5 max-h-40 overflow-y-auto text-xs">
                    {sideQuestions.slice(-4).map((sq) => (
                      <div key={sq.id} className="p-2 rounded bg-[var(--surface)] border border-[var(--border)] space-y-1">
                        <div className="font-semibold text-teal-600 dark:text-teal-400">Q: {sq.question}</div>
                        <div className="whitespace-pre-wrap text-[var(--fg-muted)]">{sq.answer}</div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}

            {/* Intent Mid-Flight Controls Bar (when a worker intent is selected) */}
            {activeIntent && (
              <div className="px-3.5 py-2 border-b border-[var(--border)] bg-[var(--surface-muted)]/30 flex flex-wrap items-center justify-between gap-2 text-xs">
                <div className="flex items-center gap-2 min-w-0">
                  <span className={`badge ${statusColor(activeIntent.status)}`}>{activeIntent.status}</span>
                  <span className="font-mono text-[11px] text-[var(--fg-muted)] truncate">
                    {activeIntent.claimed_by || activeIntent.worker_role}
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-1.5">
                  {activeIntent.is_paused ? (
                    <Button variant="outline" size="sm" className="h-6 px-2 text-[11px]" onClick={() => runIntentAction(activeIntent.id, "resume")}>
                      <Play className="w-3 h-3 mr-1" /> Resume
                    </Button>
                  ) : (
                    <Button variant="outline" size="sm" className="h-6 px-2 text-[11px]" onClick={() => runIntentAction(activeIntent.id, "pause")}>
                      <Pause className="w-3 h-3 mr-1" /> Pause
                    </Button>
                  )}
                  <Button variant="outline" size="sm" className="h-6 px-2 text-[11px]" onClick={() => runIntentAction(activeIntent.id, "retry")}>
                    <RotateCcw className="w-3 h-3 mr-1" /> Retry
                  </Button>
                  <Button variant="outline" size="sm" className="h-6 px-2 text-[11px]" onClick={() => setSteerOpen((v) => !v)}>
                    <Compass className="w-3 h-3 mr-1" /> Steer
                  </Button>
                  <Button variant="outline" size="sm" className="h-6 px-2 text-[11px] text-rose-500" onClick={() => runIntentAction(activeIntent.id, "cancel")}>
                    <X className="w-3 h-3 mr-1" /> Cancel
                  </Button>
                </div>
                {steerOpen && (
                  <div className="w-full flex gap-1.5 pt-1">
                    <Input
                      value={steerNote}
                      onChange={(e) => setSteerNote(e.target.value)}
                      placeholder="Mid-flight worker steering instruction…"
                      className="h-7 text-xs"
                    />
                    <Button size="sm" className="h-7 text-xs" onClick={() => runIntentAction(activeIntent.id, "steer", steerNote)}>
                      Send
                    </Button>
                  </div>
                )}
              </div>
            )}

            {/* Expandable Command / Action Accordion Rows */}
            <div className="divide-y divide-[var(--border)] max-h-[500px] overflow-y-auto">
              {activeSessionRows.length === 0 ? (
                <div className="p-8 text-center text-xs text-[var(--fg-muted)]">
                  Waiting for execution steps in this session…
                </div>
              ) : (
                activeSessionRows.map((row) => {
                  const isOpen = !!expandedRows[row.id];
                  return (
                    <div key={row.id} className="text-xs">
                      <button
                        type="button"
                        onClick={() => toggleRow(row.id)}
                        className="w-full px-3.5 py-2.5 flex items-center justify-between gap-3 hover:bg-[var(--surface-muted)]/50 transition text-left"
                      >
                        <div className="flex items-center gap-2 min-w-0 font-mono">
                          {isOpen ? (
                            <ChevronDown className="w-3.5 h-3.5 text-[var(--fg-muted)] shrink-0" />
                          ) : (
                            <ChevronRight className="w-3.5 h-3.5 text-[var(--fg-muted)] shrink-0" />
                          )}
                          <Terminal className="w-3.5 h-3.5 text-sky-600 dark:text-sky-400 shrink-0" />
                          <span className="font-semibold text-sky-700 dark:text-sky-400 shrink-0">{row.tool}</span>
                          <span className="text-[var(--fg-muted)] truncate">{row.cmd}</span>
                        </div>
                        <div className="flex items-center gap-2 shrink-0">
                          {row.ok ? (
                            <Check className="w-3.5 h-3.5 text-emerald-500" />
                          ) : (
                            <XCircle className="w-3.5 h-3.5 text-rose-500" />
                          )}
                        </div>
                      </button>
                      {isOpen && (
                        <div className="px-6 pb-3.5 pt-1">
                          <div className="rounded-lg border border-[var(--border)] bg-[var(--surface-muted)]/60 p-3 font-mono text-[11px] space-y-2.5 overflow-x-auto">
                            <div>
                              <div className="text-[var(--fg-muted)] font-semibold mb-0.5">[Action]</div>
                              <pre className="whitespace-pre-wrap break-words text-[var(--fg)]">{row.input}</pre>
                            </div>
                            <div>
                              <div className="text-[var(--fg-muted)] font-semibold mb-0.5">
                                [Output {row.ok ? "✓" : "✗"}]
                              </div>
                              <pre className="whitespace-pre-wrap break-words text-[var(--fg)]">{row.output}</pre>
                            </div>
                          </div>
                        </div>
                      )}
                    </div>
                  );
                })
              )}
            </div>

            {/* Bottom Collapsible Todo Footer */}
            <div className="border-t border-[var(--border)] bg-[var(--surface-muted)]/20">
              <button
                type="button"
                onClick={() => setTodoOpen((v) => !v)}
                className="w-full px-3.5 py-2 flex items-center justify-between text-xs text-[var(--fg-muted)] hover:text-[var(--fg)]"
              >
                <span className="flex items-center gap-1.5 font-medium">
                  <ListTodo className="w-3.5 h-3.5" /> Todo ({todos.length})
                </span>
                {todoOpen ? <ChevronDown className="w-3.5 h-3.5" /> : <ChevronRight className="w-3.5 h-3.5" />}
              </button>
              {todoOpen && (
                <div className="px-3.5 pb-3 space-y-1.5">
                  {todos.map((td: any) => (
                    <div key={td.key} className="flex items-center justify-between p-2 rounded bg-[var(--surface)] border border-[var(--border)] text-xs">
                      <span>{td.title}</span>
                      <span className={`badge ${statusColor(td.status)}`}>{td.status}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {/* TAB 2: OVERVIEW */}
      {activeTab === "overview" && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="card p-4 space-y-3">
            <h3 className="font-semibold text-sm flex items-center gap-1.5">
              <Sparkles className="w-4 h-4 text-teal-500" /> Goal Progress
            </h3>
            <div className="grid grid-cols-2 gap-3 text-xs">
              <div className="p-3 rounded bg-[var(--surface-muted)]">
                <div className="text-[var(--fg-muted)]">Discovered</div>
                <div className="text-xl font-bold">{task.progress_summary?.vacancies_discovered ?? 0}</div>
              </div>
              <div className="p-3 rounded bg-[var(--surface-muted)]">
                <div className="text-[var(--fg-muted)]">Analysed</div>
                <div className="text-xl font-bold">{task.progress_summary?.vacancies_analyzed ?? 0}</div>
              </div>
              <div className="p-3 rounded bg-[var(--surface-muted)]">
                <div className="text-[var(--fg-muted)]">Applications Staged</div>
                <div className="text-xl font-bold">{applications.length}</div>
              </div>
              <div className="p-3 rounded bg-[var(--surface-muted)]">
                <div className="text-[var(--fg-muted)]">Confirmed Submitted</div>
                <div className="text-xl font-bold text-emerald-500">{task.progress_summary?.applications_submitted ?? 0}</div>
              </div>
            </div>
          </div>
          <div className="card p-4 space-y-3">
            <h3 className="font-semibold text-sm flex items-center gap-1.5">
              <GitBranch className="w-4 h-4 text-purple-500" /> Adaptive Approaches ({approaches.length})
            </h3>
            <div className="space-y-2 text-xs max-h-60 overflow-y-auto">
              {approaches.length === 0 ? (
                <div className="text-[var(--fg-muted)]">Primary configured sources active; adaptive pivots trigger automatically if target remains unmet.</div>
              ) : (
                approaches.map((a) => (
                  <div key={a.id} className="p-2.5 rounded bg-[var(--surface-muted)] space-y-1">
                    <div className="flex justify-between">
                      <span className="font-semibold">#{a.approach_num} {a.title}</span>
                      <span className={`badge ${statusColor(a.status)}`}>{a.status}</span>
                    </div>
                    <div className="text-[11px] text-[var(--fg-muted)]">{a.rationale}</div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      )}

      {/* TAB 3: VACANCIES */}
      {activeTab === "vacancies" && (
        <div className="card p-4 space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-sm">Discovered &amp; Matched Opportunities</h3>
            <Link href="/jobs"><Button variant="outline" size="sm" className="text-xs">Open Full Job Explorer</Button></Link>
          </div>
          <div className="space-y-2 max-h-[500px] overflow-y-auto">
            {applications.map((ap) => (
              <div key={ap.id} className="p-3 rounded bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold">{ap.position_title} — {ap.employer_name}</div>
                  <div className="text-[11px] text-[var(--fg-muted)]">Match: {Math.round(ap.match_score || 0)}% · {ap.source_portal}</div>
                </div>
                <span className={`badge ${statusColor(ap.status)}`}>{ap.status}</span>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* TAB 4: APPLICATIONS */}
      {activeTab === "applications" && (
        <div className="card p-4 space-y-2.5">
          <h3 className="font-semibold text-sm">Task Applications ({applications.length})</h3>
          <div className="space-y-2 max-h-[520px] overflow-y-auto">
            {applications.map((ap) => (
              <div key={ap.id} className="p-3 rounded bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold">{ap.position_title} @ {ap.employer_name}</div>
                  <div className="text-[11px] text-[var(--fg-muted)]">
                    {ap.country || "Remote"} · Updated {formatDateTime(ap.updated_at)} {ap.confirmation_ref ? `· Ref: ${ap.confirmation_ref}` : ""}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {ap.application_url && (
                    <a href={ap.application_url} target="_blank" rel="noopener noreferrer" className="text-teal-500 hover:underline flex items-center gap-1">
                      Open <ExternalLink className="w-3 h-3" />
                    </a>
                  )}
                  <span className={`badge ${statusColor(ap.status)}`}>{ap.status}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* TAB 5: APPROVALS */}
      {activeTab === "approvals" && (
        <div className="card p-4 space-y-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="font-semibold text-sm">Pending Human Approvals ({approvals.length})</h3>
            <div className="flex flex-wrap items-center gap-2">
              {approvals.length > 0 && (
                <>
                  <Button
                    size="sm"
                    className="h-7 text-xs"
                    onClick={async () => {
                      try {
                        const res = await apiFetch<{ resolved_count: number; applications: number }>("/api/approvals/decide-all", {
                          method: "POST",
                          body: JSON.stringify({ decision: "approved", note: "Bulk approved from Task Workspace" }),
                        });
                        emitToast({
                          title: "Approved All Pending",
                          message: `Approved ${res.resolved_count} request(s) — submitting ${res.applications} application(s) immediately.`,
                          variant: "success",
                        });
                        await loadAll();
                      } catch (err: any) {
                        emitToast({ title: "Approve All Failed", message: err.message, variant: "error" });
                      }
                    }}
                  >
                    <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Approve All ({approvals.length})
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    className="h-7 text-xs text-rose-500"
                    onClick={async () => {
                      if (typeof window !== "undefined" && !window.confirm(`Reject all ${approvals.length} pending approval(s)?`)) return;
                      try {
                        const res = await apiFetch<{ resolved_count: number }>("/api/approvals/decide-all", {
                          method: "POST",
                          body: JSON.stringify({ decision: "rejected", note: "Bulk rejected from Task Workspace" }),
                        });
                        emitToast({
                          title: "Rejected All Pending",
                          message: `Rejected ${res.resolved_count} pending request(s).`,
                          variant: "warning",
                        });
                        await loadAll();
                      } catch (err: any) {
                        emitToast({ title: "Reject All Failed", message: err.message, variant: "error" });
                      }
                    }}
                  >
                    <XCircle className="w-3.5 h-3.5 mr-1" /> Reject All ({approvals.length})
                  </Button>
                </>
              )}
              <Link href="/approvals"><Button variant="outline" size="sm" className="h-7 text-xs">Open All Approvals</Button></Link>
            </div>
          </div>
          <div className="space-y-2 max-h-[520px] overflow-y-auto">
            {approvals.length === 0 ? (
              <div className="text-xs text-[var(--fg-muted)] py-6 text-center">No pending approvals right now.</div>
            ) : (
              approvals.map((ap) => (
                <div key={ap.id} className="p-3 rounded bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-3 text-xs">
                  <div className="max-w-xl space-y-0.5">
                    <div className="font-semibold flex items-center gap-2">
                      {ap.title}
                      <Badge variant="secondary" className="text-[10px]">{ap.request_type}</Badge>
                    </div>
                    <div className="text-[11px] text-[var(--fg-muted)]">{ap.description}</div>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    {ap.request_type === "email_otp" || ap.payload?.otp_session_id ? (
                      <>
                        <input
                          className="input-field !w-40 !py-1 text-xs font-mono tracking-widest uppercase"
                          placeholder="Email OTP code"
                          value={otpCodes[ap.id] || ""}
                          onChange={(e) => setOtpCodes((prev) => ({ ...prev, [ap.id]: e.target.value }))}
                        />
                        <Button
                          size="sm"
                          className="h-7 text-xs"
                          onClick={async () => {
                            const code = (otpCodes[ap.id] || "").trim();
                            if (!code) return;
                            await apiFetch(`/api/applications/${ap.application_id}/submit-otp`, {
                              method: "POST",
                              body: JSON.stringify({ code, otp_session_id: ap.payload?.otp_session_id || "" }),
                            });
                            await loadAll();
                          }}
                        >
                          <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Verify &amp; Submit OTP
                        </Button>
                      </>
                    ) : (
                      <Button size="sm" className="h-7 text-xs" onClick={() => decideApproval(ap.id, "approved")}>
                        <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Approve &amp; Apply
                      </Button>
                    )}
                    <Button variant="outline" size="sm" className="h-7 text-xs text-rose-500" onClick={() => decideApproval(ap.id, "rejected")}>
                      <XCircle className="w-3.5 h-3.5 mr-1" /> Reject
                    </Button>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      )}

      {/* TAB 6: EXPLORATION GRAPH */}
      {activeTab === "graph" && (
        <div className="card p-6 text-center space-y-3">
          <div className="text-sm font-semibold">Interactive Candidate &amp; Exploration Graph</div>
          <p className="text-xs text-[var(--fg-muted)]">
            Inspect every Goal → Intent → Observation → Vacancy → Application relationship in the dedicated hierarchical swimlane Graph Explorer.
          </p>
          <Link href="/graph">
            <Button size="sm">Open Full Graph Explorer</Button>
          </Link>
        </div>
      )}
    </div>
  );
}

function toolLabelForIntent(intentType: string): string {
  switch (intentType) {
    case "discover_portal":
      return "PortalSearch";
    case "discover_custom_url":
      return "PlaywrightScan";
    case "analyze_vacancy":
      return "MatchScorer";
    case "prepare_application":
      return "CV+CoverLetter";
    case "browser_apply":
    case "submit_approved_application":
      return "PlaywrightApply";
    default:
      return intentType || "Worker";
  }
}

function toolLabelForEvent(evType: string): string {
  if (!evType) return "Event";
  if (evType.includes("browser")) return "Playwright";
  if (evType.includes("cv")) return "CVWorker";
  if (evType.includes("vacancy")) return "Analyzer";
  if (evType.includes("strategy") || evType.includes("planner")) return "Planner";
  return evType;
}
