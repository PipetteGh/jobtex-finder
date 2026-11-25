"use client";

import React, { useEffect, useState } from "react";
import { Pause, Play, Plus, RefreshCw, Square, Trash2 } from "lucide-react";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function TasksPage() {
  const [tasks, setTasks] = useState<any[]>([]);
  const [selected, setSelected] = useState<any>(null);
  const [showWizard, setShowWizard] = useState(false);
  const [msg, setMsg] = useState("");

  // Wizard fields (Section 16)
  const [name, setName] = useState("");
  const [instruction, setInstruction] = useState(
    "Find 50 suitable Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer and Security Architect positions in Germany, Austria, Netherlands and UK. Use my uploaded CV and LinkedIn profile, prioritize English-speaking roles offering visa sponsorship with >=70% match."
  );
  const [jobTitles, setJobTitles] = useState("Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer");
  const [countries, setCountries] = useState("Germany, Austria, Netherlands, United Kingdom");
  const [cities, setCities] = useState("Berlin, Munich, Vienna, Amsterdam");
  const [minSalary, setMinSalary] = useState(75000);
  const [minMatch, setMinMatch] = useState(65);
  const [targetApps, setTargetApps] = useState(25);
  const [unlimited, setUnlimited] = useState(false);
  const [requireVisa, setRequireVisa] = useState(true);
  const [customURLs, setCustomURLs] = useState("");
  const [portalsSel, setPortalsSel] = useState("arbeitnow, remotive, greenhouse, mock_test");
  const [concurrency, setConcurrency] = useState(3);
  const [maxTokens, setMaxTokens] = useState(2000000);
  const [maxSpend, setMaxSpend] = useState(20);
  const [policy, setPolicy] = useState("fill_and_approve");
  const [autoStart, setAutoStart] = useState(true);

  const loadTasks = async () => {
    const res = await apiFetch<{ tasks: any[] }>("/api/tasks").catch(() => ({ tasks: [] }));
    setTasks(res.tasks || []);
  };

  const inspectTask = async (id: string) => {
    const res = await apiFetch(`/api/tasks/${id}`).catch(() => null);
    if (res) setSelected(res);
  };

  useEffect(() => {
    loadTasks();
    const t = setInterval(loadTasks, 5000);
    return () => clearInterval(t);
  }, []);

  const createTask = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      const splitCSV = (s: string) => s.split(",").map((x) => x.trim()).filter(Boolean);
      const res = await apiFetch<{ id: string }>("/api/tasks", {
        method: "POST",
        body: JSON.stringify({
          name: name || "Autonomous European Cybersecurity Search",
          instruction,
          job_titles: splitCSV(jobTitles),
          countries: splitCSV(countries),
          cities: splitCSV(cities),
          min_salary_eur: Number(minSalary) || 0,
          min_match_threshold: Number(minMatch) || 65,
          target_applications: Number(targetApps) || 20,
          unlimited_target: unlimited,
          require_visa_sponsorship: requireVisa,
          custom_urls: customURLs.split(/\n|,/).map((x) => x.trim()).filter(Boolean),
          selected_portals: splitCSV(portalsSel),
          worker_concurrency: Number(concurrency) || 3,
          max_token_budget: Number(maxTokens) || 2000000,
          max_spend_usd: Number(maxSpend) || 20,
          submission_policy: policy,
          auto_start: autoStart,
        }),
      });
      setShowWizard(false);
      setName("");
      setMsg(`Task ${res.id.slice(0, 8)} created successfully.`);
      await loadTasks();
      await inspectTask(res.id);
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const taskAction = async (id: string, action: "start" | "pause" | "resume" | "cancel" | "delete") => {
    try {
      if (action === "delete") {
        await apiFetch(`/api/tasks/${id}`, { method: "DELETE" });
        if (selected?.task?.id === id) setSelected(null);
      } else {
        await apiFetch(`/api/tasks/${id}/${action}`, { method: "POST" });
      }
      await loadTasks();
      if (selected?.task?.id === id && action !== "delete") await inspectTask(id);
    } catch (err: any) {
      setMsg(`Action error: ${err.message}`);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Autonomous Job-Search Tasks</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Persistent background Planner + N-Worker loops surviving browser closures and server restarts.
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

      {msg && <div className="card p-3 text-sm border-teal-500/40 bg-teal-500/10">{msg}</div>}

      {showWizard && (
        <form onSubmit={createTask} className="card p-5 space-y-4">
          <h2 className="font-semibold text-base">Task Creation Wizard (Natural Language + Structured Constraints)</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div>
              <label className="text-xs font-medium block mb-1">Task Name</label>
              <input className="input-field" value={name} onChange={(e) => setName(e.target.value)} placeholder="EU Cybersecurity 2026 Campaign" />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Submission Authorization Policy</label>
              <select className="input-field" value={policy} onChange={(e) => setPolicy(e.target.value)}>
                <option value="prepare_only">Prepare Only (CV + Cover Letter)</option>
                <option value="fill_and_approve">Fill Forms & Request Human Approval (Recommended)</option>
                <option value="auto_low_risk">Auto-Submit Low-Risk (Still gates legal declarations)</option>
              </select>
            </div>
          </div>

          <div>
            <label className="text-xs font-medium block mb-1">Natural-Language Objective (Goal Agent parses constraints & URLs)</label>
            <textarea className="input-field min-h-[84px]" value={instruction} onChange={(e) => setInstruction(e.target.value)} required />
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
            <div>
              <label className="text-xs font-medium block mb-1">Job Titles (CSV)</label>
              <input className="input-field" value={jobTitles} onChange={(e) => setJobTitles(e.target.value)} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Countries (CSV)</label>
              <input className="input-field" value={countries} onChange={(e) => setCountries(e.target.value)} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Cities (CSV)</label>
              <input className="input-field" value={cities} onChange={(e) => setCities(e.target.value)} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Active Portal Adapters (CSV)</label>
              <input className="input-field font-mono text-xs" value={portalsSel} onChange={(e) => setPortalsSel(e.target.value)} />
            </div>
            <div className="md:col-span-2">
              <label className="text-xs font-medium block mb-1">Custom Target URLs (e.g., https://www.stellenanzeigen.de/ or local mock employer)</label>
              <input className="input-field font-mono text-xs" value={customURLs} onChange={(e) => setCustomURLs(e.target.value)} placeholder="https://www.stellenanzeigen.de/, http://127.0.0.1:9388/mock-employer" />
            </div>
          </div>

          <div className="grid grid-cols-2 md:grid-cols-6 gap-3">
            <div>
              <label className="text-xs font-medium block mb-1">Min Salary (€)</label>
              <input className="input-field" type="number" value={minSalary} onChange={(e) => setMinSalary(Number(e.target.value))} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Min Match %</label>
              <input className="input-field" type="number" min={0} max={100} value={minMatch} onChange={(e) => setMinMatch(Number(e.target.value))} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Target Apps</label>
              <input className="input-field" type="number" min={1} value={targetApps} onChange={(e) => setTargetApps(Number(e.target.value))} disabled={unlimited} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Workers</label>
              <input className="input-field" type="number" min={1} max={16} value={concurrency} onChange={(e) => setConcurrency(Number(e.target.value))} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Max Tokens</label>
              <input className="input-field" type="number" value={maxTokens} onChange={(e) => setMaxTokens(Number(e.target.value))} />
            </div>
            <div>
              <label className="text-xs font-medium block mb-1">Max Spend ($)</label>
              <input className="input-field" type="number" step="0.5" value={maxSpend} onChange={(e) => setMaxSpend(Number(e.target.value))} />
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-6 text-xs">
            <label className="flex items-center gap-2"><input type="checkbox" checked={requireVisa} onChange={(e) => setRequireVisa(e.target.checked)} /> Prioritize Visa Sponsorship</label>
            <label className="flex items-center gap-2"><input type="checkbox" checked={unlimited} onChange={(e) => setUnlimited(e.target.checked)} /> Unlimited Application Target (Budget-Bounded)</label>
            <label className="flex items-center gap-2"><input type="checkbox" checked={autoStart} onChange={(e) => setAutoStart(e.target.checked)} /> Start Background Execution Immediately</label>
          </div>

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setShowWizard(false)} className="btn-secondary">Cancel</button>
            <button type="submit" className="btn-primary">Launch Autonomous Task</button>
          </div>
        </form>
      )}

      {/* Task List & Detail Split */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div className="lg:col-span-2 space-y-3">
          {tasks.length === 0 ? (
            <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">
              No tasks yet. Click <strong>Create Task</strong> to start autonomous recruitment discovery.
            </div>
          ) : (
            tasks.map((t) => (
              <div key={t.id} onClick={() => inspectTask(t.id)} className={`card p-4 cursor-pointer transition hover:border-teal-500/60 ${selected?.task?.id === t.id ? "border-teal-500" : ""}`}>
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

        {/* Planner & Intent Inspector */}
        <div className="card p-4 space-y-4">
          <h2 className="font-semibold text-sm">Planner Todo & Worker Intents</h2>
          {!selected ? (
            <div className="text-xs text-[var(--fg-muted)]">Select a task to inspect Goal decomposition, Planner todolist, dispatched intents, and execution traces.</div>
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
                <div className="font-semibold text-[var(--fg-muted)] uppercase text-[10px] mb-1">Dispatched Intents ({(selected.intents || []).length})</div>
                <div className="space-y-1.5 max-h-72 overflow-y-auto">
                  {(selected.intents || []).map((it: any) => (
                    <div key={it.id} className="p-2 rounded bg-[var(--surface-muted)] space-y-0.5">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-medium truncate">{it.title}</span>
                        <span className={`badge shrink-0 ${statusColor(it.status)}`}>{it.status}</span>
                      </div>
                      <div className="text-[11px] text-[var(--fg-muted)]">
                        {it.worker_role} {it.claimed_by ? `· ${it.claimed_by}` : ""} · {formatDateTime(it.created_at)}
                      </div>
                      {it.error_message && <div className="text-rose-400">{it.error_message}</div>}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
