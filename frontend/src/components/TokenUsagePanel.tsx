"use client";

import Link from "next/link";
import React, { useCallback, useEffect, useMemo, useState } from "react";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Activity, Cpu, Database, DollarSign, Layers, RefreshCw, Sparkles } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { apiFetch } from "@/lib/api";

type RangeKey = "7d" | "30d" | "3mo" | "6mo" | "1y";

const RANGES: { key: RangeKey; label: string; days: number }[] = [
  { key: "7d", label: "7d", days: 7 },
  { key: "30d", label: "30d", days: 30 },
  { key: "3mo", label: "3mo", days: 90 },
  { key: "6mo", label: "6mo", days: 180 },
  { key: "1y", label: "1y", days: 365 },
];

interface DailyBucket {
  date: string;
  provider_name: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  cost_usd: number;
}

interface ProviderUsage {
  provider_name: string;
  calls: number;
  tasks: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  cost_usd: number;
}

interface ModelUsage {
  provider_name: string;
  model_id: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  cost_usd: number;
}

interface RoleUsage {
  agent_role: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cost_usd: number;
}

interface TaskUsage {
  task_id: string;
  task_name: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cost_usd: number;
}

interface TokenUsageAnalytics {
  days: number;
  totals: {
    calls: number;
    tasks: number;
    input_tokens: number;
    output_tokens: number;
    cache_read_tokens: number;
    cache_write_tokens: number;
    cost_usd: number;
  };
  by_provider: ProviderUsage[];
  by_model: ModelUsage[];
  by_role: RoleUsage[];
  by_task: TaskUsage[];
  daily: DailyBucket[];
}

export function formatTokenCount(n: number): string {
  const v = Number(n || 0);
  if (v >= 1_000_000_000) return `${(v / 1_000_000_000).toFixed(2)}B`;
  if (v >= 1_000_000) return `${(v / 1_000_000).toFixed(2)}M`;
  if (v >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Math.round(v).toLocaleString();
}

function buildDateWindow(days: number): string[] {
  const out: string[] = [];
  const now = new Date();
  const todayUTC = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()));
  for (let i = days - 1; i >= 0; i--) {
    const d = new Date(todayUTC);
    d.setUTCDate(todayUTC.getUTCDate() - i);
    out.push(d.toISOString().slice(0, 10));
  }
  return out;
}

function shortDateLabel(isoDate: string, days: number): string {
  const parts = isoDate.split("-");
  if (parts.length !== 3) return isoDate;
  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const m = months[Number(parts[1]) - 1] || parts[1];
  const day = Number(parts[2]);
  if (days <= 30) return `${m} ${day}`;
  return `${m} ${day}`;
}

export function TokenUsagePanel({ compact = false }: { compact?: boolean }) {
  const [analytics, setAnalytics] = useState<TokenUsageAnalytics | null>(null);
  const [providers, setProviders] = useState<any[]>([]);
  const [selectedProvider, setSelectedProvider] = useState<string>("all");
  const [range, setRange] = useState<RangeKey>("30d");
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  const load = useCallback(async (isManual = false) => {
    if (isManual) setRefreshing(true);
    try {
      const [a, p] = await Promise.all([
        apiFetch<TokenUsageAnalytics>("/api/llm/usage/analytics?days=365").catch(() => null),
        apiFetch<{ providers: any[] }>("/api/llm/providers").catch(() => ({ providers: [] })),
      ]);
      setAnalytics(a);
      setProviders(p.providers || []);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    load();
    const timer = setInterval(() => load(), 15000);
    return () => clearInterval(timer);
  }, [load]);

  const providerTabs = useMemo(() => {
    const activeNames = new Set<string>();
    for (const p of providers) {
      if (p?.name && p?.is_enabled !== false) activeNames.add(String(p.name));
    }
    if (activeNames.size > 0) {
      return Array.from(activeNames);
    }
    const fallback = new Set<string>();
    for (const bp of analytics?.by_provider || []) {
      if (bp?.provider_name) fallback.add(bp.provider_name);
    }
    return Array.from(fallback);
  }, [providers, analytics]);

  const primaryProviderName = useMemo(() => {
    const enabled = providers.filter((p) => p?.is_enabled);
    return enabled.length > 0 ? String(enabled[0].name) : "";
  }, [providers]);

  const rangeDays = RANGES.find((r) => r.key === range)?.days ?? 30;

  const { chartData, summary } = useMemo(() => {
    const dates = buildDateWindow(rangeDays);
    const dateSet = new Set(dates);
    const byDate = new Map<
      string,
      { uncachedInput: number; cacheRead: number; output: number; calls: number; cost: number; totalInput: number; cacheWrite: number }
    >();
    for (const d of dates) {
      byDate.set(d, { uncachedInput: 0, cacheRead: 0, output: 0, calls: 0, cost: 0, totalInput: 0, cacheWrite: 0 });
    }

    let calls = 0;
    let totalInput = 0;
    let totalOutput = 0;
    let totalCacheRead = 0;
    let totalCacheWrite = 0;
    let totalCost = 0;

    for (const bucket of analytics?.daily || []) {
      if (!dateSet.has(bucket.date)) continue;
      if (selectedProvider !== "all" && bucket.provider_name !== selectedProvider) continue;
      const entry = byDate.get(bucket.date)!;
      const uncached = Math.max(0, Number(bucket.input_tokens || 0) - Number(bucket.cache_read_tokens || 0));
      entry.uncachedInput += uncached;
      entry.cacheRead += Number(bucket.cache_read_tokens || 0);
      entry.output += Number(bucket.output_tokens || 0);
      entry.calls += Number(bucket.calls || 0);
      entry.cost += Number(bucket.cost_usd || 0);
      entry.totalInput += Number(bucket.input_tokens || 0);
      entry.cacheWrite += Number(bucket.cache_write_tokens || 0);

      calls += Number(bucket.calls || 0);
      totalInput += Number(bucket.input_tokens || 0);
      totalOutput += Number(bucket.output_tokens || 0);
      totalCacheRead += Number(bucket.cache_read_tokens || 0);
      totalCacheWrite += Number(bucket.cache_write_tokens || 0);
      totalCost += Number(bucket.cost_usd || 0);
    }

    // Aggregate weekly when range > 90d so bars stay crisp and readable
    let chartPoints: {
      date: string;
      label: string;
      uncachedInput: number;
      cacheRead: number;
      output: number;
      calls: number;
      cost: number;
    }[] = [];

    if (rangeDays > 90) {
      for (let i = 0; i < dates.length; i += 7) {
        const slice = dates.slice(i, i + 7);
        const agg = { uncachedInput: 0, cacheRead: 0, output: 0, calls: 0, cost: 0 };
        for (const d of slice) {
          const e = byDate.get(d)!;
          agg.uncachedInput += e.uncachedInput;
          agg.cacheRead += e.cacheRead;
          agg.output += e.output;
          agg.calls += e.calls;
          agg.cost += e.cost;
        }
        chartPoints.push({
          date: slice[0],
          label: shortDateLabel(slice[0], rangeDays),
          ...agg,
        });
      }
    } else {
      chartPoints = dates.map((d) => {
        const e = byDate.get(d)!;
        return {
          date: d,
          label: shortDateLabel(d, rangeDays),
          uncachedInput: e.uncachedInput,
          cacheRead: e.cacheRead,
          output: e.output,
          calls: e.calls,
          cost: e.cost,
        };
      });
    }

    const providerMeta =
      selectedProvider === "all"
        ? analytics?.totals
        : analytics?.by_provider?.find((p) => p.provider_name === selectedProvider);

    const uncachedInput = Math.max(0, totalInput - totalCacheRead);
    const totalTokens = totalInput + totalOutput;
    const cacheHitPct = totalInput > 0 ? (totalCacheRead / totalInput) * 100 : 0;

    return {
      chartData: chartPoints,
      summary: {
        calls,
        tasks: providerMeta?.tasks ?? 0,
        totalTokens,
        totalInput,
        uncachedInput,
        totalCacheRead,
        totalCacheWrite,
        totalOutput,
        totalCost,
        cacheHitPct,
      },
    };
  }, [analytics, selectedProvider, rangeDays]);

  const filteredModels = useMemo(() => {
    const list = analytics?.by_model || [];
    if (selectedProvider === "all") return list;
    return list.filter((m) => m.provider_name === selectedProvider);
  }, [analytics, selectedProvider]);

  const totalBarDenom = Math.max(summary.uncachedInput + summary.totalCacheRead + summary.totalOutput, 1);
  const pctUncached = (summary.uncachedInput / totalBarDenom) * 100;
  const pctCache = (summary.totalCacheRead / totalBarDenom) * 100;
  const pctOutput = (summary.totalOutput / totalBarDenom) * 100;

  return (
    <Card className="overflow-hidden">
      <CardHeader className="pb-3 border-b border-border/70">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <CardTitle className="text-base flex items-center gap-2">
              <Sparkles className="w-4 h-4 text-teal-600 dark:text-teal-400" />
              Token Usage &amp; Cost Telemetry
            </CardTitle>
            <CardDescription className="text-xs mt-0.5">
              Live prompt, cache-hit, completion token volume, and estimated USD spend across providers, models, agents, and autonomous tasks.
            </CardDescription>
          </div>
          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-lg border border-border bg-muted/50 p-0.5">
              {RANGES.map((r) => (
                <button
                  key={r.key}
                  type="button"
                  onClick={() => setRange(r.key)}
                  className={`px-2.5 py-1 text-[11px] font-medium rounded-md transition ${
                    range === r.key
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {r.label}
                </button>
              ))}
            </div>
            <Button variant="outline" size="sm" onClick={() => load(true)} disabled={refreshing} className="h-7 px-2 text-xs">
              <RefreshCw className={`w-3.5 h-3.5 ${refreshing ? "animate-spin" : ""}`} />
            </Button>
          </div>
        </div>

        {/* Provider / Profile Filter Tabs */}
        <div className="flex flex-wrap items-center gap-1.5 pt-2.5">
          <button
            type="button"
            onClick={() => setSelectedProvider("all")}
            className={`px-2.5 py-1 rounded-md text-xs font-medium border transition ${
              selectedProvider === "all"
                ? "bg-foreground text-background border-foreground"
                : "bg-background text-muted-foreground border-border hover:text-foreground"
            }`}
          >
            All Providers
          </button>
          {providerTabs.map((name) => (
            <button
              key={name}
              type="button"
              onClick={() => setSelectedProvider(name)}
              className={`px-2.5 py-1 rounded-md text-xs font-medium border transition inline-flex items-center gap-1.5 ${
                selectedProvider === name
                  ? "bg-foreground text-background border-foreground"
                  : "bg-background text-muted-foreground border-border hover:text-foreground"
              }`}
            >
              <span>{name}</span>
              {name === primaryProviderName && (
                <span
                  className={`text-[10px] px-1 rounded ${
                    selectedProvider === name ? "bg-background/20 text-background" : "bg-muted text-muted-foreground"
                  }`}
                >
                  primary
                </span>
              )}
            </button>
          ))}
        </div>
      </CardHeader>

      <CardContent className="pt-4 space-y-5">
        {loading ? (
          <div className="py-10 text-center text-xs text-muted-foreground">Loading live token telemetry…</div>
        ) : (
          <>
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
              {/* Left Summary & Proportional Token Bars (ARTEX style) */}
              <div className="lg:col-span-4 flex flex-col justify-between rounded-xl border border-border bg-muted/25 p-4 space-y-4">
                <div>
                  <div className="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                    Total Tokens ({range})
                  </div>
                  <div className="text-3xl font-bold tracking-tight mt-0.5">{formatTokenCount(summary.totalTokens)}</div>
                  <div className="text-xs text-muted-foreground mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5">
                    <span>{summary.calls.toLocaleString()} calls</span>
                    <span>·</span>
                    <span>{summary.tasks.toLocaleString()} tasks</span>
                    <span>·</span>
                    <span className="font-mono font-medium text-foreground">${summary.totalCost.toFixed(4)}</span>
                  </div>
                </div>

                <div className="space-y-3">
                  {/* Input (uncached) */}
                  <div className="space-y-1">
                    <div className="flex items-center justify-between text-xs">
                      <span className="flex items-center gap-1.5 text-muted-foreground">
                        <span className="w-2 h-2 rounded-full bg-blue-500" />
                        Input (uncached)
                      </span>
                      <span className="font-mono font-medium">{formatTokenCount(summary.uncachedInput)}</span>
                    </div>
                    <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                      <div className="h-full rounded-full bg-blue-500 transition-all" style={{ width: `${Math.min(pctUncached, 100)}%` }} />
                    </div>
                  </div>

                  {/* Cache hits */}
                  <div className="space-y-1">
                    <div className="flex items-center justify-between text-xs">
                      <span className="flex items-center gap-1.5 text-muted-foreground">
                        <span className="w-2 h-2 rounded-full bg-emerald-500" />
                        Cache hits
                      </span>
                      <span className="font-mono font-medium">{formatTokenCount(summary.totalCacheRead)}</span>
                    </div>
                    <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                      <div className="h-full rounded-full bg-emerald-500 transition-all" style={{ width: `${Math.min(pctCache, 100)}%` }} />
                    </div>
                  </div>

                  {/* Output */}
                  <div className="space-y-1">
                    <div className="flex items-center justify-between text-xs">
                      <span className="flex items-center gap-1.5 text-muted-foreground">
                        <span className="w-2 h-2 rounded-full bg-violet-500" />
                        Output
                      </span>
                      <span className="font-mono font-medium">{formatTokenCount(summary.totalOutput)}</span>
                    </div>
                    <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                      <div className="h-full rounded-full bg-violet-500 transition-all" style={{ width: `${Math.min(pctOutput, 100)}%` }} />
                    </div>
                  </div>
                </div>

                <div className="pt-2 border-t border-border/70 flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex items-center gap-1.5">
                    <span className="text-muted-foreground">Cache hit rate</span>
                    <Badge variant="secondary" className="font-mono text-[11px]">
                      {summary.cacheHitPct.toFixed(1)}%
                    </Badge>
                  </div>
                  {summary.totalCacheWrite > 0 && (
                    <span className="text-[11px] font-mono text-muted-foreground">
                      Write: {formatTokenCount(summary.totalCacheWrite)}
                    </span>
                  )}
                  <Link href="/llm-records" className="text-[11px] text-teal-600 dark:text-teal-400 hover:underline">
                    Wire Records →
                  </Link>
                </div>
              </div>

              {/* Right Stacked Daily Bar Chart */}
              <div className="lg:col-span-8 flex flex-col rounded-xl border border-border bg-background p-4">
                <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
                  <div className="text-xs font-medium text-foreground">
                    Daily Token Consumption ({rangeDays > 90 ? "Weekly Buckets" : "Daily Buckets"})
                  </div>
                  <div className="flex items-center gap-3 text-[11px] text-muted-foreground">
                    <span className="inline-flex items-center gap-1">
                      <span className="w-2 h-2 rounded-xs bg-blue-500" /> Input
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <span className="w-2 h-2 rounded-xs bg-emerald-500" /> Cache Hits
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <span className="w-2 h-2 rounded-xs bg-violet-500" /> Output
                    </span>
                  </div>
                </div>

                {summary.totalTokens === 0 ? (
                  <div className="flex-1 min-h-[210px] flex flex-col items-center justify-center text-center px-4 gap-2">
                    <Activity className="w-6 h-6 text-muted-foreground/60" />
                    <div className="text-sm font-medium">
                      {summary.calls > 0
                        ? `0 tokens metered across ${summary.calls} call attempt(s)`
                        : "No LLM token activity recorded in this window"}
                    </div>
                    <p className="text-xs text-muted-foreground max-w-md">
                      {summary.calls > 0
                        ? "Calls were attempted against an unreachable provider (e.g. Ollama offline). Start Ollama or add a cloud API key to populate live stacked daily token bars and cache-hit rates."
                        : "Every LLM completion across Ollama, Anthropic, OpenAI, DeepSeek, and Gemini is automatically metered here. Connect a provider and run an autonomous task or chat message to populate live charts."}
                    </p>
                    <div className="flex items-center gap-2 pt-1">
                      <Link href="/providers">
                        <Button variant="outline" size="sm" className="h-7 text-xs">
                          <Cpu className="w-3.5 h-3.5 mr-1" /> Configure Providers
                        </Button>
                      </Link>
                      <Link href="/chat">
                        <Button size="sm" className="h-7 text-xs">
                          Start Agent Chat
                        </Button>
                      </Link>
                    </div>
                  </div>
                ) : (
                  <div className="h-[220px] w-full">
                    <ResponsiveContainer width="100%" height="100%">
                      <BarChart data={chartData} margin={{ top: 4, right: 6, left: -12, bottom: 0 }}>
                        <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" vertical={false} />
                        <XAxis
                          dataKey="label"
                          tick={{ fontSize: 11, fill: "var(--muted-foreground)" }}
                          tickLine={false}
                          axisLine={false}
                          minTickGap={22}
                        />
                        <YAxis
                          tickFormatter={(v) => formatTokenCount(Number(v))}
                          tick={{ fontSize: 11, fill: "var(--muted-foreground)" }}
                          tickLine={false}
                          axisLine={false}
                        />
                        <Tooltip
                          cursor={{ fill: "var(--muted)", opacity: 0.4 }}
                          contentStyle={{
                            background: "var(--card)",
                            border: "1px solid var(--border)",
                            borderRadius: 8,
                            fontSize: 12,
                          }}
                          formatter={(value: any, name: any) => [
                            `${Number(value || 0).toLocaleString()} tokens`,
                            name === "uncachedInput"
                              ? "Input (uncached)"
                              : name === "cacheRead"
                                ? "Cache hits"
                                : "Output",
                          ]}
                        />
                        <Bar dataKey="uncachedInput" stackId="tokens" fill="#3b82f6" radius={[0, 0, 0, 0]} />
                        <Bar dataKey="cacheRead" stackId="tokens" fill="#10b981" radius={[0, 0, 0, 0]} />
                        <Bar dataKey="output" stackId="tokens" fill="#8b5cf6" radius={[3, 3, 0, 0]} />
                      </BarChart>
                    </ResponsiveContainer>
                  </div>
                )}
              </div>
            </div>

            {/* Detailed Breakdown Tables */}
            {!compact && (
              <Tabs defaultValue="models" className="space-y-3">
                <TabsList className="h-8">
                  <TabsTrigger value="models" className="text-xs">
                    <Layers className="w-3.5 h-3.5 mr-1.5" /> By Model ({filteredModels.length})
                  </TabsTrigger>
                  <TabsTrigger value="roles" className="text-xs">
                    <Cpu className="w-3.5 h-3.5 mr-1.5" /> By Agent Role ({analytics?.by_role?.length ?? 0})
                  </TabsTrigger>
                  <TabsTrigger value="tasks" className="text-xs">
                    <Database className="w-3.5 h-3.5 mr-1.5" /> By Task ({analytics?.by_task?.length ?? 0})
                  </TabsTrigger>
                  <TabsTrigger value="providers" className="text-xs">
                    <DollarSign className="w-3.5 h-3.5 mr-1.5" /> By Provider ({analytics?.by_provider?.length ?? 0})
                  </TabsTrigger>
                </TabsList>

                <TabsContent value="models">
                  <div className="rounded-lg border border-border overflow-x-auto">
                    <table className="w-full text-xs">
                      <thead className="bg-muted/50 text-muted-foreground border-b border-border">
                        <tr>
                          <th className="text-left font-medium px-3 py-2">Model</th>
                          <th className="text-left font-medium px-3 py-2">Provider</th>
                          <th className="text-right font-medium px-3 py-2">Calls</th>
                          <th className="text-right font-medium px-3 py-2">Input</th>
                          <th className="text-right font-medium px-3 py-2">Cache Hits</th>
                          <th className="text-right font-medium px-3 py-2">Output</th>
                          <th className="text-right font-medium px-3 py-2">Est. Cost</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border">
                        {filteredModels.length === 0 ? (
                          <tr>
                            <td colSpan={7} className="px-3 py-5 text-center text-muted-foreground">
                              No model usage logged yet.
                            </td>
                          </tr>
                        ) : (
                          filteredModels.map((m) => (
                            <tr key={`${m.provider_name}:${m.model_id}`} className="hover:bg-muted/30">
                              <td className="px-3 py-2 font-mono font-medium">{m.model_id}</td>
                              <td className="px-3 py-2 text-muted-foreground">{m.provider_name}</td>
                              <td className="px-3 py-2 text-right font-mono">{m.calls.toLocaleString()}</td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(m.input_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono text-emerald-600 dark:text-emerald-400">
                                {formatTokenCount(m.cache_read_tokens)}
                              </td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(m.output_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono font-medium">${Number(m.cost_usd || 0).toFixed(4)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </TabsContent>

                <TabsContent value="roles">
                  <div className="rounded-lg border border-border overflow-x-auto">
                    <table className="w-full text-xs">
                      <thead className="bg-muted/50 text-muted-foreground border-b border-border">
                        <tr>
                          <th className="text-left font-medium px-3 py-2">Agent Role</th>
                          <th className="text-right font-medium px-3 py-2">Calls</th>
                          <th className="text-right font-medium px-3 py-2">Input</th>
                          <th className="text-right font-medium px-3 py-2">Cache Hits</th>
                          <th className="text-right font-medium px-3 py-2">Output</th>
                          <th className="text-right font-medium px-3 py-2">Est. Cost</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border">
                        {(analytics?.by_role || []).length === 0 ? (
                          <tr>
                            <td colSpan={6} className="px-3 py-5 text-center text-muted-foreground">
                              No agent role calls recorded yet.
                            </td>
                          </tr>
                        ) : (
                          (analytics?.by_role || []).map((r) => (
                            <tr key={r.agent_role} className="hover:bg-muted/30">
                              <td className="px-3 py-2 font-medium">{r.agent_role}</td>
                              <td className="px-3 py-2 text-right font-mono">{r.calls.toLocaleString()}</td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(r.input_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono text-emerald-600 dark:text-emerald-400">
                                {formatTokenCount(r.cache_read_tokens)}
                              </td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(r.output_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono font-medium">${Number(r.cost_usd || 0).toFixed(4)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </TabsContent>

                <TabsContent value="tasks">
                  <div className="rounded-lg border border-border overflow-x-auto">
                    <table className="w-full text-xs">
                      <thead className="bg-muted/50 text-muted-foreground border-b border-border">
                        <tr>
                          <th className="text-left font-medium px-3 py-2">Autonomous Task</th>
                          <th className="text-right font-medium px-3 py-2">Calls</th>
                          <th className="text-right font-medium px-3 py-2">Input</th>
                          <th className="text-right font-medium px-3 py-2">Output</th>
                          <th className="text-right font-medium px-3 py-2">Total Tokens</th>
                          <th className="text-right font-medium px-3 py-2">Est. Cost</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border">
                        {(analytics?.by_task || []).length === 0 ? (
                          <tr>
                            <td colSpan={6} className="px-3 py-5 text-center text-muted-foreground">
                              No task-scoped LLM usage recorded yet.
                            </td>
                          </tr>
                        ) : (
                          (analytics?.by_task || []).map((t) => (
                            <tr key={t.task_id} className="hover:bg-muted/30">
                              <td className="px-3 py-2 font-medium">{t.task_name}</td>
                              <td className="px-3 py-2 text-right font-mono">{t.calls.toLocaleString()}</td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(t.input_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(t.output_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono font-medium">
                                {formatTokenCount(t.input_tokens + t.output_tokens)}
                              </td>
                              <td className="px-3 py-2 text-right font-mono font-medium">${Number(t.cost_usd || 0).toFixed(4)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </TabsContent>

                <TabsContent value="providers">
                  <div className="rounded-lg border border-border overflow-x-auto">
                    <table className="w-full text-xs">
                      <thead className="bg-muted/50 text-muted-foreground border-b border-border">
                        <tr>
                          <th className="text-left font-medium px-3 py-2">Provider</th>
                          <th className="text-right font-medium px-3 py-2">Calls</th>
                          <th className="text-right font-medium px-3 py-2">Tasks</th>
                          <th className="text-right font-medium px-3 py-2">Input</th>
                          <th className="text-right font-medium px-3 py-2">Cache Hits</th>
                          <th className="text-right font-medium px-3 py-2">Output</th>
                          <th className="text-right font-medium px-3 py-2">Est. Cost</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border">
                        {(analytics?.by_provider || []).length === 0 ? (
                          <tr>
                            <td colSpan={7} className="px-3 py-5 text-center text-muted-foreground">
                              No provider calls recorded yet.
                            </td>
                          </tr>
                        ) : (
                          (analytics?.by_provider || []).map((p) => (
                            <tr key={p.provider_name} className="hover:bg-muted/30">
                              <td className="px-3 py-2 font-medium">{p.provider_name}</td>
                              <td className="px-3 py-2 text-right font-mono">{p.calls.toLocaleString()}</td>
                              <td className="px-3 py-2 text-right font-mono">{p.tasks.toLocaleString()}</td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(p.input_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono text-emerald-600 dark:text-emerald-400">
                                {formatTokenCount(p.cache_read_tokens)}
                              </td>
                              <td className="px-3 py-2 text-right font-mono">{formatTokenCount(p.output_tokens)}</td>
                              <td className="px-3 py-2 text-right font-mono font-medium">${Number(p.cost_usd || 0).toFixed(4)}</td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </TabsContent>
              </Tabs>
            )}
          </>
        )}
      </CardContent>
    </Card>
  );
}
