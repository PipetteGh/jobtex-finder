"use client";

import React, { useEffect, useState } from "react";
import {
  AlertTriangle,
  Archive,
  BookmarkPlus,
  Compass,
  GitBranch,
  MessageCircleQuestion,
  Pause,
  Play,
  Plus,
  RefreshCw,
  RotateCcw,
  Send,
  Sparkles,
  Square,
  Trash2,
  X,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Message, MessageContent } from "@/components/ui/message";
import { CardGridSkeleton, SmartPreloader } from "@/components/Skeletons";
import TaskWorkspace from "@/components/TaskWorkspace";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function TasksPage() {
  const [tasks, setTasks] = useState<any[]>([]);
  const [taskTab, setTaskTab] = useState<"current" | "archived">("current");
  const [templates, setTemplates] = useState<any[]>([]);
  const [savedPortals, setSavedPortals] = useState<any[]>([]);
  const [portalCountryFilter, setPortalCountryFilter] = useState("All");
  const [portalSearch, setPortalSearch] = useState("");
  const [selectedPortalURLs, setSelectedPortalURLs] = useState<string[]>([]);
  const [selected, setSelected] = useState<any>(null);
  const [workspaceTaskId, setWorkspaceTaskId] = useState<string | null>(null);
  const [approaches, setApproaches] = useState<any[]>([]);
  const [sideQuestions, setSideQuestions] = useState<any[]>([]);
  const [btwInput, setBtwInput] = useState("");
  const [btwBusy, setBtwBusy] = useState(false);
  const [steerOpenId, setSteerOpenId] = useState<string | null>(null);
  const [steerNote, setSteerNote] = useState("");
  const [showWizard, setShowWizard] = useState(false);
  const [tasksLoading, setTasksLoading] = useState(true);
  const [creatingTask, setCreatingTask] = useState(false);
  const [profileReady, setProfileReady] = useState(true);
  const [profileReadyMsg, setProfileReadyMsg] = useState("");
  const [msg, setMsg] = useState("");

  // Streamlined Task Creation fields (prompt-goal-refiner fine-tunes the Job Search Goal!)
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [instruction, setInstruction] = useState("");
  const [searchAllPortals, setSearchAllPortals] = useState(true);
  const [searchWebPortals, setSearchWebPortals] = useState(true);
  const [showAdvanced, setShowAdvanced] = useState(false);

  // Optional Advanced constraints (blank by default so they never override the Goal prompt)
  const [jobTitles, setJobTitles] = useState("");
  const [countries, setCountries] = useState("");
  const [cities, setCities] = useState("");
  const [minSalary, setMinSalary] = useState(0);
  const [minMatch, setMinMatch] = useState(45);
  const [targetApps, setTargetApps] = useState(0);
  const [unlimited, setUnlimited] = useState(true);
  const [requireVisa, setRequireVisa] = useState(false);
  const [customURLs, setCustomURLs] = useState("");
  const [portalsSel, setPortalsSel] = useState("");
  const [concurrency, setConcurrency] = useState(8);
  const [maxTokens, setMaxTokens] = useState(2000000);
  const [maxSpend, setMaxSpend] = useState(25);
  const [policy, setPolicy] = useState("auto_low_risk");
  const [autoStart, setAutoStart] = useState(true);

  const loadTasks = async () => {
    const [res, tpl, port, cand] = await Promise.all([
      apiFetch<{ tasks: any[] }>("/api/tasks").catch(() => ({ tasks: [] })),
      apiFetch<{ templates: any[] }>("/api/task-templates").catch(() => ({ templates: [] })),
      apiFetch<{ portals: any[] }>("/api/portals").catch(() => ({ portals: [] })),
      apiFetch<{ profile_ready?: boolean; profile_ready_message?: string }>("/api/candidate").catch(() => ({ profile_ready: true, profile_ready_message: "" })),
    ]);
    setTasks(res.tasks || []);
    setTemplates(tpl.templates || []);
    setSavedPortals((port.portals || []).filter((p: any) => p.is_enabled !== false && p.base_url));
    if (typeof cand.profile_ready === "boolean") {
      setProfileReady(cand.profile_ready);
      setProfileReadyMsg(cand.profile_ready_message || "");
    }
    setTasksLoading(false);
  };

  const togglePortalURL = (url: string) => {
    setSelectedPortalURLs((prev) => {
      const next = prev.includes(url) ? prev.filter((u) => u !== url) : [...prev, url];
      setCustomURLs(next.join(", "));
      return next;
    });
  };

  const selectPortalBatch = (urls: string[]) => {
    setSelectedPortalURLs((prev) => {
      const set = new Set(prev);
      urls.forEach((u) => set.add(u));
      const next = Array.from(set);
      setCustomURLs(next.join(", "));
      return next;
    });
  };

  const clearSelectedPortals = () => {
    setSelectedPortalURLs([]);
    setCustomURLs("");
  };

  const inspectTask = async (id: string) => {
    const [res, sq, ap] = await Promise.all([
      apiFetch(`/api/tasks/${id}`).catch(() => null),
      apiFetch<{ items: any[] }>(`/api/tasks/${id}/side-questions`).catch(() => ({ items: [] })),
      apiFetch<{ approaches: any[] }>(`/api/tasks/${id}/approaches`).catch(() => ({ approaches: [] })),
    ]);
    if (res) setSelected(res);
    setSideQuestions(sq.items || []);
    setApproaches(ap.approaches || []);
  };

  const spawnSpecialistWorker = async (taskId: string) => {
    setMsg("");
    try {
      const res = await apiFetch<any>(`/api/tasks/${taskId}/spawn-worker`, {
        method: "POST",
        body: JSON.stringify({
          name: "Adaptive Recruitment Specialist",
          strategy: "operator_specialist_boost",
          instruction: "Pursue alternative job boards and adjacent titles to accelerate goal completion.",
        }),
      });
      setMsg(`Spawned specialist worker "${res.agent_key}" (live_attached=${res.live_attached}).`);
      emitToast({ title: "Specialist Worker Spawned", message: `Added ${res.agent_key} to active worker pool.`, variant: "success" });
      await inspectTask(taskId);
    } catch (err: any) {
      setMsg(`Spawn error: ${err.message}`);
      emitToast({ title: "Worker Spawn Failed", message: err.message, variant: "error" });
    }
  };

  const toggleArchive = async (taskId: string, archived: boolean) => {
    await apiFetch(`/api/tasks/${taskId}/archive`, { method: "POST", body: JSON.stringify({ archived }) });
    await loadTasks();
  };

  useEffect(() => {
    loadTasks();
    const t = setInterval(loadTasks, 5000);
    return () => clearInterval(t);
  }, []);

  const applyTemplate = (tpl: any) => {
    setName(tpl.name || "");
    setInstruction(tpl.instruction || "");
    setJobTitles((tpl.job_titles || []).join(", "));
    setCountries((tpl.countries || []).join(", "));
    setPortalsSel((tpl.selected_portals || []).join(", "));
    setMinMatch(Number(tpl.min_match_threshold || 65));
    setTargetApps(Number(tpl.target_applications || 25));
    setConcurrency(Number(tpl.worker_concurrency || 3));
    setPolicy(tpl.submission_policy || "fill_and_approve");
    setMsg(`Hydrated wizard from template "${tpl.name}".`);
  };

  const saveAsTemplate = async () => {
    const splitCSV = (s: string) => s.split(",").map((x) => x.trim()).filter(Boolean);
    try {
      await apiFetch("/api/task-templates", {
        method: "POST",
        body: JSON.stringify({
          name: name || `Custom Campaign ${new Date().toLocaleTimeString()}`,
          category: "custom",
          description: instruction.slice(0, 140),
          instruction,
          job_titles: splitCSV(jobTitles),
          countries: splitCSV(countries),
          selected_portals: splitCSV(portalsSel),
          min_match_threshold: Number(minMatch) || 65,
          target_applications: Number(targetApps) || 20,
          worker_concurrency: Number(concurrency) || 3,
          submission_policy: policy,
        }),
      });
      setMsg("Saved reusable campaign template.");
      await loadTasks();
    } catch (err: any) {
      setMsg(`Template error: ${err.message}`);
    }
  };

  const createTask = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!profileReady) {
      const warn = profileReadyMsg || "Please upload your CV, link your LinkedIn profile, or fill in your candidate profile in /candidate before starting a job search.";
      setMsg(warn);
      emitToast({ title: "CV / Candidate Profile Required", message: warn, variant: "warning" });
      return;
    }
    setMsg("");
    setCreatingTask(true);
    try {
      const splitCSV = (s: string) => s.split(",").map((x) => x.trim()).filter(Boolean);
      const res = await apiFetch<{ id: string }>("/api/tasks", {
        method: "POST",
        body: JSON.stringify({
          name: name.trim(),
          description: description.trim(),
          instruction: instruction.trim(),
          search_all_portals: searchAllPortals,
          search_web_portals: searchWebPortals,
          job_titles: splitCSV(jobTitles),
          countries: splitCSV(countries),
          cities: splitCSV(cities),
          min_salary_eur: Number(minSalary) || 0,
          min_match_threshold: Number(minMatch) || 45,
          target_applications: unlimited ? 0 : (Number(targetApps) || 0),
          unlimited_target: unlimited,
          require_visa_sponsorship: requireVisa,
          custom_urls: customURLs.split(/\n|,/).map((x) => x.trim()).filter(Boolean),
          selected_portals: splitCSV(portalsSel),
          worker_concurrency: Number(concurrency) || 8,
          max_token_budget: Number(maxTokens) || 2000000,
          max_spend_usd: Number(maxSpend) || 25,
          submission_policy: policy,
          auto_start: autoStart,
        }),
      });
      setShowWizard(false);
      setName("");
      setDescription("");
      setInstruction("");
      setMsg(`Task ${res.id.slice(0, 8)} created successfully.`);
      emitToast({ title: "Autonomous Task Created", message: `Task ${res.id.slice(0, 8)} launched with Planner + workers.`, variant: "success" });
      await loadTasks();
      await inspectTask(res.id);
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
      emitToast({ title: "Task Creation Failed", message: err.message, variant: "error" });
    } finally {
      setCreatingTask(false);
    }
  };

  const taskAction = async (id: string, action: "start" | "pause" | "resume" | "cancel" | "delete") => {
    try {
      if (action === "delete") {
        await apiFetch(`/api/tasks/${id}`, { method: "DELETE" });
        if (selected?.task?.id === id) setSelected(null);
        if (workspaceTaskId === id) setWorkspaceTaskId(null);
      } else {
        await apiFetch(`/api/tasks/${id}/${action}`, { method: "POST" });
      }
      await loadTasks();
      if (selected?.task?.id === id && action !== "delete") await inspectTask(id);
      emitToast({ title: `Task ${action.charAt(0).toUpperCase() + action.slice(1)}`, message: `Action "${action}" applied cleanly.`, variant: action === "cancel" || action === "delete" ? "warning" : "success" });
    } catch (err: any) {
      setMsg(`Action error: ${err.message}`);
      emitToast({ title: "Task Action Failed", message: err.message, variant: "error" });
    }
  };

  const intentAction = async (
    taskId: string,
    intentId: string,
    action: "pause" | "resume" | "retry" | "cancel" | "steer",
    note?: string
  ) => {
    try {
      await apiFetch(`/api/tasks/${taskId}/intents/${intentId}/${action}`, {
        method: "POST",
        body: action === "steer" ? JSON.stringify({ note }) : undefined,
      });
      if (action === "steer") {
        setSteerOpenId(null);
        setSteerNote("");
      }
      setMsg(`Intent ${action} applied.`);
      await inspectTask(taskId);
    } catch (err: any) {
      setMsg(`Intent action error: ${err.message}`);
    }
  };

  const askSideQuestion = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selected?.task?.id || !btwInput.trim()) return;
    setBtwBusy(true);
    try {
      await apiFetch(`/api/tasks/${selected.task.id}/side-questions`, {
        method: "POST",
        body: JSON.stringify({ question: btwInput.trim() }),
      });
      setBtwInput("");
      await inspectTask(selected.task.id);
    } catch (err: any) {
      setMsg(`/btw error: ${err.message}`);
    } finally {
      setBtwBusy(false);
    }
  };

  const clearSideQuestions = async () => {
    if (!selected?.task?.id) return;
    await apiFetch(`/api/tasks/${selected.task.id}/side-questions`, { method: "DELETE" }).catch(() => {});
    setSideQuestions([]);
  };

  if (workspaceTaskId) {
    return (
      <TaskWorkspace
        taskId={workspaceTaskId}
        onBack={() => setWorkspaceTaskId(null)}
        onTaskAction={taskAction}
      />
    );
  }

  return (
    <div className="space-y-6">
      <SmartPreloader open={creatingTask} title="Decomposing Goal & Launching Workers…" subtitle="Goal Agent is structuring your search targets via LLM and spawning worker lanes" />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Autonomous Job-Search Tasks</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Persistent background Planner + N-Worker loops with reusable templates, mid-flight intent steering, and <code>/btw</code> context Q&amp;A.
          </p>
        </div>
        <div className="flex gap-2">
          <button onClick={loadTasks} className="btn-secondary flex items-center gap-1.5">
            <RefreshCw className="w-4 h-4" /> Refresh
          </button>
          <button onClick={() => setShowWizard(!showWizard)} className="btn-primary flex items-center gap-1.5">
            <Plus className="w-4 h-4" /> {showWizard ? "Close Wizard" : "Create Task"}
          </button>
        </div>
      </div>

      {!profileReady && (
        <div className="card p-4 border-amber-500/40 bg-amber-500/10 text-amber-900 dark:text-amber-200 flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-start gap-2.5 text-xs">
            <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5 text-amber-600 dark:text-amber-400" />
            <div className="space-y-0.5">
              <div className="font-semibold">CV, LinkedIn, or Candidate Profile Required Before Searching</div>
              <div>
                {profileReadyMsg || "Upload your CV, link your LinkedIn profile, or fill in your candidate details before creating or starting a job-search task."}
              </div>
            </div>
          </div>
          <a href="/candidate" className="btn-primary text-xs shrink-0">
            Complete Profile / Upload CV →
          </a>
        </div>
      )}

      {msg && <div className="card p-3 text-sm border-teal-500/40 bg-teal-500/10">{msg}</div>}

      {showWizard && (
        <form onSubmit={createTask} className="card p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 className="font-semibold text-base">Create Autonomous Job-Search Task</h2>
              <p className="text-xs text-[var(--fg-muted)]">
                Describe your goal in plain language — the <code>prompt-goal-refiner</code> skill automatically extracts countries, freshness, remote mode, and portals.
              </p>
            </div>
            <button type="button" onClick={saveAsTemplate} className="btn-secondary !py-1 text-xs flex items-center gap-1.5">
              <BookmarkPlus className="w-3.5 h-3.5 text-teal-500" /> Save as Template
            </button>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div>
              <label className="text-xs font-medium block mb-1">Task Name (optional — auto-generated from goal)</label>
              <input
                className="input-field"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. America Remote Jobs (<=72h)"
              />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Description (optional)</label>
              <input
                className="input-field"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Brief note or extra context for this campaign"
              />
            </div>
          </div>

          <div>
            <label className="text-xs font-semibold block mb-1">
              Job Search Goal <span className="text-teal-500">*</span>
            </label>
            <textarea
              className="input-field min-h-[96px]"
              value={instruction}
              onChange={(e) => setInstruction(e.target.value)}
              placeholder="e.g. Apply for all kinds of remote jobs in America posted within the last 72 hours using my candidate information"
              required
            />
          </div>

          {/* Clean 2-Option Discovery Source Selector */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <label
              className={`flex items-start gap-2.5 p-3 rounded-lg border cursor-pointer transition ${
                searchAllPortals ? "border-teal-500 bg-teal-500/10" : "border-[var(--border)] bg-[var(--surface-muted)]"
              }`}
            >
              <input
                type="checkbox"
                checked={searchAllPortals}
                onChange={(e) => setSearchAllPortals(e.target.checked)}
                className="accent-teal-500 mt-0.5"
              />
              <div className="text-xs">
                <div className="font-semibold">Select All Database Portals</div>
                <div className="text-[var(--fg-muted)] mt-0.5">
                  Search all built-in ATS &amp; regional portals automatically matched to your goal.
                </div>
              </div>
            </label>

            <label
              className={`flex items-start gap-2.5 p-3 rounded-lg border cursor-pointer transition ${
                searchWebPortals ? "border-teal-500 bg-teal-500/10" : "border-[var(--border)] bg-[var(--surface-muted)]"
              }`}
            >
              <input
                type="checkbox"
                checked={searchWebPortals}
                onChange={(e) => setSearchWebPortals(e.target.checked)}
                className="accent-teal-500 mt-0.5"
              />
              <div className="text-xs">
                <div className="font-semibold">Search the Open Web for Job Portals</div>
                <div className="text-[var(--fg-muted)] mt-0.5">
                  Live web search for direct ATS postings and country career boards beyond the database.
                </div>
              </div>
            </label>
          </div>

          <div className="flex items-center justify-between pt-1">
            <button
              type="button"
              onClick={() => setShowAdvanced(!showAdvanced)}
              className="text-xs text-[var(--fg-muted)] hover:text-[var(--fg)] underline underline-offset-4"
            >
              {showAdvanced ? "Hide Advanced Options" : "Show Advanced Options (optional: custom URLs, templates, limits)"}
            </button>
            <div className="flex items-center gap-2">
              <button type="button" onClick={() => setShowWizard(false)} className="btn-secondary">Cancel</button>
              <button type="submit" disabled={creatingTask} className="btn-primary">
                {creatingTask ? "Launching..." : "Launch Autonomous Task"}
              </button>
            </div>
          </div>

          {showAdvanced && (
            <div className="pt-3 border-t border-[var(--border)] space-y-4">
              {templates.length > 0 && (
                <div className="space-y-1.5">
                  <div className="text-[11px] font-semibold uppercase tracking-wide text-[var(--fg-muted)]">
                    Quick-Start Campaign Templates
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {templates.map((tpl) => (
                      <button
                        key={tpl.id}
                        type="button"
                        onClick={() => applyTemplate(tpl)}
                        className="px-2.5 py-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] hover:border-teal-500 text-xs text-left transition"
                      >
                        <span className="font-medium">{tpl.name}</span>
                        <span className="ml-1.5 text-[10px] text-[var(--fg-muted)] uppercase">({tpl.category})</span>
                      </button>
                    ))}
                  </div>
                </div>
              )}

              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                <div>
                  <label className="text-xs font-medium block mb-1">Override Job Titles (CSV)</label>
                  <input className="input-field" value={jobTitles} onChange={(e) => setJobTitles(e.target.value)} placeholder="Leave blank to auto-parse from goal" />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Override Countries (CSV)</label>
                  <input className="input-field" value={countries} onChange={(e) => setCountries(e.target.value)} placeholder="Leave blank to auto-parse from goal" />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Submission Policy</label>
                  <select className="input-field" value={policy} onChange={(e) => setPolicy(e.target.value)}>
                    <option value="auto_low_risk">Auto-Submit Eligible Roles (Recommended)</option>
                    <option value="fill_and_approve">Fill Forms &amp; Request Human Approval</option>
                    <option value="prepare_only">Prepare Only (CV + Cover Letter)</option>
                  </select>
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Specific Portal Adapters (CSV)</label>
                  <input className="input-field font-mono text-xs" value={portalsSel} onChange={(e) => setPortalsSel(e.target.value)} placeholder="Blank = all matched portals" />
                </div>
                <div className="md:col-span-2">
                  <label className="text-xs font-medium block mb-1">Custom Target URLs (optional)</label>
                  <textarea
                    className="input-field font-mono text-xs min-h-[48px]"
                    value={customURLs}
                    onChange={(e) => {
                      setCustomURLs(e.target.value);
                      setSelectedPortalURLs(e.target.value.split(/\n|,/).map((x) => x.trim()).filter(Boolean));
                    }}
                    placeholder="https://example.com/careers"
                  />
                </div>
              </div>

              <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                <div>
                  <label className="text-xs font-medium block mb-1">Min Match %</label>
                  <input className="input-field" type="number" min={0} max={100} value={minMatch} onChange={(e) => setMinMatch(Number(e.target.value))} />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Target Limit</label>
                  <input className="input-field" type="number" min={0} value={targetApps} onChange={(e) => setTargetApps(Number(e.target.value))} disabled={unlimited} />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Workers</label>
                  <input className="input-field" type="number" min={1} max={16} value={concurrency} onChange={(e) => setConcurrency(Number(e.target.value))} />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Min Salary (€)</label>
                  <input className="input-field" type="number" value={minSalary} onChange={(e) => setMinSalary(Number(e.target.value))} />
                </div>
                <div>
                  <label className="text-xs font-medium block mb-1">Max Spend ($)</label>
                  <input className="input-field" type="number" step="0.5" value={maxSpend} onChange={(e) => setMaxSpend(Number(e.target.value))} />
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-6 text-xs">
                <label className="flex items-center gap-2"><input type="checkbox" checked={unlimited} onChange={(e) => setUnlimited(e.target.checked)} /> Unlimited Applications (default)</label>
                <label className="flex items-center gap-2"><input type="checkbox" checked={requireVisa} onChange={(e) => setRequireVisa(e.target.checked)} /> Prioritize Visa Sponsorship</label>
                <label className="flex items-center gap-2"><input type="checkbox" checked={autoStart} onChange={(e) => setAutoStart(e.target.checked)} /> Start Immediately</label>
              </div>
            </div>
          )}
        </form>
      )}

      {/* Current / Archived Tabs (ARTEX Layout) */}
      <div className="flex items-center gap-2">
        <Button variant={taskTab === "current" ? "default" : "outline"} size="sm" onClick={() => setTaskTab("current")}>
          Current tasks ({tasks.filter((t) => !t.archived).length})
        </Button>
        <Button variant={taskTab === "archived" ? "default" : "outline"} size="sm" onClick={() => setTaskTab("archived")}>
          Archived ({tasks.filter((t) => t.archived).length})
        </Button>
      </div>

      {/* Task List & Detail Split */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div className="lg:col-span-2 space-y-3">
          {tasksLoading ? (
            <CardGridSkeleton count={3} />
          ) : tasks.filter((t) => (taskTab === "archived" ? !!t.archived : !t.archived)).length === 0 ? (
            <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">
              No {taskTab} tasks. Click <strong>Create Task</strong> to start autonomous recruitment discovery.
            </div>
          ) : (
            tasks
              .filter((t) => (taskTab === "archived" ? !!t.archived : !t.archived))
              .map((t) => (
              <div key={t.id} onClick={() => setWorkspaceTaskId(t.id)} className={`card p-4 cursor-pointer transition hover:border-teal-500/60 ${selected?.task?.id === t.id ? "border-teal-500" : ""}`}>
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-semibold">{t.name}</span>
                      <span className={`badge ${statusColor(t.status)}`}>{t.status}</span>
                      <span className="badge bg-[var(--surface-muted)]">{t.submission_policy}</span>
                    </div>
                    <p className="text-xs text-[var(--fg-muted)] mt-1 line-clamp-2">{t.instruction}</p>
                  </div>
                  <div className="flex items-center gap-1.5" onClick={(e) => e.stopPropagation()}>
                    {(t.status === "draft" || t.status === "paused") && (
                      <button onClick={() => taskAction(t.id, "start")} className="btn-primary !px-2.5 !py-1 text-xs flex items-center gap-1"><Play className="w-3 h-3" /> Start</button>
                    )}
                    {t.status === "running" && (
                      <button onClick={() => taskAction(t.id, "pause")} className="btn-secondary !px-2.5 !py-1 text-xs flex items-center gap-1"><Pause className="w-3 h-3" /> Pause</button>
                    )}
                    {(t.status === "running" || t.status === "paused") && (
                      <button onClick={() => taskAction(t.id, "cancel")} className="btn-secondary !px-2.5 !py-1 text-xs flex items-center gap-1"><Square className="w-3 h-3" /> Stop</button>
                    )}
                    <button onClick={() => toggleArchive(t.id, !t.archived)} className="btn-secondary !px-2 !py-1 text-xs" title={t.archived ? "Restore" : "Archive"}>
                      <Archive className="w-3.5 h-3.5" />
                    </button>
                    <button onClick={() => taskAction(t.id, "delete")} className="btn-secondary !px-2 !py-1 text-xs text-rose-500"><Trash2 className="w-3.5 h-3.5" /></button>
                  </div>
                </div>
                <div className="grid grid-cols-4 gap-2 mt-3 pt-3 border-t border-[var(--border)] text-xs text-[var(--fg-muted)]">
                  <div>Discovered: <strong className="text-[var(--fg)]">{t.progress_summary?.vacancies_discovered ?? 0}</strong></div>
                  <div>Analysed: <strong className="text-[var(--fg)]">{t.progress_summary?.vacancies_analyzed ?? 0}</strong></div>
                  <div>Submitted: <strong className="text-emerald-500">{t.progress_summary?.applications_submitted ?? 0}</strong></div>
                  <div>Workers: <strong className="text-[var(--fg)]">{t.worker_concurrency}</strong> · Tokens: {Number(t.tokens_used || 0).toLocaleString()}</div>
                </div>
              </div>
            ))
          )}
        </div>

        {/* Planner, Per-Intent Intervention & /btw Side Questions */}
        <div className="space-y-4">
          <div className="card p-4 space-y-4">
            <h2 className="font-semibold text-sm">Planner Todo & Worker Intents</h2>
            {!selected ? (
              <div className="text-xs text-[var(--fg-muted)]">
                Select a task to inspect Goal decomposition, Planner todolist, per-intent intervention (pause/steer/retry), and <code>/btw</code> side questions.
              </div>
            ) : (
              <div className="space-y-4 text-xs">
                <div>
                  <div className="font-semibold text-[var(--fg-muted)] uppercase text-[10px] mb-1">Persistent Planner Todolist</div>
                  <div className="space-y-1">
                    {(selected.todo || []).map((item: any) => (
                      <div key={item.key} className="flex items-center justify-between p-2 rounded bg-[var(--surface-muted)]">
                        <span>{item.title}</span>
                        <span className={`badge ${statusColor(item.status)}`}>{item.status}</span>
                      </div>
                    ))}
                  </div>
                </div>
                <div>
                  <div className="font-semibold text-[var(--fg-muted)] uppercase text-[10px] mb-1">
                    Dispatched Intents ({(selected.intents || []).length})
                  </div>
                  <div className="space-y-2 max-h-72 overflow-y-auto">
                    {(selected.intents || []).map((it: any) => (
                      <div key={it.id} className="p-2.5 rounded bg-[var(--surface-muted)] space-y-1.5">
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-medium truncate">{it.title}</span>
                          <div className="flex items-center gap-1 shrink-0">
                            {it.is_paused && <span className="badge bg-amber-500/20 text-amber-400">paused</span>}
                            <span className={`badge ${statusColor(it.status)}`}>{it.status}</span>
                          </div>
                        </div>
                        <div className="text-[11px] text-[var(--fg-muted)]">
                          {it.worker_role} {it.claimed_by ? `· ${it.claimed_by}` : ""} · {formatDateTime(it.created_at)}
                        </div>
                        {Array.isArray(it.steer_notes) && it.steer_notes.length > 0 && (
                          <div className="text-[11px] text-teal-400 bg-teal-500/10 rounded px-2 py-1">
                            Steer: {it.steer_notes[it.steer_notes.length - 1]?.note}
                          </div>
                        )}
                        {it.error_message && <div className="text-rose-400">{it.error_message}</div>}

                        <div className="flex flex-wrap gap-1 pt-1">
                          {it.is_paused ? (
                            <button onClick={() => intentAction(selected.task.id, it.id, "resume")} className="px-2 py-0.5 rounded bg-emerald-500/15 text-emerald-400 hover:bg-emerald-500/25 text-[10px] flex items-center gap-1">
                              <Play className="w-2.5 h-2.5" /> Resume
                            </button>
                          ) : (
                            <button onClick={() => intentAction(selected.task.id, it.id, "pause")} className="px-2 py-0.5 rounded bg-amber-500/15 text-amber-400 hover:bg-amber-500/25 text-[10px] flex items-center gap-1">
                              <Pause className="w-2.5 h-2.5" /> Pause
                            </button>
                          )}
                          <button onClick={() => intentAction(selected.task.id, it.id, "retry")} className="px-2 py-0.5 rounded bg-sky-500/15 text-sky-400 hover:bg-sky-500/25 text-[10px] flex items-center gap-1">
                            <RotateCcw className="w-2.5 h-2.5" /> Retry
                          </button>
                          <button onClick={() => setSteerOpenId(steerOpenId === it.id ? null : it.id)} className="px-2 py-0.5 rounded bg-teal-500/15 text-teal-400 hover:bg-teal-500/25 text-[10px] flex items-center gap-1">
                            <Compass className="w-2.5 h-2.5" /> Steer
                          </button>
                          <button onClick={() => intentAction(selected.task.id, it.id, "cancel")} className="px-2 py-0.5 rounded bg-rose-500/15 text-rose-400 hover:bg-rose-500/25 text-[10px] flex items-center gap-1">
                            <X className="w-2.5 h-2.5" /> Cancel
                          </button>
                        </div>

                        {steerOpenId === it.id && (
                          <div className="flex gap-1.5 pt-1">
                            <Input
                              value={steerNote}
                              onChange={(e) => setSteerNote(e.target.value)}
                              placeholder="Mid-flight worker guidance…"
                              className="h-7 text-xs"
                            />
                            <Button
                              size="sm"
                              type="button"
                              className="h-7 px-2 text-xs"
                              onClick={() => intentAction(selected.task.id, it.id, "steer", steerNote)}
                            >
                              Send
                            </Button>
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            )}
          </div>

          {/* Adaptive Multi-Approach Strategy Pivots & Auto-Worker Creator */}
          {selected && (
            <Card>
              <CardHeader className="pb-2">
                <div className="flex items-center justify-between gap-2">
                  <CardTitle className="text-sm flex items-center gap-1.5">
                    <GitBranch className="w-4 h-4 text-purple-600 dark:text-purple-400" /> Adaptive Approaches &amp; Auto-Workers
                  </CardTitle>
                  <Button variant="outline" size="sm" className="h-7 text-[11px]" onClick={() => spawnSpecialistWorker(selected.task.id)}>
                    <Sparkles className="w-3 h-3 mr-1" /> Spawn Worker
                  </Button>
                </div>
                <CardDescription className="text-[11px]">
                  Automatically spawns new specialist workers &amp; pivots strategy whenever the goal remains unmet.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-2 text-xs">
                {approaches.length === 0 ? (
                  <div className="text-[11px] text-muted-foreground">
                    Approach #1 (Primary Configured Sources) active. Adaptive pivots trigger automatically if target applications remain unmet.
                  </div>
                ) : (
                  approaches.map((ap) => (
                    <div key={ap.id} className="p-2.5 rounded-lg border border-border bg-muted/40 space-y-1">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-semibold">#{ap.approach_num} {ap.title}</span>
                        <span className={`badge ${statusColor(ap.status)}`}>{ap.status}</span>
                      </div>
                      <div className="text-[11px] text-muted-foreground">{ap.rationale}</div>
                      {ap.spawned_worker_key && (
                        <div className="font-mono text-[10px] text-purple-600 dark:text-purple-400">
                          Worker: {ap.spawned_worker_key} · intents={ap.intents_dispatched}
                        </div>
                      )}
                    </div>
                  ))
                )}
              </CardContent>
            </Card>
          )}

          {/* /btw Read-Only Side Questions Panel */}
          {selected && (
            <Card>
              <CardHeader className="pb-2">
                <div className="flex items-center justify-between gap-2">
                  <CardTitle className="text-sm flex items-center gap-1.5">
                    <MessageCircleQuestion className="w-4 h-4 text-teal-500" /> /btw Side Questions
                  </CardTitle>
                  {sideQuestions.length > 0 && (
                    <Button variant="ghost" size="sm" onClick={clearSideQuestions} className="h-6 text-[11px] text-muted-foreground">
                      Clear
                    </Button>
                  )}
                </div>
                <CardDescription className="text-[11px]">
                  Ask read-only snapshot questions about this task without pausing workers.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-3">
                <form onSubmit={askSideQuestion} className="flex gap-1.5">
                  <Input
                    value={btwInput}
                    onChange={(e) => setBtwInput(e.target.value)}
                    placeholder="e.g. Which German roles matched >=80%?"
                    className="h-8 text-xs"
                    disabled={btwBusy}
                  />
                  <Button type="submit" size="sm" className="h-8 px-2.5" disabled={btwBusy || !btwInput.trim()}>
                    <Send className="w-3.5 h-3.5" />
                  </Button>
                </form>

                <div className="space-y-2 max-h-64 overflow-y-auto">
                  {sideQuestions.length === 0 ? (
                    <div className="text-[11px] text-muted-foreground">No <code>/btw</code> questions asked for this task yet.</div>
                  ) : (
                    sideQuestions.map((sq) => (
                      <div key={sq.id} className="space-y-1.5 p-2 rounded-lg bg-muted/50">
                        <Message align="end">
                          <MessageContent className="text-xs rounded-lg bg-teal-500/15 text-foreground py-1.5 px-2.5">{sq.question}</MessageContent>
                        </Message>
                        <Message align="start">
                          <MessageContent className="text-xs whitespace-pre-wrap rounded-lg bg-card border border-border py-1.5 px-2.5">{sq.answer}</MessageContent>
                        </Message>
                        <div className="flex items-center justify-between text-[10px] text-muted-foreground px-1">
                          <Badge variant="secondary" className="text-[10px]">{sq.model_used}</Badge>
                          <span>{formatDateTime(sq.created_at)}</span>
                        </div>
                      </div>
                    ))
                  )}
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
