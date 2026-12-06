"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  Activity,
  CheckCircle2,
  Globe,
  Mail,
  RefreshCw,
  Send,
  ShieldAlert,
  ShieldCheck,
  Users,
  XCircle,
} from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { apiFetch } from "@/lib/api";

interface SuperAdminSummary {
  total_users: number;
  active_users: number;
  total_tasks: number;
  running_tasks: number;
  total_applications: number;
  submitted_applications: number;
  gmail_connected_users: number;
  unique_visitors: number;
  total_visits: number;
}

interface SuperAdminUser {
  id: string;
  username: string;
  email: string;
  full_name: string;
  role: string;
  is_active: boolean;
  last_login_at: string | null;
  created_at: string;
  tasks_count: number;
  applications_count: number;
  submitted_count: number;
  cv_count: number;
  gmail_connected: boolean;
  gmail_email: string;
  onboarding_completed: boolean;
}

interface VisitorRecord {
  id: string;
  ip_address: string;
  country: string;
  country_code: string;
  region: string;
  city: string;
  isp: string;
  org: string;
  timezone: string;
  user_agent: string;
  last_path: string;
  user_email: string;
  user_name: string;
  visits: number;
  first_seen_at: string;
  last_seen_at: string;
}

export default function SuperAdminPage() {
  const [loading, setLoading] = useState(true);
  const [forbidden, setForbidden] = useState(false);
  const [error, setError] = useState("");
  const [summary, setSummary] = useState<SuperAdminSummary | null>(null);
  const [users, setUsers] = useState<SuperAdminUser[]>([]);
  const [visitors, setVisitors] = useState<VisitorRecord[]>([]);
  const [countryCounts, setCountryCounts] = useState<Record<string, number>>({});

  const loadData = async () => {
    setLoading(true);
    setError("");
    setForbidden(false);
    try {
      const [ov, vis] = await Promise.all([
        apiFetch<{ summary: SuperAdminSummary; users: SuperAdminUser[] }>("/api/superadmin/overview"),
        apiFetch<{ visitors: VisitorRecord[]; country_counts: Record<string, number> }>("/api/superadmin/visitors"),
      ]);
      setSummary(ov.summary);
      setUsers(ov.users || []);
      setVisitors(vis.visitors || []);
      setCountryCounts(vis.country_counts || {});
    } catch (err: any) {
      const msg = String(err?.message || "");
      if (msg.toLowerCase().includes("super admin") || msg.toLowerCase().includes("forbidden") || msg.includes("403")) {
        setForbidden(true);
      } else {
        setError(msg || "Failed to load Super Admin analytics");
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  if (forbidden) {
    return (
      <div className="max-w-lg mx-auto py-16">
        <Card className="border-rose-500/30">
          <CardHeader>
            <div className="w-10 h-10 rounded-xl bg-rose-500/15 text-rose-500 flex items-center justify-center mb-2">
              <ShieldAlert className="w-5 h-5" />
            </div>
            <CardTitle>Super Admin Access Required</CardTitle>
            <CardDescription>
              This console is strictly restricted to the platform Super Administrator. Ordinary user accounts cannot view platform-wide user statistics or visitor analytics.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Link href="/">
              <Button variant="outline">Return to Dashboard</Button>
            </Link>
          </CardContent>
        </Card>
      </div>
    );
  }

  const topCountries = Object.entries(countryCounts).sort((a, b) => b[1] - a[1]).slice(0, 8);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <Badge className="bg-teal-600 text-white">
              <ShieldCheck className="w-3 h-3 mr-1" /> Super Admin Only
            </Badge>
          </div>
          <h1 className="text-2xl font-bold tracking-tight mt-1">Platform Overview &amp; Visitor Analytics</h1>
          <p className="text-sm text-muted-foreground">
            Monitor registered accounts, per-user application totals, Google/Gmail connected integrations, and visitor IP intelligence powered by ipwho.is.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={loadData} disabled={loading}>
          <RefreshCw className={`w-3.5 h-3.5 mr-1.5 ${loading ? "animate-spin" : ""}`} />
          Refresh
        </Button>
      </div>

      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 p-3 text-sm text-rose-500">
          {error}
        </div>
      )}

      {/* KPI Summary Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription className="flex items-center gap-1.5">
              <Users className="w-3.5 h-3.5 text-teal-500" /> Registered Users
            </CardDescription>
            <CardTitle className="text-2xl">{summary?.total_users ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            {summary?.active_users ?? 0} active accounts
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription className="flex items-center gap-1.5">
              <Send className="w-3.5 h-3.5 text-emerald-500" /> Applications
            </CardDescription>
            <CardTitle className="text-2xl">{summary?.total_applications ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            {summary?.submitted_applications ?? 0} verified submitted
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription className="flex items-center gap-1.5">
              <Mail className="w-3.5 h-3.5 text-blue-500" /> Google / Gmail Connected
            </CardDescription>
            <CardTitle className="text-2xl">{summary?.gmail_connected_users ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Auto-OTP &amp; follow-up enabled
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription className="flex items-center gap-1.5">
              <Activity className="w-3.5 h-3.5 text-amber-500" /> Autonomous Tasks
            </CardDescription>
            <CardTitle className="text-2xl">{summary?.total_tasks ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            {summary?.running_tasks ?? 0} currently running
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardDescription className="flex items-center gap-1.5">
              <Globe className="w-3.5 h-3.5 text-indigo-500" /> Unique Visitors
            </CardDescription>
            <CardTitle className="text-2xl">{summary?.unique_visitors ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            {summary?.total_visits ?? 0} total visits tracked
          </CardContent>
        </Card>
      </div>

      {/* Users & Connected Apps Table */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Registered Users, Applications &amp; Google Connections</CardTitle>
          <CardDescription>
            Every user&apos;s candidate profile, CVs, tasks, applications, and Gmail credentials are strictly tenant-isolated.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-border text-left text-muted-foreground">
                  <th className="py-2 pr-3 font-medium">User</th>
                  <th className="py-2 pr-3 font-medium">Role</th>
                  <th className="py-2 pr-3 font-medium">Tasks</th>
                  <th className="py-2 pr-3 font-medium">Applications</th>
                  <th className="py-2 pr-3 font-medium">Submitted</th>
                  <th className="py-2 pr-3 font-medium">Google / Gmail</th>
                  <th className="py-2 pr-3 font-medium">Onboarded</th>
                  <th className="py-2 font-medium">Last Login</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/60">
                {users.map((u) => (
                  <tr key={u.id} className="hover:bg-muted/30">
                    <td className="py-2.5 pr-3">
                      <div className="font-medium">{u.full_name || u.username || "—"}</div>
                      <div className="text-[11px] text-muted-foreground">
                        {u.email} {u.username ? `(@${u.username})` : ""}
                      </div>
                    </td>
                    <td className="py-2.5 pr-3">
                      <Badge variant={u.role === "superadmin" ? "default" : "secondary"} className="uppercase text-[10px]">
                        {u.role}
                      </Badge>
                    </td>
                    <td className="py-2.5 pr-3 font-mono">{u.tasks_count}</td>
                    <td className="py-2.5 pr-3 font-mono">{u.applications_count}</td>
                    <td className="py-2.5 pr-3 font-mono text-emerald-600 dark:text-emerald-400 font-semibold">
                      {u.submitted_count}
                    </td>
                    <td className="py-2.5 pr-3">
                      {u.gmail_connected ? (
                        <span className="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400 font-medium">
                          <CheckCircle2 className="w-3.5 h-3.5" /> {u.gmail_email}
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 text-muted-foreground">
                          <XCircle className="w-3.5 h-3.5" /> Not connected
                        </span>
                      )}
                    </td>
                    <td className="py-2.5 pr-3">
                      {u.onboarding_completed ? (
                        <Badge variant="secondary" className="text-[10px] bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
                          Done
                        </Badge>
                      ) : (
                        <Badge variant="secondary" className="text-[10px] bg-amber-500/10 text-amber-600 dark:text-amber-400">
                          Pending
                        </Badge>
                      )}
                    </td>
                    <td className="py-2.5 text-muted-foreground">
                      {u.last_login_at ? new Date(u.last_login_at).toLocaleString() : "Never"}
                    </td>
                  </tr>
                ))}
                {users.length === 0 && !loading && (
                  <tr>
                    <td colSpan={8} className="py-6 text-center text-muted-foreground">
                      No registered users found.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* Visitor IP Intelligence (ipwho.is) */}
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle className="text-base">Visitor IP &amp; Geolocation Log (ipwho.is)</CardTitle>
              <CardDescription>
                Unique visitor IP addresses enriched with country, city, ISP, organization, and visit counts.
              </CardDescription>
            </div>
            {topCountries.length > 0 && (
              <div className="flex flex-wrap gap-1.5">
                {topCountries.map(([country, count]) => (
                  <Badge key={country} variant="outline" className="text-[10px]">
                    {country}: {count}
                  </Badge>
                ))}
              </div>
            )}
          </div>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-border text-left text-muted-foreground">
                  <th className="py-2 pr-3 font-medium">IP Address</th>
                  <th className="py-2 pr-3 font-medium">Location</th>
                  <th className="py-2 pr-3 font-medium">ISP / Org</th>
                  <th className="py-2 pr-3 font-medium">Visits</th>
                  <th className="py-2 pr-3 font-medium">Last Path</th>
                  <th className="py-2 pr-3 font-medium">Account</th>
                  <th className="py-2 font-medium">Last Seen</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/60">
                {visitors.map((v) => (
                  <tr key={v.id} className="hover:bg-muted/30">
                    <td className="py-2.5 pr-3 font-mono font-medium">{v.ip_address}</td>
                    <td className="py-2.5 pr-3">
                      {v.country ? (
                        <span>
                          {[v.city, v.region, v.country].filter(Boolean).join(", ")}
                        </span>
                      ) : (
                        <span className="text-muted-foreground">Resolving…</span>
                      )}
                    </td>
                    <td className="py-2.5 pr-3 text-muted-foreground">
                      {v.isp || v.org || "—"}
                    </td>
                    <td className="py-2.5 pr-3 font-mono">{v.visits}</td>
                    <td className="py-2.5 pr-3 font-mono text-[11px] text-muted-foreground">{v.last_path}</td>
                    <td className="py-2.5 pr-3 text-muted-foreground">
                      {v.user_email || "Anonymous"}
                    </td>
                    <td className="py-2.5 text-muted-foreground">
                      {new Date(v.last_seen_at).toLocaleString()}
                    </td>
                  </tr>
                ))}
                {visitors.length === 0 && !loading && (
                  <tr>
                    <td colSpan={7} className="py-6 text-center text-muted-foreground">
                      No visitor records captured yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
