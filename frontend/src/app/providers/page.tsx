"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle2, Cpu, FileCode2, Pencil, Plus, RefreshCw, Trash2, X, Zap } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { TokenUsagePanel } from "@/components/TokenUsagePanel";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

const ROLES = [
  { id: "main_brain", label: "Main Brain Coordinator" },
  { id: "goal_agent", label: "Goal Agent" },
  { id: "planner", label: "Planner Agent" },
  { id: "job_analysis", label: "Job Analysis Worker" },
  { id: "cv_extraction", label: "CV & LinkedIn Extractor" },
  { id: "cover_letter", label: "Cover Letter Writer" },
  { id: "browser_worker", label: "Browser Automation Worker" },
  { id: "auditor", label: "Independent Auditor" },
];

export default function ProvidersPage() {
  const [providers, setProviders] = useState<any[]>([]);
  const [usingDefaultFallback, setUsingDefaultFallback] = useState(false);
  const [llmQuota, setLlmQuota] = useState<any>(null);
  const [roles, setRoles] = useState<any[]>([]);
  const [usage, setUsage] = useState<any>(null);
  const [records, setRecords] = useState<any[]>([]);
  const [msg, setMsg] = useState("");

  const [editingId, setEditingId] = useState<string | null>(null);
  const [name, setName] = useState("");
  const [ptype, setPtype] = useState("ollama");
  const [baseURL, setBaseURL] = useState("http://localhost:11434");
  const [apiKey, setApiKey] = useState("");
  const [defaultModel, setDefaultModel] = useState("llama3.1:8b");
  const [budget, setBudget] = useState(50);
  const [policy, setPolicy] = useState("explicit_consent");
  const [isEnabled, setIsEnabled] = useState(true);

  const load = async () => {
    const [p, r, u, rec] = await Promise.all([
      apiFetch<{ providers: any[]; using_default_fallback?: boolean; llm_quota?: any }>("/api/llm/providers").catch(
        () => ({ providers: [], using_default_fallback: false, llm_quota: null })
      ),
      apiFetch<{ roles: any[] }>("/api/llm/roles").catch(() => ({ roles: [] })),
      apiFetch<{ usage: any }>("/api/llm/usage").catch(() => ({ usage: null })),
      apiFetch<{ records: any[] }>("/api/llm/records").catch(() => ({ records: [] })),
    ]);
    setProviders(p.providers || []);
    setUsingDefaultFallback(Boolean(p.using_default_fallback));
    setLlmQuota(p.llm_quota || null);
    setRoles(r.roles || []);
    setUsage(u.usage);
    setRecords(rec.records || []);
  };

  useEffect(() => {
    load();
  }, []);

  const resetForm = () => {
    setEditingId(null);
    setName("");
    setPtype("ollama");
    setBaseURL("http://localhost:11434");
    setApiKey("");
    setDefaultModel("llama3.1:8b");
    setBudget(50);
    setPolicy("explicit_consent");
    setIsEnabled(true);
  };

  const startEdit = (p: any) => {
    setEditingId(p.id);
    setName(p.name || "");
    setPtype(p.provider_type || "ollama");
    setBaseURL(p.base_url || "");
    setApiKey("");
    setDefaultModel(p.default_model || "");
    setBudget(Number(p.monthly_budget_usd ?? 50));
    setPolicy(p.data_sharing_policy || (p.provider_type === "ollama" ? "local_only" : "explicit_consent"));
    setIsEnabled(p.is_enabled !== false);
    setMsg(`Editing "${p.name}". Leave API Key blank to keep the existing encrypted key.`);
    if (typeof window !== "undefined") {
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
  };

  const saveProvider = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      const payload = {
        name,
        provider_type: ptype,
        base_url: baseURL,
        api_key: apiKey,
        default_model: defaultModel,
        is_enabled: isEnabled,
        is_local: ptype === "ollama",
        monthly_budget_usd: Number(budget) || 50,
        data_sharing_policy: ptype === "ollama" ? "local_only" : policy,
      };
      if (editingId) {
        await apiFetch(`/api/llm/providers/${editingId}`, {
          method: "PUT",
          body: JSON.stringify(payload),
        });
        setMsg(`Updated provider "${name}". Click Test to verify connectivity.`);
      } else {
        await apiFetch("/api/llm/providers", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        setMsg("Provider saved with AES-256-GCM encrypted API key.");
      }
      resetForm();
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const testProvider = async (id: string) => {
    setMsg("Testing provider connection…");
    try {
      const res = await apiFetch<{ models: any[] }>(`/api/llm/providers/${id}/test`, { method: "POST" });
      setMsg(`Connection healthy! Discovered ${res.models?.length || 0} model(s).`);
      await load();
    } catch (err: any) {
      setMsg(`Connection test failed: ${err.message}`);
      await load();
    }
  };

  const assignRole = async (agentRole: string, providerId: string) => {
    await apiFetch("/api/llm/roles", {
      method: "PUT",
      body: JSON.stringify({ agent_role: agentRole, provider_id: providerId, model_id: "", fallback_ids: [] }),
    });
    setMsg(`Updated role routing for ${agentRole}.`);
    await load();
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Multi-LLM Provider Router</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Configure Ollama, Anthropic Claude, OpenAI, DeepSeek, Google Gemini, or any OpenAI-compatible gateway with AES-256-GCM encryption, failover, role allocation, and wire-level LLM call telemetry.
          </p>
        </div>
        <button onClick={load} className="btn-secondary text-xs flex items-center gap-1.5">
          <RefreshCw className="w-3.5 h-3.5" /> Refresh Telemetry
        </button>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}
      {usingDefaultFallback && (
        <div
          className={`card p-3.5 text-xs space-y-1 ${
            llmQuota?.quota_exceeded
              ? "bg-rose-500/10 border-rose-500/40 text-rose-700 dark:text-rose-300"
              : "bg-amber-500/10 border-amber-500/30 text-amber-800 dark:text-amber-200"
          }`}
        >
          {llmQuota?.quota_exceeded ? (
            <>
              <div className="font-semibold">
                Free Starter Token Quota Reached ({Number(llmQuota.tokens_used || 0).toLocaleString()} /{" "}
                {Number(llmQuota.token_quota || 50000).toLocaleString()} tokens used)
              </div>
              <div>
                Please add and enable your own LLM API key below for unlimited usage, or contact the administrator at{" "}
                <a href="mailto:info@soluotech.com" className="underline font-semibold">
                  info@soluotech.com
                </a>{" "}
                to activate unlimited platform tokens (paid plan).
              </div>
            </>
          ) : llmQuota?.unlimited_platform_tokens ? (
            <>
              <div className="font-semibold text-emerald-700 dark:text-emerald-300">
                Unlimited Platform Tokens Activated
              </div>
              <div>
                Your account has unlimited access to the platform default LLM. You can also connect your own LLM provider below at any time.
              </div>
            </>
          ) : (
            <>
              <div className="font-semibold">
                Using Platform Starter Default LLM ({Number(llmQuota?.tokens_used || 0).toLocaleString()} /{" "}
                {Number(llmQuota?.token_quota || 50000).toLocaleString()} free starter tokens used)
              </div>
              <div>
                Connect your own LLM model &amp; API key below for unlimited usage, or contact{" "}
                <a href="mailto:info@soluotech.com" className="underline font-semibold">
                  info@soluotech.com
                </a>{" "}
                to activate unlimited platform tokens.
              </div>
            </>
          )}
        </div>
      )}

      {/* Usage Telemetry Bar */}
      {usage && (
        <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
          <div className="card p-4"><div className="text-xs text-[var(--fg-muted)]">Total Calls</div><div className="text-xl font-bold">{usage.total_requests}</div></div>
          <div className="card p-4"><div className="text-xs text-[var(--fg-muted)]">Input Tokens</div><div className="text-xl font-bold">{Number(usage.total_tokens_in || 0).toLocaleString()}</div></div>
          <div className="card p-4"><div className="text-xs text-[var(--fg-muted)]">Output Tokens</div><div className="text-xl font-bold">{Number(usage.total_tokens_out || 0).toLocaleString()}</div></div>
          <div className="card p-4"><div className="text-xs text-[var(--fg-muted)]">Est. Spend (USD)</div><div className="text-xl font-bold text-teal-500">${Number(usage.total_cost_usd || 0).toFixed(4)}</div></div>
        </div>
      )}

      <Tabs defaultValue="providers" className="space-y-4">
        <TabsList>
          <TabsTrigger value="providers">Providers &amp; Role Routing ({providers.length})</TabsTrigger>
          <TabsTrigger value="analytics">Token Usage &amp; Cost Analytics</TabsTrigger>
          <TabsTrigger value="records">LLM Call Records ({records.length})</TabsTrigger>
        </TabsList>

        <TabsContent value="providers" className="space-y-4">
          {/* Add / Edit Provider Form */}
          <form onSubmit={saveProvider} className={`card p-5 space-y-4 ${editingId ? "ring-2 ring-teal-500/50" : ""}`}>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h2 className="font-semibold text-sm flex items-center gap-1.5">
                {editingId ? (
                  <>
                    <Pencil className="w-4 h-4 text-teal-500" /> Edit AI Provider
                  </>
                ) : (
                  <>
                    <Plus className="w-4 h-4 text-teal-500" /> Add AI Provider
                  </>
                )}
              </h2>
              {editingId && (
                <button
                  type="button"
                  onClick={() => {
                    resetForm();
                    setMsg("");
                  }}
                  className="btn-secondary !px-2.5 !py-1 text-xs flex items-center gap-1"
                >
                  <X className="w-3.5 h-3.5" /> Cancel Edit
                </button>
              )}
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 text-xs">
              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Profile Name</label>
                <input
                  className="input-field"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g. LAN Ollama Qwen or Claude Primary"
                  required
                />
              </div>

              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Provider Type</label>
                <select
                  className="input-field"
                  value={ptype}
                  onChange={(e) => {
                    const v = e.target.value;
                    setPtype(v);
                    if (!editingId) {
                      if (v === "ollama") { setBaseURL("http://localhost:11434"); setDefaultModel("llama3.1:8b"); }
                      if (v === "anthropic") { setBaseURL("https://api.anthropic.com"); setDefaultModel("claude-sonnet-4-5"); }
                      if (v === "openai") { setBaseURL("https://api.openai.com/v1"); setDefaultModel("gpt-4.1-mini"); }
                      if (v === "deepseek") { setBaseURL("https://api.deepseek.com/v1"); setDefaultModel("deepseek-chat"); }
                      if (v === "gemini") { setBaseURL("https://generativelanguage.googleapis.com"); setDefaultModel("gemini-2.5-flash"); }
                    }
                  }}
                >
                  <option value="ollama">Ollama (Local / Self-Hosted)</option>
                  <option value="anthropic">Anthropic Claude API</option>
                  <option value="openai">OpenAI API</option>
                  <option value="deepseek">DeepSeek API</option>
                  <option value="gemini">Google Gemini API</option>
                  <option value="openai_compatible">Custom OpenAI-Compatible Endpoint</option>
                </select>
              </div>

              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Base URL</label>
                <input
                  className="input-field font-mono"
                  value={baseURL}
                  onChange={(e) => setBaseURL(e.target.value)}
                  placeholder="http://192.168.x.x:11434"
                />
                <p className="text-[11px] text-[var(--fg-muted)]">
                  Local or LAN Ollama IPs (e.g. 192.168.x.x:11434) are automatically allowed.
                </p>
              </div>

              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">API Key</label>
                <input
                  className="input-field font-mono"
                  type="password"
                  value={apiKey}
                  onChange={(e) => setApiKey(e.target.value)}
                  placeholder={editingId ? "Leave blank to keep existing key" : "Encrypted at rest; blank for Ollama"}
                />
              </div>

              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Default Model ID</label>
                <input
                  className="input-field font-mono"
                  value={defaultModel}
                  onChange={(e) => setDefaultModel(e.target.value)}
                  placeholder="e.g. qwen3.5:abliterated or llama3.1:8b"
                />
              </div>

              <div className="grid grid-cols-2 gap-2.5">
                <div className="space-y-1">
                  <label className="block font-medium text-[var(--fg-muted)]">Monthly Spend Cap (USD)</label>
                  <input
                    className="input-field"
                    type="number"
                    min={0}
                    step="1"
                    value={budget}
                    onChange={(e) => setBudget(Number(e.target.value))}
                    placeholder="50"
                  />
                  <p className="text-[10px] text-[var(--fg-muted)]">
                    Max USD/month before failover.
                  </p>
                </div>
                <div className="space-y-1">
                  <label className="block font-medium text-[var(--fg-muted)]">Private CV Policy</label>
                  <select className="input-field" value={policy} onChange={(e) => setPolicy(e.target.value)}>
                    <option value="explicit_consent">Consent Required</option>
                    <option value="allowed">Authorized</option>
                    <option value="local_only">Local Only</option>
                  </select>
                  <p className="text-[10px] text-[var(--fg-muted)]">
                    CV data-sharing rule.
                  </p>
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
              <label className="inline-flex items-center gap-2 text-xs text-[var(--fg-muted)] cursor-pointer">
                <input
                  type="checkbox"
                  checked={isEnabled}
                  onChange={(e) => setIsEnabled(e.target.checked)}
                  className="rounded border-[var(--border)] accent-teal-600"
                />
                <span>Provider Enabled (active for autonomous tasks &amp; chat)</span>
              </label>
              <div className="flex items-center gap-2">
                {editingId && (
                  <button
                    type="button"
                    onClick={() => {
                      resetForm();
                      setMsg("");
                    }}
                    className="btn-secondary text-xs"
                  >
                    Cancel
                  </button>
                )}
                <button type="submit" className="btn-primary text-xs">
                  {editingId ? "Save Changes" : "Save Provider"}
                </button>
              </div>
            </div>
          </form>

          {/* Provider Cards & Role Matrix */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="card p-4 space-y-3">
              <h2 className="font-semibold text-sm flex items-center gap-1.5"><Cpu className="w-4 h-4 text-teal-500" /> Configured Providers ({providers.length})</h2>
              <div className="space-y-2.5">
                {providers.map((p) => (
                  <div key={p.id} className="p-3 rounded-lg bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-2 text-xs">
                    <div>
                      <div className="font-semibold flex items-center gap-2">
                        {p.name}
                        <span className="badge bg-indigo-500/15 text-indigo-400">{p.provider_type}</span>
                        <span className={`badge ${statusColor(p.health_status)}`}>{p.health_status}</span>
                      </div>
                      <div className="text-[11px] text-[var(--fg-muted)] font-mono mt-0.5">
                        {p.default_model} · {p.base_url} · Key: {p.has_api_key ? "AES-256-GCM Sealed" : "None (Local)"}
                      </div>
                      {p.last_error && <div className="text-rose-400 mt-0.5">{p.last_error}</div>}
                    </div>
                    <div className="flex gap-1.5">
                      <button onClick={() => startEdit(p)} className="btn-secondary !px-2.5 !py-1 text-xs flex items-center gap-1" title="Edit provider">
                        <Pencil className="w-3 h-3" /> Edit
                      </button>
                      <button onClick={() => testProvider(p.id)} className="btn-secondary !px-2.5 !py-1 text-xs flex items-center gap-1">
                        <Zap className="w-3 h-3" /> Test
                      </button>
                      <button onClick={() => apiFetch(`/api/llm/providers/${p.id}`, { method: "DELETE" }).then(load)} className="btn-secondary !px-2 !py-1 text-rose-500" title="Delete provider">
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="card p-4 space-y-3">
              <h2 className="font-semibold text-sm flex items-center gap-1.5"><CheckCircle2 className="w-4 h-4 text-emerald-500" /> Agent Role-to-Provider Allocation</h2>
              <div className="space-y-2">
                {ROLES.map((r) => {
                  const cur = roles.find((x) => x.agent_role === r.id);
                  return (
                    <div key={r.id} className="flex items-center justify-between gap-3 p-2 rounded bg-[var(--surface-muted)] text-xs">
                      <span className="font-medium">{r.label}</span>
                      <select
                        className="input-field !w-52 !py-1 text-xs"
                        value={cur?.provider_id || ""}
                        onChange={(e) => assignRole(r.id, e.target.value)}
                      >
                        <option value="">Auto (Priority + Failover)</option>
                        {providers.map((p) => (
                          <option key={p.id} value={p.id}>{p.name} ({p.default_model})</option>
                        ))}
                      </select>
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="analytics">
          <TokenUsagePanel />
        </TabsContent>

        <TabsContent value="records" className="space-y-3">
          <div className="card p-4 space-y-3">
            <h2 className="font-semibold text-sm flex items-center gap-1.5">
              <FileCode2 className="w-4 h-4 text-teal-500" /> Wire-Level LLM Request & Response Audit Trail
            </h2>
            {records.length === 0 ? (
              <div className="text-xs text-[var(--fg-muted)] py-6 text-center">
                No LLM completions recorded yet. Configure Ollama or an API key and run a task or `/btw` side question to inspect prompt/response telemetry.
              </div>
            ) : (
              <div className="space-y-2.5 max-h-[560px] overflow-y-auto text-xs">
                {records.map((rec) => (
                  <div key={rec.id} className="p-3 rounded-lg bg-[var(--surface-muted)] space-y-1.5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex items-center gap-2 font-semibold">
                        <span>{rec.provider_name}</span>
                        <Badge variant="secondary" className="font-mono text-[10px]">{rec.model_id}</Badge>
                        {rec.agent_role && <span className="badge bg-teal-500/15 text-teal-400">{rec.agent_role}</span>}
                        <span className={`badge ${statusColor(rec.success ? "completed" : "error")}`}>
                          {rec.success ? "ok" : "error"}
                        </span>
                      </div>
                      <div className="text-[11px] font-mono text-[var(--fg-muted)]">
                        {rec.tokens_in} in / {rec.tokens_out} out · {rec.latency_ms}ms · ${Number(rec.cost_usd || 0).toFixed(5)} · {formatDateTime(rec.created_at)}
                      </div>
                    </div>
                    {rec.user_prompt && (
                      <div className="font-mono text-[11px] text-[var(--fg-muted)] line-clamp-2">
                        Prompt: {rec.user_prompt}
                      </div>
                    )}
                    {rec.response_text && (
                      <div className="font-mono text-[11px] line-clamp-3 bg-[var(--surface)] p-2 rounded border border-[var(--border)]">
                        {rec.response_text}
                      </div>
                    )}
                    {rec.error_message && <div className="text-rose-400 font-mono text-[11px]">{rec.error_message}</div>}
                  </div>
                ))}
              </div>
            )}
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}
