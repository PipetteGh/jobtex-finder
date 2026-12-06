"use client";

import Link from "next/link";
import React, { useEffect, useState } from "react";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ArrowRight, Bot, CheckCircle2, Clock, Cpu, Download, ShieldAlert, Sparkles, TrendingUp } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Trace, TraceDescription, TraceIcon, TraceLine, TraceTitle } from "@/components/ui/trace";
import { TokenUsagePanel } from "@/components/TokenUsagePanel";
import { Skeleton } from "@/components/Skeletons";
import { apiFetch, exportReportURL, formatTime, statusColor } from "@/lib/api";

export default function OverviewPage() {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const load = () => {
    apiFetch("/api/overview")
      .then((res) => setData(res))
      .catch(() => {})
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 6000);
    return () => clearInterval(t);
  }, []);

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div className="space-y-2">
            <Skeleton className="h-7 w-56" />
            <Skeleton className="h-4 w-96" />
          </div>
          <div className="flex gap-2">
            <Skeleton className="h-8 w-32" />
            <Skeleton className="h-8 w-36" />
          </div>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5">
          {Array.from({ length: 12 }).map((_, i) => (
            <div key={i} className="card p-4 space-y-2">
              <Skeleton className="h-3 w-28" />
              <Skeleton className="h-7 w-16" />
            </div>
          ))}
        </div>
      </div>
    );
  }
  const k = data?.kpis || {};
  const submittedCount = Number(k.applications_submitted ?? 0);
  const unsubmittedCount = Number(
    k.unsubmitted_applications ??
      Math.max(0, Number(k.failed_applications ?? 0) + Math.max(0, Number(k.applications_prepared ?? 0) - submittedCount))
  );
  const totalAppsCount = Number(k.total_applications ?? submittedCount + unsubmittedCount);
  const successRatePct =
    typeof k.submission_success_rate === "number"
      ? k.submission_success_rate
      : totalAppsCount > 0
      ? Math.round((submittedCount / totalAppsCount) * 1000) / 10
      : 0;
  const unsubmittedPct = totalAppsCount > 0 ? Math.round((100 - successRatePct) * 10) / 10 : 0;

  const kpiCards = [
    { label: "Jobs Discovered", value: k.total_jobs_discovered ?? 0, href: "/jobs" },
    { label: "Jobs Analysed", value: k.total_jobs_analyzed ?? 0, href: "/jobs" },
    { label: "Suitable Jobs (≥65%)", value: k.suitable_jobs ?? 0, accent: "text-teal-500", href: "/jobs" },
    { label: "Apps Prepared", value: k.applications_prepared ?? 0, href: "/applications" },
    {
      label: "Apps Submitted",
      value: submittedCount,
      accent: "text-emerald-500",
      href: "/applications",
      hint: totalAppsCount > 0 ? `${successRatePct.toFixed(1)}% success` : undefined,
      hintClass: "text-emerald-600 dark:text-emerald-400",
    },
    {
      label: "Pending Approvals",
      value: k.pending_approvals ?? 0,
      accent: k.pending_approvals > 0 ? "text-amber-500" : "",
      href: "/approvals",
      highlight: k.pending_approvals > 0,
      hint: k.pending_approvals > 0 ? "Review & Apply →" : undefined,
    },
    { label: "Failed / Uncertain", value: k.failed_applications ?? 0, accent: k.failed_applications > 0 ? "text-rose-500" : "", href: "/applications" },
    { label: "Avg Match Score", value: `${k.average_match_score ?? 0}%`, href: "/jobs" },
    { label: "Running Tasks", value: k.running_tasks ?? 0, accent: "text-teal-500", href: "/tasks" },
    {
      label: "Active Workers",
      value: k.active_workers ?? 0,
      accent: k.active_workers > 0 ? "text-emerald-500" : "",
      href: "/agents?tab=workers&filter=active",
      hint: k.active_workers > 0 ? "View Live →" : undefined,
    },
    { label: "AI Tokens Used", value: (k.ai_tokens_used ?? 0).toLocaleString(), href: "/llm-records" },
    { label: "Est. AI Cost", value: `$${Number(k.estimated_ai_cost_usd ?? 0).toFixed(4)}`, href: "/llm-records" },
  ];

  const scoreChart = data?.score_chart?.length ? data.score_chart : [{ bucket: "No matches yet", count: 0 }];
  const countryChart = data?.performance?.by_country || [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Overview Dashboard</h1>
          <p className="text-sm text-muted-foreground">
            Autonomous multi-agent job discovery, candidate intelligence, and verified application telemetry.
          </p>
        </div>
        <div className="flex gap-2">
          <Link href="/agents">
            <Button variant="outline" size="sm">
              <Bot className="w-4 h-4 mr-1.5 text-teal-500" /> AI Agents Studio
            </Button>
          </Link>
          <Link href="/candidate">
            <Button variant="outline" size="sm">Upload CV / LinkedIn</Button>
          </Link>
          <Link href="/tasks">
            <Button size="sm">
              <Sparkles className="w-4 h-4 mr-1.5" /> New Autonomous Task
            </Button>
          </Link>
        </div>
      </div>

      {/* Platform Default LLM Reminder / Starter Token Quota Alert */}
      {data?.llm_quota?.using_platform_default && !data?.llm_quota?.unlimited_platform_tokens && (
        <div
          className={`rounded-xl border p-3.5 text-xs flex flex-wrap items-center justify-between gap-3 ${
            data.llm_quota.quota_exceeded
              ? "border-rose-500/40 bg-rose-500/10 text-rose-700 dark:text-rose-300"
              : "border-amber-500/30 bg-amber-500/10 text-amber-800 dark:text-amber-200"
          }`}
        >
          <div className="space-y-0.5 min-w-0">
            <div className="font-semibold">
              {data.llm_quota.quota_exceeded
                ? `Free Starter Token Quota Exceeded (${Number(data.llm_quota.tokens_used || 0).toLocaleString()} / ${Number(data.llm_quota.token_quota || 50000).toLocaleString()} tokens)`
                : `Starter AI Token Allowance: ${Number(data.llm_quota.tokens_used || 0).toLocaleString()} / ${Number(data.llm_quota.token_quota || 50000).toLocaleString()} free tokens used`}
            </div>
            <div>
              {data.llm_quota.quota_exceeded
                ? "Connect your own LLM API key for unlimited usage, or contact the administrator at info@soluotech.com to activate unlimited platform tokens (paid plan)."
                : "Connect your own LLM model/API key anytime for unlimited usage, or contact info@soluotech.com to activate unlimited platform tokens."}
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <Link href="/providers">
              <Button size="xs" variant={data.llm_quota.quota_exceeded ? "default" : "outline"}>
                Connect My LLM
              </Button>
            </Link>
            <a href="mailto:info@soluotech.com?subject=Activate%20Unlimited%20Jobtex-Finder%20Tokens">
              <Button size="xs" variant="ghost">
                Contact info@soluotech.com
              </Button>
            </a>
          </div>
        </div>
      )}

      {/* 12 Mandatory Clickable KPI Cards */}
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3.5">
        {kpiCards.map((c) => (
          <Link key={c.label} href={c.href} className="block group">
            <Card
              size="sm"
              className={`h-full transition-all cursor-pointer group-hover:border-teal-500/60 group-hover:shadow-sm ${
                c.highlight ? "border-amber-500/50 bg-amber-500/5" : ""
              }`}
            >
              <CardHeader className="pb-1 flex flex-row items-center justify-between space-y-0">
                <CardDescription className="text-xs font-medium">{c.label}</CardDescription>
                <ArrowRight className="w-3.5 h-3.5 text-muted-foreground opacity-0 group-hover:opacity-100 transition-opacity" />
              </CardHeader>
              <CardContent className="flex items-end justify-between gap-2">
                <div className={`text-2xl font-bold tracking-tight ${c.accent || ""}`}>{c.value}</div>
                {c.hint && <span className={`text-[11px] font-medium ${c.hintClass || "text-amber-600 dark:text-amber-400"}`}>{c.hint}</span>}
              </CardContent>
            </Card>
          </Link>
        ))}
      </div>

      {/* Submission Success Rate (Submitted vs Unsubmitted) */}
      <Link href="/applications" className="block group">
        <Card className="transition-all cursor-pointer group-hover:border-teal-500/60 group-hover:shadow-sm">
          <CardHeader className="pb-2 flex flex-row flex-wrap items-center justify-between gap-2 space-y-0">
            <div className="flex items-center gap-2">
              <TrendingUp className="w-4 h-4 text-emerald-500" />
              <div>
                <CardTitle className="text-sm">Application Submission Success Rate</CardTitle>
                <CardDescription className="text-xs">
                  Verified submitted vs. unsubmitted applications across all pipelines
                </CardDescription>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <div className="text-right">
                <div
                  className={`text-2xl font-bold tracking-tight leading-none ${
                    successRatePct >= 50
                      ? "text-emerald-500"
                      : successRatePct >= 20
                      ? "text-teal-500"
                      : "text-amber-500"
                  }`}
                >
                  {successRatePct.toFixed(1)}%
                </div>
                <div className="text-[11px] text-muted-foreground mt-0.5">
                  {submittedCount.toLocaleString()} / {totalAppsCount.toLocaleString()} submitted
                </div>
              </div>
              <ArrowRight className="w-4 h-4 text-muted-foreground opacity-60 group-hover:opacity-100 transition-opacity" />
            </div>
          </CardHeader>
          <CardContent className="space-y-2.5">
            <div className="w-full h-3 rounded-full bg-rose-500/20 overflow-hidden flex border border-border/60">
              <div
                className="h-full bg-emerald-500 transition-all duration-500"
                style={{ width: `${Math.min(100, Math.max(0, successRatePct))}%` }}
                title={`Submitted: ${submittedCount} (${successRatePct.toFixed(1)}%)`}
              />
              <div
                className="h-full bg-rose-500/70 transition-all duration-500"
                style={{ width: `${Math.min(100, Math.max(0, unsubmittedPct))}%` }}
                title={`Unsubmitted: ${unsubmittedCount} (${unsubmittedPct.toFixed(1)}%)`}
              />
            </div>
            <div className="flex flex-wrap items-center justify-between gap-3 text-xs">
              <div className="flex items-center gap-4">
                <span className="flex items-center gap-1.5 font-medium text-emerald-600 dark:text-emerald-400">
                  <span className="w-2.5 h-2.5 rounded-full bg-emerald-500 inline-block" />
                  Submitted: {submittedCount.toLocaleString()} ({successRatePct.toFixed(1)}%)
                </span>
                <span className="flex items-center gap-1.5 font-medium text-rose-600 dark:text-rose-400">
                  <span className="w-2.5 h-2.5 rounded-full bg-rose-500/75 inline-block" />
                  Unsubmitted: {unsubmittedCount.toLocaleString()} ({unsubmittedPct.toFixed(1)}%)
                </span>
              </div>
              <span className="text-muted-foreground">
                Total Tracked: <strong className="text-foreground">{totalAppsCount.toLocaleString()}</strong>
              </span>
            </div>
          </CardContent>
        </Card>
      </Link>

      {/* ARTEX-Parity Token Usage & Cache Hit Analytics */}
      <TokenUsagePanel />

      {/* Recharts Analytics */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <div>
              <CardTitle className="text-sm">Vacancy Suitability Distribution</CardTitle>
              <CardDescription className="text-xs">Weighted scoring across discovered roles</CardDescription>
            </div>
            <Link href="/jobs" className="text-xs text-teal-500 flex items-center gap-1 hover:underline">
              Explore Jobs <ArrowRight className="w-3 h-3" />
            </Link>
          </CardHeader>
          <CardContent>
            <div className="h-56">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={scoreChart}>
                  <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
                  <XAxis dataKey="bucket" tick={{ fontSize: 12, fill: "var(--muted-foreground)" }} />
                  <YAxis allowDecimals={false} tick={{ fontSize: 12, fill: "var(--muted-foreground)" }} />
                  <Tooltip contentStyle={{ background: "var(--card)", border: "1px solid var(--border)", borderRadius: 8 }} />
                  <Bar dataKey="count" fill="#14b8a6" radius={[6, 6, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <div>
              <CardTitle className="text-sm">Application Performance by Country</CardTitle>
              <CardDescription className="text-xs">Prepared vs. verified submitted outcomes</CardDescription>
            </div>
            <Link href="/applications" className="text-xs text-teal-500 flex items-center gap-1 hover:underline">
              Track Pipeline <ArrowRight className="w-3 h-3" />
            </Link>
          </CardHeader>
          <CardContent>
            {countryChart.length === 0 ? (
              <div className="h-56 flex items-center justify-center text-sm text-muted-foreground">
                Performance analytics populate as applications are prepared and submitted.
              </div>
            ) : (
              <div className="h-56">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={countryChart}>
                    <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
                    <XAxis dataKey="country" tick={{ fontSize: 12, fill: "var(--muted-foreground)" }} />
                    <YAxis allowDecimals={false} tick={{ fontSize: 12, fill: "var(--muted-foreground)" }} />
                    <Tooltip contentStyle={{ background: "var(--card)", border: "1px solid var(--border)", borderRadius: 8 }} />
                    <Bar dataKey="total" name="Prepared" fill="#3b82f6" radius={[4, 4, 0, 0]} />
                    <Bar dataKey="submitted" name="Submitted" fill="#10b981" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Live Recent Activity (shadcn Trace) + Quick Controls */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <Card className="lg:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm flex items-center gap-2">
              <Clock className="w-4 h-4 text-teal-500" /> Recent Autonomous Execution Traces
            </CardTitle>
            <Link href="/activity" className="text-xs text-teal-500 hover:underline">Open SSE Stream →</Link>
          </CardHeader>
          <CardContent>
            <div className="space-y-2 max-h-72 overflow-y-auto">
              {(data?.recent_events || []).length === 0 ? (
                <div className="text-muted-foreground py-6 text-center text-xs">
                  No agent events recorded yet. Launch an autonomous job search task to see live planner & worker traces.
                </div>
              ) : (
                [...(data?.recent_events || [])].reverse().map((ev: any) => (
                  <Trace key={ev.id} className="p-2 rounded-lg bg-muted/60">
                    <TraceLine status={ev.severity === "error" ? "error" : undefined}>
                      <TraceIcon>
                        <Bot className="size-3.5 text-teal-500" />
                      </TraceIcon>
                      <span className={`badge shrink-0 ${statusColor(ev.severity)}`}>{ev.agent_role}</span>
                      <TraceTitle className="text-xs text-foreground">{ev.message}</TraceTitle>
                      <TraceDescription className="text-[11px] ml-auto">[{formatTime(ev.timestamp)}]</TraceDescription>
                    </TraceLine>
                  </Trace>
                ))
              )}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm">System Readiness & Controls</CardTitle>
            <CardDescription className="text-xs">Quick operational actions</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 text-xs">
            <Link href="/applications" className="flex items-center justify-between p-2.5 rounded-lg bg-muted/60 hover:bg-muted transition">
              <span className="flex items-center gap-2"><ShieldAlert className="w-4 h-4 text-amber-500" /> Pending Approvals</span>
              <Badge variant={k.pending_approvals > 0 ? "default" : "secondary"}>{k.pending_approvals ?? 0}</Badge>
            </Link>
            <Link href="/providers" className="flex items-center justify-between p-2.5 rounded-lg bg-muted/60 hover:bg-muted transition">
              <span className="flex items-center gap-2"><Cpu className="w-4 h-4 text-teal-500" /> Multi-LLM Router</span>
              <span className="text-muted-foreground">Configure →</span>
            </Link>
            <Link href="/graph" className="flex items-center justify-between p-2.5 rounded-lg bg-muted/60 hover:bg-muted transition">
              <span className="flex items-center gap-2"><CheckCircle2 className="w-4 h-4 text-emerald-500" /> Dual-Graph Explorer</span>
              <span className="text-muted-foreground">Inspect →</span>
            </Link>
            <div className="pt-1 flex gap-1.5">
              <a href={exportReportURL("markdown")} className="flex-1 text-center p-2 rounded-lg border border-border hover:bg-muted transition flex items-center justify-center gap-1">
                <Download className="w-3.5 h-3.5 text-teal-500" /> MD Report
              </a>
              <a href={exportReportURL("csv")} className="flex-1 text-center p-2 rounded-lg border border-border hover:bg-muted transition flex items-center justify-center gap-1">
                <Download className="w-3.5 h-3.5 text-teal-500" /> CSV
              </a>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
