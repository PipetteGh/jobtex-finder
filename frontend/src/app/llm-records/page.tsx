"use client";

import React, { useEffect, useState } from "react";
import { Radio, RefreshCw, Search } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { TokenUsagePanel } from "@/components/TokenUsagePanel";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function LLMRecordsPage() {
  const [records, setRecords] = useState<any[]>([]);
  const [usage, setUsage] = useState<any>(null);
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<any>(null);

  const load = async () => {
    const [r, u] = await Promise.all([
      apiFetch<{ records: any[] }>("/api/llm/records").catch(() => ({ records: [] })),
      apiFetch<{ usage: any }>("/api/llm/usage").catch(() => ({ usage: null })),
    ]);
    setRecords(r.records || []);
    setUsage(u.usage);
  };

  useEffect(() => {
    load();
  }, []);

  const filtered = records.filter((rec) => {
    if (!search.trim()) return true;
    const q = search.toLowerCase();
    return (
      String(rec.provider_name || "").toLowerCase().includes(q) ||
      String(rec.model_id || "").toLowerCase().includes(q) ||
      String(rec.agent_role || "").toLowerCase().includes(q) ||
      String(rec.user_prompt || "").toLowerCase().includes(q)
    );
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Radio className="w-5 h-5" /> LLM Recording &amp; Wire Telemetry
          </h1>
          <p className="text-sm text-muted-foreground">
            Inspect every prompt, response, latency, token count, and estimated USD cost persisted across providers.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      {usage && (
        <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
          <div className="card p-3.5"><div className="text-xs text-muted-foreground">Total Calls</div><div className="text-xl font-semibold">{usage.total_requests}</div></div>
          <div className="card p-3.5"><div className="text-xs text-muted-foreground">Input Tokens</div><div className="text-xl font-semibold">{Number(usage.total_tokens_in || 0).toLocaleString()}</div></div>
          <div className="card p-3.5"><div className="text-xs text-muted-foreground">Cache Hits</div><div className="text-xl font-semibold text-emerald-600 dark:text-emerald-400">{Number(usage.total_cache_read || 0).toLocaleString()}</div></div>
          <div className="card p-3.5"><div className="text-xs text-muted-foreground">Output Tokens</div><div className="text-xl font-semibold">{Number(usage.total_tokens_out || 0).toLocaleString()}</div></div>
          <div className="card p-3.5"><div className="text-xs text-muted-foreground">Total Spend (USD)</div><div className="text-xl font-semibold">${Number(usage.total_cost_usd || 0).toFixed(4)}</div></div>
        </div>
      )}

      <TokenUsagePanel />

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div className="lg:col-span-2 card p-4 space-y-3">
          <div className="relative">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-muted-foreground" />
            <Input className="pl-9 h-9 text-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search provider, model, agent role, or prompt…" />
          </div>

          <div className="space-y-2 max-h-[540px] overflow-y-auto">
            {filtered.length === 0 ? (
              <div className="text-xs text-muted-foreground text-center py-8">No LLM call recordings captured yet.</div>
            ) : (
              filtered.map((rec) => (
                <div
                  key={rec.id}
                  onClick={() => setSelected(rec)}
                  className={`p-3 rounded-lg border cursor-pointer transition text-xs space-y-1 ${
                    selected?.id === rec.id ? "border-foreground/40 bg-muted" : "border-border hover:bg-muted/50"
                  }`}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-1.5 font-medium">
                      <span>{rec.provider_name}</span>
                      <Badge variant="secondary" className="font-mono text-[10px]">{rec.model_id}</Badge>
                      {rec.agent_role && <Badge variant="outline" className="text-[10px]">{rec.agent_role}</Badge>}
                    </div>
                    <span className={`badge ${statusColor(rec.success ? "completed" : "error")}`}>
                      {rec.success ? "ok" : "error"}
                    </span>
                  </div>
                  <div className="text-[11px] font-mono text-muted-foreground">
                    {rec.tokens_in} in / {rec.tokens_out} out · {rec.latency_ms}ms · ${Number(rec.cost_usd || 0).toFixed(5)} · {formatDateTime(rec.created_at)}
                  </div>
                  {rec.error_message && <div className="text-rose-600 dark:text-rose-400 font-mono text-[11px] truncate">{rec.error_message}</div>}
                </div>
              ))
            )}
          </div>
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Call Payload Inspector</h2>
          {!selected ? (
            <div className="text-xs text-muted-foreground">Select a call record to view system prompt, user prompt, and model response.</div>
          ) : (
            <div className="space-y-3 text-xs">
              <div>
                <div className="text-[10px] uppercase font-semibold text-muted-foreground mb-1">System Prompt</div>
                <pre className="p-2.5 rounded bg-muted text-[11px] whitespace-pre-wrap max-h-36 overflow-auto">{selected.system_prompt || "(none)"}</pre>
              </div>
              <div>
                <div className="text-[10px] uppercase font-semibold text-muted-foreground mb-1">User Prompt</div>
                <pre className="p-2.5 rounded bg-muted text-[11px] whitespace-pre-wrap max-h-44 overflow-auto">{selected.user_prompt || "(none)"}</pre>
              </div>
              <div>
                <div className="text-[10px] uppercase font-semibold text-muted-foreground mb-1">Response / Error</div>
                <pre className="p-2.5 rounded bg-muted text-[11px] whitespace-pre-wrap max-h-44 overflow-auto">
                  {selected.response_text || selected.error_message || "(empty)"}
                </pre>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
