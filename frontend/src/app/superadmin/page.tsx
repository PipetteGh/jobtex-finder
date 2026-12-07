"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  Activity,
  AlertTriangle,
  BarChart3,
  CheckCircle2,
  Clock,
  Copy,
  Download,
  Eye,
  EyeOff,
  FileText,
  Globe,
  KeyRound,
  Mail,
  RefreshCw,
  Send,
  ShieldAlert,
  ShieldCheck,
  Users,
  X,
  XCircle,
} from "lucide-react";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { apiFetch, getStoredToken } from "@/lib/api";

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
  llm_providers_count: number;
  platform_token_quota: number;
  unlimited_platform_tokens: boolean;
  platform_tokens_used: number;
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

interface VisitorEvent {
  id: string;
  ip_address: string;
  event_type: string;
  path: string;
  action: string;
  user_email: string;
  user_name: string;
  created_at: string;
}

interface UserStatsResponse {
  user: {
    id: string;
    username: string;
    email: string;
    full_name: string;
    role: string;
    gmail_connected: boolean;
    gmail_email: string;
    password_policy: string;
  };
  counts: {
    total_applications: number;
    submitted: number;
    unsubmitted: number;
    failed_or_error: number;
    withdrawn: number;
    tasks_count: number;
    status_counts: Record<string, number>;
  };
  submitted_applications: any[];
  unsubmitted_applications: any[];
  error_applications: any[];
  candidate_cvs: any[];
  uploaded_documents: any[];
  llm_providers: any[];
  tasks: any[];
  recent_activity: any[];
}

export default function SuperAdminPage() {
  const [loading, setLoading] = useState(true);
  const [forbidden, setForbidden] = useState(false);
  const [error, setError] = useState("");
  const [summary, setSummary] = useState<SuperAdminSummary | null>(null);
  const [users, setUsers] = useState<SuperAdminUser[]>([]);
  const [visitors, setVisitors] = useState<VisitorRecord[]>([]);
  const [recentEvents, setRecentEvents] = useState<VisitorEvent[]>([]);
  const [countryCounts, setCountryCounts] = useState<Record<string, number>>({});

  // User Statistics Modal State
  const [statsModalOpen, setStatsModalOpen] = useState(false);
  const [statsLoading, setStatsLoading] = useState(false);
  const [selectedUserStats, setSelectedUserStats] = useState<UserStatsResponse | null>(null);
  const [statsTab, setStatsTab] = useState<"submitted" | "unsubmitted" | "errors" | "cvs" | "llms" | "tasks" | "activity">("submitted");
  const [previewDoc, setPreviewDoc] = useState<{ title: string; text: string } | null>(null);
  const [revealedLLMKeys, setRevealedLLMKeys] = useState<Record<string, string>>({});
  const [revealingLLMId, setRevealingLLMId] = useState<string | null>(null);

  const toggleRevealLLMKey = async (providerId: string) => {
    if (revealedLLMKeys[providerId] !== undefined) {
      setRevealedLLMKeys((prev) => {
        const next = { ...prev };
        delete next[providerId];
        return next;
      });
      return;
    }
    setRevealingLLMId(providerId);
    try {
      const res = await apiFetch<{ has_api_key: boolean; api_key: string }>(
        `/api/superadmin/llm-providers/${providerId}/key`
      );
      setRevealedLLMKeys((prev) => ({
        ...prev,
        [providerId]: res.has_api_key ? res.api_key : "(No API key set — local/keyless)",
      }));
    } catch (err: any) {
      setError(err?.message || "Failed to view LLM API key");
    } finally {
      setRevealingLLMId(null);
    }
  };

  const openDocumentFile = (filePath: string, download = false) => {
    if (!filePath) return;
    const tok = getStoredToken();
    const qs = new URLSearchParams({ path: filePath, download: download ? "1" : "0" });
    if (tok) qs.set("token", tok);
    window.open(`/api/superadmin/documents/view?${qs.toString()}`, "_blank", "noopener,noreferrer");
  };

  // Password Reset & Reveal State
  const [resetTarget, setResetTarget] = useState<SuperAdminUser | null>(null);
  const [newPasswordInput, setNewPasswordInput] = useState("");
  const [resetBusy, setResetBusy] = useState(false);
  const [resetResult, setResetResult] = useState<{ email: string; new_password: string } | null>(null);
  const [togglingQuotaId, setTogglingQuotaId] = useState<string | null>(null);
  const [quotaModalUser, setQuotaModalUser] = useState<SuperAdminUser | null>(null);
  const [customQuotaInput, setCustomQuotaInput] = useState("");
  const [quotaBusy, setQuotaBusy] = useState(false);

  const updateUserTokenQuota = async (
    userId: string,
    payload: { unlimited_platform_tokens?: boolean; platform_token_quota?: number; add_tokens?: number }
  ) => {
    setTogglingQuotaId(userId);
    setQuotaBusy(true);
    try {
      const res = await apiFetch<{ platform_token_quota: number; unlimited_platform_tokens: boolean }>(
        `/api/superadmin/users/${userId}/token-quota`,
        {
          method: "POST",
          body: JSON.stringify(payload),
        }
      );
      await loadData();
      if (quotaModalUser && quotaModalUser.id === userId) {
        setQuotaModalUser({
          ...quotaModalUser,
          platform_token_quota: res.platform_token_quota,
          unlimited_platform_tokens: res.unlimited_platform_tokens,
        });
      }
    } catch (err: any) {
      setError(err?.message || "Failed to update token quota");
    } finally {
      setTogglingQuotaId(null);
      setQuotaBusy(false);
    }
  };
  const [revealedPasswords, setRevealedPasswords] = useState<Record<string, { value: string; available: boolean }>>({});
  const [revealingUserId, setRevealingUserId] = useState<string | null>(null);

  const toggleRevealPassword = async (userId: string) => {
    if (revealedPasswords[userId]) {
      setRevealedPasswords((prev) => {
        const next = { ...prev };
        delete next[userId];
        return next;
      });
      return;
    }
    setRevealingUserId(userId);
    try {
      const res = await apiFetch<{ available: boolean; password?: string; message?: string }>(
        `/api/superadmin/users/${userId}/password`
      );
      setRevealedPasswords((prev) => ({
        ...prev,
        [userId]: {
          available: Boolean(res.available),
          value: res.available ? String(res.password || "") : String(res.message || "Unavailable"),
        },
      }));
    } catch (err: any) {
      setError(err?.message || "Failed to view password");
    } finally {
      setRevealingUserId(null);
    }
  };

  // Visitor Activity Modal State
  const [visitorModalIP, setVisitorModalIP] = useState<string | null>(null);
  const [visitorEvents, setVisitorEvents] = useState<VisitorEvent[]>([]);
  const [visitorEventsLoading, setVisitorEventsLoading] = useState(false);

  // Super Admin Own Password Change Modal State
  const [selfPassOpen, setSelfPassOpen] = useState(false);
  const [selfCurPass, setSelfCurPass] = useState("");
  const [selfNewPass, setSelfNewPass] = useState("");
  const [selfConfirmPass, setSelfConfirmPass] = useState("");
  const [selfPassShow, setSelfPassShow] = useState(false);
  const [selfPassBusy, setSelfPassBusy] = useState(false);
  const [selfPassMsg, setSelfPassMsg] = useState<{ ok: boolean; text: string } | null>(null);

  // Registration OTP SMTP State (empty by default until Super Admin configures)
  const [smtpConfigured, setSmtpConfigured] = useState(false);
  const [smtpHost, setSmtpHost] = useState("");
  const [smtpPort, setSmtpPort] = useState("");
  const [smtpUser, setSmtpUser] = useState("");
  const [smtpPass, setSmtpPass] = useState("");
  const [smtpFrom, setSmtpFrom] = useState("");
  const [smtpHasPassword, setSmtpHasPassword] = useState(false);
  const [smtpTestEmail, setSmtpTestEmail] = useState("");
  const [smtpBusy, setSmtpBusy] = useState(false);
  const [smtpMsg, setSmtpMsg] = useState("");

  const loadData = async () => {
    setLoading(true);
    setError("");
    setForbidden(false);
    try {
      const [ov, vis, smtpRes] = await Promise.all([
        apiFetch<{ summary: SuperAdminSummary; users: SuperAdminUser[] }>("/api/superadmin/overview"),
        apiFetch<{ visitors: VisitorRecord[]; country_counts: Record<string, number>; recent_events: VisitorEvent[] }>(
          "/api/superadmin/visitors"
        ),
        apiFetch<{ configured: boolean; host: string; port: string; username: string; from_email: string; has_password: boolean }>(
          "/api/superadmin/smtp"
        ).catch(() => ({ configured: false, host: "", port: "", username: "", from_email: "", has_password: false })),
      ]);
      setSummary(ov.summary);
      setUsers(ov.users || []);
      setVisitors(vis.visitors || []);
      setCountryCounts(vis.country_counts || {});
      setRecentEvents(vis.recent_events || []);
      setSmtpConfigured(Boolean(smtpRes.configured));
      setSmtpHost(smtpRes.host || "");
      setSmtpPort(smtpRes.port || "");
      setSmtpUser(smtpRes.username || "");
      setSmtpFrom(smtpRes.from_email || "");
      setSmtpHasPassword(Boolean(smtpRes.has_password));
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

  const saveSMTP = async (e: React.FormEvent) => {
    e.preventDefault();
    setSmtpBusy(true);
    setSmtpMsg("");
    try {
      const res = await apiFetch<any>("/api/superadmin/smtp", {
        method: "PUT",
        body: JSON.stringify({
          host: smtpHost.trim(),
          port: smtpPort.trim(),
          username: smtpUser.trim(),
          password: smtpPass.trim(),
          from_email: smtpFrom.trim(),
        }),
      });
      setSmtpConfigured(Boolean(res.configured));
      setSmtpHasPassword(Boolean(res.has_password));
      setSmtpPass("");
      setSmtpMsg(res.message || "SMTP settings saved.");
    } catch (err: any) {
      setSmtpMsg(`Error: ${err?.message || "Failed to save SMTP settings"}`);
    } finally {
      setSmtpBusy(false);
    }
  };

  const testSMTP = async () => {
    setSmtpBusy(true);
    setSmtpMsg("Sending test OTP email...");
    try {
      const res = await apiFetch<any>("/api/superadmin/smtp/test", {
        method: "POST",
        body: JSON.stringify({ test_email: smtpTestEmail.trim() }),
      });
      setSmtpMsg(res.message || "Test email sent!");
    } catch (err: any) {
      setSmtpMsg(`Error: ${err?.message || "SMTP test failed"}`);
    } finally {
      setSmtpBusy(false);
    }
  };

  const clearSMTP = async () => {
    setSmtpBusy(true);
    setSmtpMsg("");
    try {
      await apiFetch("/api/superadmin/smtp", {
        method: "PUT",
        body: JSON.stringify({ clear: true }),
      });
      setSmtpConfigured(false);
      setSmtpHost("");
      setSmtpPort("");
      setSmtpUser("");
      setSmtpPass("");
      setSmtpFrom("");
      setSmtpHasPassword(false);
      setSmtpMsg("SMTP settings cleared.");
    } catch (err: any) {
      setSmtpMsg(`Error: ${err?.message || "Failed to clear SMTP settings"}`);
    } finally {
      setSmtpBusy(false);
    }
  };

  const handleSelfPasswordChange = async (e: React.FormEvent) => {
    e.preventDefault();
    setSelfPassMsg(null);
    if (!selfNewPass.trim() && !selfConfirmPass.trim()) {
      setSelfPassMsg({ ok: true, text: "No new password entered — your current Super Admin password is kept unchanged." });
      return;
    }
    if (!selfCurPass) {
      setSelfPassMsg({ ok: false, text: "Please enter your current password." });
      return;
    }
    if (selfNewPass !== selfConfirmPass) {
      setSelfPassMsg({ ok: false, text: "New password and confirmation do not match." });
      return;
    }
    setSelfPassBusy(true);
    try {
      const res = await apiFetch<{ ok: boolean; changed: boolean; message: string }>("/api/auth/change-password", {
        method: "POST",
        body: JSON.stringify({
          current_password: selfCurPass,
          new_password: selfNewPass,
          confirm_password: selfConfirmPass,
        }),
      });
      setSelfCurPass("");
      setSelfNewPass("");
      setSelfConfirmPass("");
      setSelfPassMsg({ ok: true, text: res.message || "Super Admin password updated successfully." });
    } catch (err: any) {
      setSelfPassMsg({ ok: false, text: err?.message || "Failed to update password." });
    } finally {
      setSelfPassBusy(false);
    }
  };

  const openUserStats = async (userId: string) => {
    setStatsModalOpen(true);
    setStatsLoading(true);
    setSelectedUserStats(null);
    setStatsTab("submitted");
    try {
      const data = await apiFetch<UserStatsResponse>(`/api/superadmin/users/${userId}/stats`);
      setSelectedUserStats(data);
    } catch (err: any) {
      setError(err?.message || "Failed to load user statistics");
      setStatsModalOpen(false);
    } finally {
      setStatsLoading(false);
    }
  };

  const handleResetPassword = async (autoGenerate: boolean) => {
    if (!resetTarget) return;
    setResetBusy(true);
    setResetResult(null);
    try {
      const res = await apiFetch<{ ok: boolean; email: string; new_password: string }>(
        `/api/superadmin/users/${resetTarget.id}/reset-password`,
        {
          method: "POST",
          body: JSON.stringify({ new_password: autoGenerate ? "" : newPasswordInput }),
        }
      );
      setResetResult({ email: res.email, new_password: res.new_password });
      setNewPasswordInput("");
    } catch (err: any) {
      setError(err?.message || "Password reset failed");
    } finally {
      setResetBusy(false);
    }
  };

  const openVisitorActivity = async (ip: string) => {
    setVisitorModalIP(ip);
    setVisitorEventsLoading(true);
    setVisitorEvents([]);
    try {
      const res = await apiFetch<{ events: VisitorEvent[] }>(
        `/api/superadmin/visitors/activity?ip=${encodeURIComponent(ip)}`
      );
      setVisitorEvents(res.events || []);
    } catch (err: any) {
      setError(err?.message || "Failed to load visitor activity");
    } finally {
      setVisitorEventsLoading(false);
    }
  };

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
            Inspect per-user submitted, unsubmitted &amp; failed applications, manage account credentials securely, and monitor all visitor pages &amp; actions via ipwho.is.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setSelfPassMsg(null);
              setSelfPassOpen(true);
            }}
          >
            <KeyRound className="w-3.5 h-3.5 mr-1.5" />
            Change My Password
          </Button>
          <Button variant="outline" size="sm" onClick={loadData} disabled={loading}>
            <RefreshCw className={`w-3.5 h-3.5 mr-1.5 ${loading ? "animate-spin" : ""}`} />
            Refresh
          </Button>
        </div>
      </div>

      {selfPassOpen && (
        <Card className="border-teal-500/40 bg-teal-500/5">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between gap-2">
              <div>
                <CardTitle className="text-base flex items-center gap-2">
                  <KeyRound className="w-4 h-4 text-teal-600" /> Change Super Admin Password
                </CardTitle>
                <CardDescription>
                  Update your Super Admin login password below, or close / leave blank to maintain your existing password.
                </CardDescription>
              </div>
              <Button variant="ghost" size="sm" onClick={() => setSelfPassOpen(false)}>
                <X className="w-4 h-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSelfPasswordChange} className="space-y-3 text-xs">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                <div className="space-y-1">
                  <label className="block font-medium text-muted-foreground">Current Password</label>
                  <Input
                    type={selfPassShow ? "text" : "password"}
                    value={selfCurPass}
                    onChange={(e) => setSelfCurPass(e.target.value)}
                    placeholder="Current Super Admin password"
                    autoComplete="current-password"
                  />
                </div>
                <div className="space-y-1">
                  <label className="block font-medium text-muted-foreground">New Password</label>
                  <Input
                    type={selfPassShow ? "text" : "password"}
                    value={selfNewPass}
                    onChange={(e) => setSelfNewPass(e.target.value)}
                    placeholder="Min 8 chars, letters + numbers + symbol"
                    autoComplete="new-password"
                  />
                </div>
                <div className="space-y-1">
                  <label className="block font-medium text-muted-foreground">Confirm New Password</label>
                  <Input
                    type={selfPassShow ? "text" : "password"}
                    value={selfConfirmPass}
                    onChange={(e) => setSelfConfirmPass(e.target.value)}
                    placeholder="Re-enter new password"
                    autoComplete="new-password"
                  />
                </div>
              </div>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <Button type="button" variant="outline" size="sm" onClick={() => setSelfPassShow((v) => !v)}>
                  {selfPassShow ? <EyeOff className="w-3.5 h-3.5 mr-1" /> : <Eye className="w-3.5 h-3.5 mr-1" />}
                  {selfPassShow ? "Hide Passwords" : "Show Passwords"}
                </Button>
                <div className="flex items-center gap-2">
                  <Button type="button" variant="ghost" size="sm" onClick={() => setSelfPassOpen(false)}>
                    Keep Current Password
                  </Button>
                  <Button type="submit" size="sm" disabled={selfPassBusy}>
                    {selfPassBusy ? "Updating..." : "Save New Password"}
                  </Button>
                </div>
              </div>
              {selfPassMsg && (
                <div
                  className={`p-2.5 rounded-md border text-xs ${
                    selfPassMsg.ok
                      ? "bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300"
                      : "bg-rose-500/10 border-rose-500/30 text-rose-700 dark:text-rose-300"
                  }`}
                >
                  {selfPassMsg.text}
                </div>
              )}
            </form>
          </CardContent>
        </Card>
      )}

      {error && (
        <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 p-3 text-sm text-rose-500 flex items-center justify-between">
          <span>{error}</span>
          <button type="button" onClick={() => setError("")} className="text-xs underline">Dismiss</button>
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
            {summary?.total_visits ?? 0} total events tracked
          </CardContent>
        </Card>
      </div>

      {/* SMTP Email for User Registration OTP (Super Admin Only — Empty by Default) */}
      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle className="text-base flex items-center gap-2">
                <Mail className="w-4 h-4 text-teal-600" /> SMTP Email for User Registration OTP
              </CardTitle>
              <CardDescription>
                Dedicated outbound SMTP server used exclusively to deliver 6-digit registration verification OTP emails. Empty by default — never uses any user&apos;s personal Gmail inbox.
              </CardDescription>
            </div>
            {smtpConfigured ? (
              <Badge className="bg-emerald-600 text-white">Configured</Badge>
            ) : (
              <Badge variant="outline" className="border-amber-500/50 text-amber-700 dark:text-amber-300">
                Not Configured (Empty by Default)
              </Badge>
            )}
          </div>
        </CardHeader>
        <CardContent>
          <form onSubmit={saveSMTP} className="space-y-3 text-xs">
            <div className="grid grid-cols-1 md:grid-cols-5 gap-3">
              <div className="space-y-1">
                <label className="block font-medium text-muted-foreground">SMTP Host</label>
                <Input
                  value={smtpHost}
                  onChange={(e) => setSmtpHost(e.target.value)}
                  placeholder="e.g. smtp.gmail.com or mail.soluotech.com"
                  className="font-mono text-xs"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-muted-foreground">SMTP Port</label>
                <Input
                  value={smtpPort}
                  onChange={(e) => setSmtpPort(e.target.value)}
                  placeholder="587 (STARTTLS) or 465 (SSL)"
                  className="font-mono text-xs"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-muted-foreground">SMTP Username</label>
                <Input
                  value={smtpUser}
                  onChange={(e) => setSmtpUser(e.target.value)}
                  placeholder="noreply@yourdomain.com"
                  className="font-mono text-xs"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-muted-foreground">
                  SMTP Password {smtpHasPassword && <span className="text-emerald-600">(Saved)</span>}
                </label>
                <Input
                  type="password"
                  value={smtpPass}
                  onChange={(e) => setSmtpPass(e.target.value)}
                  placeholder={smtpHasPassword ? "Leave blank to keep saved password" : "SMTP / App Password"}
                  className="font-mono text-xs"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-muted-foreground">From Email Address</label>
                <Input
                  value={smtpFrom}
                  onChange={(e) => setSmtpFrom(e.target.value)}
                  placeholder="noreply@yourdomain.com"
                  className="font-mono text-xs"
                />
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
              <div className="flex flex-wrap items-center gap-2">
                <Button type="submit" size="sm" disabled={smtpBusy}>
                  Save SMTP Settings
                </Button>
                <Input
                  value={smtpTestEmail}
                  onChange={(e) => setSmtpTestEmail(e.target.value)}
                  placeholder="Test recipient email (optional)"
                  className="w-56 h-8 text-xs font-mono"
                />
                <Button type="button" size="sm" variant="outline" disabled={smtpBusy || !smtpConfigured} onClick={testSMTP}>
                  <Send className="w-3.5 h-3.5 mr-1" /> Send Test OTP
                </Button>
                {smtpConfigured && (
                  <Button type="button" size="sm" variant="ghost" disabled={smtpBusy} onClick={clearSMTP} className="text-rose-600">
                    Clear
                  </Button>
                )}
              </div>
              {smtpMsg && (
                <span className={`text-xs font-medium ${smtpMsg.startsWith("Error:") ? "text-rose-600" : "text-emerald-600"}`}>
                  {smtpMsg}
                </span>
              )}
            </div>
          </form>
        </CardContent>
      </Card>

      {/* Users & Connected Apps Table */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Registered Users, Applications &amp; Account Controls</CardTitle>
          <CardDescription>
            Click <strong>View Statistics</strong> to inspect each user&apos;s successful submitted jobs, unsubmitted jobs, errors, tasks, and activity. Passwords are protected by one-way Argon2id hashing — use <strong>Reset Password</strong> to issue a new password securely.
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
                  <th className="py-2 pr-3 font-medium">Total Apps</th>
                  <th className="py-2 pr-3 font-medium">Submitted</th>
                  <th className="py-2 pr-3 font-medium">Google / Gmail</th>
                  <th className="py-2 pr-3 font-medium">Token Plan</th>
                  <th className="py-2 pr-3 font-medium">Password</th>
                  <th className="py-2 font-medium text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/60">
                {users.map((u) => {
                  const revealed = revealedPasswords[u.id];
                  return (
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
                    <td className="py-2.5 pr-3 whitespace-nowrap">
                      <div className="flex items-center gap-1.5">
                        {u.unlimited_platform_tokens ? (
                          <Badge className="bg-emerald-600 text-white text-[10px]">Unlimited</Badge>
                        ) : (
                          <Badge variant="secondary" className="text-[10px] font-mono">
                            {Number(u.platform_tokens_used || 0).toLocaleString()} / {Math.round((u.platform_token_quota || 50000) / 1000)}k
                          </Badge>
                        )}
                        {u.role !== "superadmin" && (
                          <Button
                            size="xs"
                            variant="outline"
                            disabled={togglingQuotaId === u.id}
                            onClick={() => {
                              setQuotaModalUser(u);
                              setCustomQuotaInput(String(u.platform_token_quota || 50000));
                            }}
                            title="Add more tokens, set custom quota, or toggle Unlimited Platform Tokens"
                          >
                            + Tokens
                          </Button>
                        )}
                      </div>
                    </td>
                    <td className="py-2.5 pr-3">
                      <div className="flex items-center gap-1.5">
                        {revealed ? (
                          revealed.available ? (
                            <span className="inline-flex items-center gap-1 rounded bg-muted px-2 py-0.5 font-mono text-[11px] border border-border">
                              <span>{revealed.value}</span>
                              <button
                                type="button"
                                onClick={() => navigator.clipboard?.writeText(revealed.value)}
                                title="Copy password"
                                className="text-muted-foreground hover:text-foreground"
                              >
                                <Copy className="w-3 h-3" />
                              </button>
                            </span>
                          ) : (
                            <span className="text-[11px] text-amber-600 dark:text-amber-400 max-w-[180px] truncate" title={revealed.value}>
                              Awaiting next login / reset
                            </span>
                          )
                        ) : (
                          <button
                            type="button"
                            onClick={() => toggleRevealPassword(u.id)}
                            disabled={revealingUserId === u.id}
                            className="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[11px] font-mono text-muted-foreground hover:text-foreground hover:bg-muted transition"
                            title="Click to reveal password"
                          >
                            <span>••••••••</span>
                            <Eye className="w-3 h-3" />
                          </button>
                        )}
                        {revealed && (
                          <button
                            type="button"
                            onClick={() => toggleRevealPassword(u.id)}
                            title="Hide password"
                            className="text-muted-foreground hover:text-foreground"
                          >
                            <EyeOff className="w-3.5 h-3.5" />
                          </button>
                        )}
                      </div>
                    </td>
                    <td className="py-2.5 text-right whitespace-nowrap">
                      <div className="inline-flex items-center gap-1">
                        <Button size="xs" variant="outline" onClick={() => openUserStats(u.id)}>
                          <BarChart3 className="w-3 h-3 mr-1" /> Stats &amp; CVs
                        </Button>
                        <Button
                          size="xs"
                          variant="ghost"
                          onClick={() => {
                            setResetTarget(u);
                            setNewPasswordInput("");
                            setResetResult(null);
                          }}
                          title="Reset password"
                        >
                          <KeyRound className="w-3 h-3" />
                        </Button>
                      </div>
                    </td>
                  </tr>
                  );
                })}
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
                Click <strong>View Activity</strong> on any visitor to inspect every page they visited and every action they performed.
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
                  <th className="py-2 pr-3 font-medium">Events</th>
                  <th className="py-2 pr-3 font-medium">Last Page</th>
                  <th className="py-2 pr-3 font-medium">Account</th>
                  <th className="py-2 pr-3 font-medium">Last Seen</th>
                  <th className="py-2 font-medium text-right">Activity</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/60">
                {visitors.map((v) => (
                  <tr key={v.id} className="hover:bg-muted/30">
                    <td className="py-2.5 pr-3 font-mono font-medium">{v.ip_address}</td>
                    <td className="py-2.5 pr-3">
                      {v.country ? (
                        <span>{[v.city, v.region, v.country].filter(Boolean).join(", ")}</span>
                      ) : (
                        <span className="text-muted-foreground">Resolving…</span>
                      )}
                    </td>
                    <td className="py-2.5 pr-3 text-muted-foreground">{v.isp || v.org || "—"}</td>
                    <td className="py-2.5 pr-3 font-mono">{v.visits}</td>
                    <td className="py-2.5 pr-3 font-mono text-[11px] text-muted-foreground">{v.last_path}</td>
                    <td className="py-2.5 pr-3 text-muted-foreground">{v.user_email || "Anonymous"}</td>
                    <td className="py-2.5 pr-3 text-muted-foreground">
                      {new Date(v.last_seen_at).toLocaleString()}
                    </td>
                    <td className="py-2.5 text-right">
                      <Button size="xs" variant="outline" onClick={() => openVisitorActivity(v.ip_address)}>
                        <Eye className="w-3 h-3 mr-1" /> View Activity
                      </Button>
                    </td>
                  </tr>
                ))}
                {visitors.length === 0 && !loading && (
                  <tr>
                    <td colSpan={8} className="py-6 text-center text-muted-foreground">
                      No visitor records captured yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* Live Visitor Pages & Actions Feed */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Recent Visitor Pages &amp; Actions Feed</CardTitle>
          <CardDescription>
            Real-time log of all pages visited and UI actions performed across all visitors and signed-in accounts.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto max-h-96 overflow-y-auto">
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-border text-left text-muted-foreground sticky top-0 bg-card">
                  <th className="py-2 pr-3 font-medium">Time</th>
                  <th className="py-2 pr-3 font-medium">IP</th>
                  <th className="py-2 pr-3 font-medium">User</th>
                  <th className="py-2 pr-3 font-medium">Type</th>
                  <th className="py-2 pr-3 font-medium">Page</th>
                  <th className="py-2 font-medium">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/60">
                {recentEvents.map((ev) => (
                  <tr key={ev.id} className="hover:bg-muted/30">
                    <td className="py-2 pr-3 text-muted-foreground whitespace-nowrap">
                      {new Date(ev.created_at).toLocaleString()}
                    </td>
                    <td className="py-2 pr-3 font-mono">{ev.ip_address}</td>
                    <td className="py-2 pr-3 text-muted-foreground">{ev.user_email || "Anonymous"}</td>
                    <td className="py-2 pr-3">
                      <Badge variant="outline" className="text-[10px]">
                        {ev.event_type}
                      </Badge>
                    </td>
                    <td className="py-2 pr-3 font-mono text-[11px]">{ev.path}</td>
                    <td className="py-2">{ev.action}</td>
                  </tr>
                ))}
                {recentEvents.length === 0 && !loading && (
                  <tr>
                    <td colSpan={6} className="py-6 text-center text-muted-foreground">
                      No page views or actions logged yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* USER STATISTICS DRILL-DOWN MODAL */}
      {statsModalOpen && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setStatsModalOpen(false)}
        >
          <Card
            className="w-full max-w-5xl max-h-[88vh] flex flex-col shadow-2xl overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            <CardHeader className="border-b border-border flex flex-row items-start justify-between gap-3">
              <div>
                <CardTitle className="text-lg">
                  User Statistics — {selectedUserStats?.user.full_name || selectedUserStats?.user.email || "Loading…"}
                </CardTitle>
                <CardDescription>
                  {selectedUserStats
                    ? `${selectedUserStats.user.email} · Role: ${selectedUserStats.user.role} · Gmail: ${
                        selectedUserStats.user.gmail_connected ? selectedUserStats.user.gmail_email : "Not connected"
                      }`
                    : "Loading detailed application & activity breakdown…"}
                </CardDescription>
              </div>
              <Button variant="ghost" size="icon-sm" onClick={() => setStatsModalOpen(false)}>
                <X className="w-4 h-4" />
              </Button>
            </CardHeader>

            <CardContent className="flex-1 overflow-y-auto py-4 space-y-4">
              {statsLoading || !selectedUserStats ? (
                <div className="py-12 text-center text-sm text-muted-foreground">Loading user statistics…</div>
              ) : (
                <>
                  {/* Per-User KPI Strip */}
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                    <div className="rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-3">
                      <div className="text-[11px] text-emerald-600 dark:text-emerald-400 font-medium flex items-center gap-1">
                        <CheckCircle2 className="w-3.5 h-3.5" /> Submitted (Successful)
                      </div>
                      <div className="text-2xl font-bold mt-1">{selectedUserStats.counts.submitted}</div>
                    </div>
                    <div className="rounded-lg border border-amber-500/30 bg-amber-500/10 p-3">
                      <div className="text-[11px] text-amber-600 dark:text-amber-400 font-medium flex items-center gap-1">
                        <Clock className="w-3.5 h-3.5" /> Unsubmitted / Pending
                      </div>
                      <div className="text-2xl font-bold mt-1">{selectedUserStats.counts.unsubmitted}</div>
                    </div>
                    <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 p-3">
                      <div className="text-[11px] text-rose-600 dark:text-rose-400 font-medium flex items-center gap-1">
                        <AlertTriangle className="w-3.5 h-3.5" /> Failed / Error
                      </div>
                      <div className="text-2xl font-bold mt-1">{selectedUserStats.counts.failed_or_error}</div>
                    </div>
                    <div className="rounded-lg border border-border bg-muted/40 p-3">
                      <div className="text-[11px] text-muted-foreground font-medium">Total Applications / Tasks</div>
                      <div className="text-2xl font-bold mt-1">
                        {selectedUserStats.counts.total_applications}{" "}
                        <span className="text-xs font-normal text-muted-foreground">
                          ({selectedUserStats.counts.tasks_count} tasks)
                        </span>
                      </div>
                    </div>
                  </div>

                  {/* Tabs */}
                  <div className="flex flex-wrap gap-1.5 border-b border-border pb-2">
                    {[
                      { key: "submitted", label: `Submitted (${selectedUserStats.submitted_applications.length})` },
                      { key: "unsubmitted", label: `Unsubmitted (${selectedUserStats.unsubmitted_applications.length})` },
                      { key: "errors", label: `Errors / Uncertain (${selectedUserStats.error_applications.length})` },
                      {
                        key: "cvs",
                        label: `Candidate CVs (${
                          (selectedUserStats.candidate_cvs?.length || 0) + (selectedUserStats.uploaded_documents?.length || 0)
                        })`,
                      },
                      { key: "llms", label: `LLM & API Keys (${selectedUserStats.llm_providers?.length || 0})` },
                      { key: "tasks", label: `Tasks (${selectedUserStats.tasks.length})` },
                      { key: "activity", label: `Activity (${selectedUserStats.recent_activity.length})` },
                    ].map((t) => (
                      <Button
                        key={t.key}
                        size="xs"
                        variant={statsTab === t.key ? "default" : "outline"}
                        onClick={() => setStatsTab(t.key as any)}
                      >
                        {t.label}
                      </Button>
                    ))}
                  </div>

                  {/* Tab Content */}
                  {(statsTab === "submitted" || statsTab === "unsubmitted" || statsTab === "errors") && (
                    <div className="overflow-x-auto">
                      <table className="w-full text-xs">
                        <thead>
                          <tr className="border-b border-border text-left text-muted-foreground">
                            <th className="py-2 pr-3 font-medium">Position / Employer</th>
                            <th className="py-2 pr-3 font-medium">Portal</th>
                            <th className="py-2 pr-3 font-medium">Status</th>
                            <th className="py-2 pr-3 font-medium">Score</th>
                            <th className="py-2 pr-3 font-medium">CV &amp; Cover Letter Used</th>
                            <th className="py-2 pr-3 font-medium">Details / Notes</th>
                            <th className="py-2 font-medium">Updated</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-border/60">
                          {(statsTab === "submitted"
                            ? selectedUserStats.submitted_applications
                            : statsTab === "unsubmitted"
                            ? selectedUserStats.unsubmitted_applications
                            : selectedUserStats.error_applications
                          ).map((a: any) => (
                            <tr key={a.id} className="hover:bg-muted/30">
                              <td className="py-2 pr-3">
                                <div className="font-medium">{a.position_title || "Untitled Role"}</div>
                                <div className="text-[11px] text-muted-foreground">
                                  {a.employer_name} {a.country ? `· ${a.country}` : ""}
                                </div>
                              </td>
                              <td className="py-2 pr-3 text-muted-foreground">{a.source_portal || "—"}</td>
                              <td className="py-2 pr-3">
                                <Badge variant="secondary" className="text-[10px]">
                                  {a.status}
                                </Badge>
                              </td>
                              <td className="py-2 pr-3 font-mono">{Math.round(Number(a.match_score || 0))}%</td>
                              <td className="py-2 pr-3 whitespace-nowrap">
                                <div className="flex flex-wrap items-center gap-1">
                                  {a.cv_pdf_path ? (
                                    <Button
                                      size="xs"
                                      variant="outline"
                                      onClick={() => openDocumentFile(a.cv_pdf_path, false)}
                                      title={a.cv_name || "View CV PDF"}
                                    >
                                      <FileText className="w-3 h-3 mr-1 text-teal-500" /> CV
                                    </Button>
                                  ) : a.cv_docx_path ? (
                                    <Button
                                      size="xs"
                                      variant="outline"
                                      onClick={() => openDocumentFile(a.cv_docx_path, true)}
                                    >
                                      <Download className="w-3 h-3 mr-1" /> CV
                                    </Button>
                                  ) : null}
                                  {a.cover_letter_pdf_path ? (
                                    <Button
                                      size="xs"
                                      variant="outline"
                                      onClick={() => openDocumentFile(a.cover_letter_pdf_path, false)}
                                      title={a.cover_letter_title || "View Cover Letter PDF"}
                                    >
                                      <FileText className="w-3 h-3 mr-1 text-blue-500" /> Cover Letter
                                    </Button>
                                  ) : a.cover_letter_text ? (
                                    <Button
                                      size="xs"
                                      variant="outline"
                                      onClick={() =>
                                        setPreviewDoc({
                                          title: a.cover_letter_title || `Cover Letter — ${a.employer_name}`,
                                          text: a.cover_letter_text,
                                        })
                                      }
                                    >
                                      <Eye className="w-3 h-3 mr-1 text-blue-500" /> Read Letter
                                    </Button>
                                  ) : null}
                                  {!a.cv_pdf_path && !a.cv_docx_path && !a.cover_letter_pdf_path && !a.cover_letter_text && (
                                    <span className="text-muted-foreground">—</span>
                                  )}
                                </div>
                              </td>
                              <td className="py-2 pr-3 max-w-xs truncate text-muted-foreground" title={a.auditor_notes || a.notes || a.application_reference}>
                                {a.application_reference || a.auditor_notes || a.notes || "—"}
                              </td>
                              <td className="py-2 text-muted-foreground whitespace-nowrap">
                                {new Date(a.submitted_at || a.updated_at).toLocaleString()}
                              </td>
                            </tr>
                          ))}
                          {(statsTab === "submitted"
                            ? selectedUserStats.submitted_applications
                            : statsTab === "unsubmitted"
                            ? selectedUserStats.unsubmitted_applications
                            : selectedUserStats.error_applications
                          ).length === 0 && (
                            <tr>
                              <td colSpan={7} className="py-6 text-center text-muted-foreground">
                                No applications in this category.
                              </td>
                            </tr>
                          )}
                        </tbody>
                      </table>
                    </div>
                  )}

                  {statsTab === "cvs" && (
                    <div className="space-y-4">
                      <div>
                        <div className="text-xs font-semibold mb-2">Generated Master &amp; Tailored CVs</div>
                        <div className="space-y-2">
                          {(selectedUserStats.candidate_cvs || []).map((cv: any) => (
                            <div
                              key={cv.id}
                              className="rounded-lg border border-border p-3 text-xs flex flex-wrap items-center justify-between gap-2"
                            >
                              <div>
                                <div className="font-semibold flex items-center gap-1.5">
                                  {cv.version_name}
                                  {cv.is_master && (
                                    <Badge variant="default" className="text-[10px]">
                                      Master CV
                                    </Badge>
                                  )}
                                </div>
                                <div className="text-[11px] text-muted-foreground">
                                  Focus: {cv.role_focus} · Lang: {cv.language} · {new Date(cv.created_at).toLocaleString()}
                                </div>
                              </div>
                              <div className="flex items-center gap-1.5">
                                {cv.pdf_path && (
                                  <Button size="xs" variant="outline" onClick={() => openDocumentFile(cv.pdf_path, false)}>
                                    <Eye className="w-3 h-3 mr-1" /> View PDF
                                  </Button>
                                )}
                                {cv.docx_path && (
                                  <Button size="xs" variant="outline" onClick={() => openDocumentFile(cv.docx_path, true)}>
                                    <Download className="w-3 h-3 mr-1" /> DOCX
                                  </Button>
                                )}
                              </div>
                            </div>
                          ))}
                          {(selectedUserStats.candidate_cvs || []).length === 0 && (
                            <div className="text-xs text-muted-foreground py-3">No generated CV versions yet.</div>
                          )}
                        </div>
                      </div>

                      <div>
                        <div className="text-xs font-semibold mb-2">Uploaded Candidate Documents</div>
                        <div className="space-y-2">
                          {(selectedUserStats.uploaded_documents || []).map((doc: any) => (
                            <div
                              key={doc.id}
                              className="rounded-lg border border-border p-3 text-xs flex flex-wrap items-center justify-between gap-2"
                            >
                              <div>
                                <div className="font-semibold">{doc.original_name}</div>
                                <div className="text-[11px] text-muted-foreground">
                                  Type: {doc.doc_type} · {(Number(doc.size_bytes || 0) / 1024).toFixed(1)} KB ·{" "}
                                  {new Date(doc.created_at).toLocaleString()}
                                </div>
                              </div>
                              {doc.storage_path && (
                                <Button size="xs" variant="outline" onClick={() => openDocumentFile(doc.storage_path, false)}>
                                  <Eye className="w-3 h-3 mr-1" /> Open File
                                </Button>
                              )}
                            </div>
                          ))}
                          {(selectedUserStats.uploaded_documents || []).length === 0 && (
                            <div className="text-xs text-muted-foreground py-3">No uploaded source documents yet.</div>
                          )}
                        </div>
                      </div>
                    </div>
                  )}

                  {statsTab === "llms" && (
                    <div className="space-y-2.5">
                      {(selectedUserStats.llm_providers || []).map((lp: any) => {
                        const revealedKey = revealedLLMKeys[lp.id];
                        return (
                          <div
                            key={lp.id}
                            className="rounded-lg border border-border p-3 text-xs flex flex-wrap items-center justify-between gap-3"
                          >
                            <div className="space-y-0.5">
                              <div className="font-semibold flex items-center gap-2">
                                <span>{lp.name}</span>
                                <Badge variant={lp.is_enabled ? "default" : "secondary"} className="text-[10px]">
                                  {lp.is_enabled ? "Active" : "Disabled"}
                                </Badge>
                                <Badge variant="outline" className="text-[10px] uppercase">
                                  {lp.provider_type}
                                </Badge>
                              </div>
                              <div className="text-[11px] text-muted-foreground font-mono">
                                Model: {lp.default_model || "—"} {lp.base_url ? `· ${lp.base_url}` : ""} · Health:{" "}
                                {lp.health_status}
                              </div>
                            </div>
                            <div className="flex items-center gap-1.5">
                              {lp.has_api_key ? (
                                revealedKey !== undefined ? (
                                  <div className="flex items-center gap-1.5">
                                    <span className="rounded bg-muted px-2 py-1 font-mono text-[11px] border border-border max-w-[260px] truncate" title={revealedKey}>
                                      {revealedKey}
                                    </span>
                                    <Button
                                      size="xs"
                                      variant="ghost"
                                      onClick={() => navigator.clipboard?.writeText(revealedKey)}
                                      title="Copy API key"
                                    >
                                      <Copy className="w-3 h-3" />
                                    </Button>
                                    <Button
                                      size="xs"
                                      variant="ghost"
                                      onClick={() => toggleRevealLLMKey(lp.id)}
                                      title="Hide API key"
                                    >
                                      <EyeOff className="w-3 h-3" />
                                    </Button>
                                  </div>
                                ) : (
                                  <Button
                                    size="xs"
                                    variant="outline"
                                    disabled={revealingLLMId === lp.id}
                                    onClick={() => toggleRevealLLMKey(lp.id)}
                                  >
                                    <Eye className="w-3 h-3 mr-1" /> Reveal API Key
                                  </Button>
                                )
                              ) : (
                                <span className="text-[11px] text-muted-foreground">No API key (local/keyless)</span>
                              )}
                            </div>
                          </div>
                        );
                      })}
                      {(selectedUserStats.llm_providers || []).length === 0 && (
                        <div className="py-6 text-center text-xs text-muted-foreground">
                          This user has not connected their own LLM provider yet — their tasks automatically fall back to the Super Admin&apos;s active default LLM.
                        </div>
                      )}
                    </div>
                  )}

                  {statsTab === "tasks" && (
                    <div className="space-y-2">
                      {selectedUserStats.tasks.map((t: any) => (
                        <div key={t.id} className="rounded-lg border border-border p-3 text-xs flex items-start justify-between gap-3">
                          <div>
                            <div className="font-semibold">{t.name}</div>
                            <div className="text-muted-foreground mt-0.5">{t.instruction}</div>
                          </div>
                          <Badge variant="secondary">{t.status}</Badge>
                        </div>
                      ))}
                      {selectedUserStats.tasks.length === 0 && (
                        <div className="py-6 text-center text-xs text-muted-foreground">No tasks created yet.</div>
                      )}
                    </div>
                  )}

                  {statsTab === "activity" && (
                    <div className="overflow-x-auto">
                      <table className="w-full text-xs">
                        <thead>
                          <tr className="border-b border-border text-left text-muted-foreground">
                            <th className="py-2 pr-3 font-medium">Time</th>
                            <th className="py-2 pr-3 font-medium">Source</th>
                            <th className="py-2 pr-3 font-medium">Page / Resource</th>
                            <th className="py-2 pr-3 font-medium">Action</th>
                            <th className="py-2 font-medium">IP</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-border/60">
                          {selectedUserStats.recent_activity.map((act: any, idx: number) => (
                            <tr key={idx}>
                              <td className="py-2 pr-3 text-muted-foreground whitespace-nowrap">
                                {new Date(act.created_at).toLocaleString()}
                              </td>
                              <td className="py-2 pr-3">
                                <Badge variant="outline" className="text-[10px]">{act.source}</Badge>
                              </td>
                              <td className="py-2 pr-3 font-mono text-[11px]">{act.path}</td>
                              <td className="py-2 pr-3">{act.action}</td>
                              <td className="py-2 font-mono text-muted-foreground">{act.ip_address}</td>
                            </tr>
                          ))}
                          {selectedUserStats.recent_activity.length === 0 && (
                            <tr>
                              <td colSpan={5} className="py-6 text-center text-muted-foreground">
                                No recent activity logged for this user.
                              </td>
                            </tr>
                          )}
                        </tbody>
                      </table>
                    </div>
                  )}
                </>
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {/* MANAGE PLATFORM TOKEN QUOTA MODAL */}
      {quotaModalUser && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setQuotaModalUser(null)}
        >
          <Card className="w-full max-w-md shadow-2xl" onClick={(e) => e.stopPropagation()}>
            <CardHeader className="border-b border-border flex flex-row items-start justify-between">
              <div>
                <CardTitle className="text-base">Manage Platform Default LLM Tokens</CardTitle>
                <CardDescription>
                  {quotaModalUser.full_name} ({quotaModalUser.email})
                </CardDescription>
              </div>
              <Button variant="ghost" size="icon-sm" onClick={() => setQuotaModalUser(null)}>
                <X className="w-4 h-4" />
              </Button>
            </CardHeader>
            <CardContent className="py-4 space-y-4 text-xs">
              <div className="rounded-lg border border-border bg-muted/40 p-3 flex items-center justify-between">
                <div>
                  <div className="text-muted-foreground">Current Default-LLM Usage</div>
                  <div className="font-mono text-sm font-bold mt-0.5">
                    {Number(quotaModalUser.platform_tokens_used || 0).toLocaleString()} /{" "}
                    {quotaModalUser.unlimited_platform_tokens
                      ? "Unlimited"
                      : Number(quotaModalUser.platform_token_quota || 50000).toLocaleString()}{" "}
                    tokens
                  </div>
                </div>
                <Badge variant={quotaModalUser.unlimited_platform_tokens ? "default" : "secondary"}>
                  {quotaModalUser.unlimited_platform_tokens ? "Unlimited" : "Quota Plan"}
                </Badge>
              </div>

              <div className="space-y-1.5">
                <div className="font-medium">Quick Top-Up (Increase Token Allowance)</div>
                <div className="grid grid-cols-4 gap-2">
                  {[
                    { label: "+50k", amount: 50000 },
                    { label: "+100k", amount: 100000 },
                    { label: "+500k", amount: 500000 },
                    { label: "+1M", amount: 1000000 },
                  ].map((opt) => (
                    <Button
                      key={opt.label}
                      size="sm"
                      variant="outline"
                      disabled={quotaBusy}
                      onClick={() =>
                        updateUserTokenQuota(quotaModalUser.id, {
                          add_tokens: opt.amount,
                          unlimited_platform_tokens: false,
                        })
                      }
                    >
                      {opt.label}
                    </Button>
                  ))}
                </div>
              </div>

              <div className="space-y-1.5">
                <label className="font-medium">Or Set Exact Token Limit</label>
                <div className="flex gap-2">
                  <Input
                    type="number"
                    min={0}
                    step={10000}
                    value={customQuotaInput}
                    onChange={(e) => setCustomQuotaInput(e.target.value)}
                    placeholder="e.g. 250000"
                  />
                  <Button
                    size="sm"
                    disabled={quotaBusy || Number(customQuotaInput) < 0 || customQuotaInput.trim() === ""}
                    onClick={() =>
                      updateUserTokenQuota(quotaModalUser.id, {
                        platform_token_quota: Math.floor(Number(customQuotaInput)),
                        unlimited_platform_tokens: false,
                      })
                    }
                  >
                    Set Limit
                  </Button>
                </div>
              </div>

              <div className="pt-2 border-t border-border flex items-center justify-between gap-2">
                <span className="text-muted-foreground">Paid / VIP Unlimited Access</span>
                <Button
                  size="sm"
                  variant={quotaModalUser.unlimited_platform_tokens ? "outline" : "default"}
                  disabled={quotaBusy}
                  onClick={() =>
                    updateUserTokenQuota(quotaModalUser.id, {
                      unlimited_platform_tokens: !quotaModalUser.unlimited_platform_tokens,
                    })
                  }
                >
                  {quotaModalUser.unlimited_platform_tokens ? "Revoke Unlimited" : "Activate Unlimited"}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      {/* RESET USER PASSWORD MODAL */}
      {resetTarget && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setResetTarget(null)}
        >
          <Card className="w-full max-w-md shadow-2xl" onClick={(e) => e.stopPropagation()}>
            <CardHeader className="border-b border-border flex flex-row items-start justify-between">
              <div>
                <CardTitle className="text-base">Reset User Password</CardTitle>
                <CardDescription>
                  {resetTarget.full_name} ({resetTarget.email})
                </CardDescription>
              </div>
              <Button variant="ghost" size="icon-sm" onClick={() => setResetTarget(null)}>
                <X className="w-4 h-4" />
              </Button>
            </CardHeader>
            <CardContent className="py-4 space-y-3 text-xs">
              <p className="text-muted-foreground">
                Existing passwords are protected using one-way <strong>Argon2id</strong> cryptographic hashes and cannot be decrypted. You can securely assign a new password or generate a temporary password below (existing sessions for this user will be revoked).
              </p>
              <div className="space-y-1.5">
                <label className="font-medium">New Password (8+ chars: letters, numbers &amp; special characters)</label>
                <Input
                  type="text"
                  placeholder="e.g. StrongPass!2026 or click Generate Temporary"
                  value={newPasswordInput}
                  onChange={(e) => setNewPasswordInput(e.target.value)}
                />
              </div>
              <div className="flex flex-wrap gap-2">
                <Button
                  size="sm"
                  disabled={
                    resetBusy ||
                    !(
                      newPasswordInput.trim().length >= 8 &&
                      /[A-Za-z]/.test(newPasswordInput) &&
                      /[0-9]/.test(newPasswordInput) &&
                      /[^A-Za-z0-9\s]/.test(newPasswordInput)
                    )
                  }
                  onClick={() => handleResetPassword(false)}
                >
                  Set Custom Password
                </Button>
                <Button size="sm" variant="outline" disabled={resetBusy} onClick={() => handleResetPassword(true)}>
                  Generate Temporary Password
                </Button>
              </div>
              {resetResult && (
                <div className="rounded-lg border border-emerald-500/40 bg-emerald-500/10 p-3 space-y-1.5">
                  <div className="font-semibold text-emerald-600 dark:text-emerald-400">
                    Password updated for {resetResult.email}
                  </div>
                  <div className="flex items-center justify-between gap-2 bg-background/80 rounded px-2.5 py-1.5 font-mono text-xs border border-border">
                    <span>{resetResult.new_password}</span>
                    <Button
                      size="xs"
                      variant="ghost"
                      onClick={() => navigator.clipboard?.writeText(resetResult.new_password)}
                    >
                      <Copy className="w-3 h-3 mr-1" /> Copy
                    </Button>
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {/* COVER LETTER TEXT PREVIEW MODAL */}
      {previewDoc && (
        <div
          className="fixed inset-0 z-[60] bg-black/60 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setPreviewDoc(null)}
        >
          <Card className="w-full max-w-2xl max-h-[80vh] flex flex-col shadow-2xl" onClick={(e) => e.stopPropagation()}>
            <CardHeader className="border-b border-border flex flex-row items-center justify-between">
              <CardTitle className="text-base">{previewDoc.title}</CardTitle>
              <Button variant="ghost" size="icon-sm" onClick={() => setPreviewDoc(null)}>
                <X className="w-4 h-4" />
              </Button>
            </CardHeader>
            <CardContent className="flex-1 overflow-y-auto py-4">
              <pre className="whitespace-pre-wrap font-sans text-xs leading-relaxed text-foreground">
                {previewDoc.text}
              </pre>
            </CardContent>
          </Card>
        </div>
      )}

      {/* VISITOR ACTIVITY MODAL */}
      {visitorModalIP && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setVisitorModalIP(null)}
        >
          <Card
            className="w-full max-w-4xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            <CardHeader className="border-b border-border flex flex-row items-start justify-between">
              <div>
                <CardTitle className="text-base">Visitor Activity — {visitorModalIP}</CardTitle>
                <CardDescription>All pages visited and UI actions recorded for this IP address.</CardDescription>
              </div>
              <Button variant="ghost" size="icon-sm" onClick={() => setVisitorModalIP(null)}>
                <X className="w-4 h-4" />
              </Button>
            </CardHeader>
            <CardContent className="flex-1 overflow-y-auto py-4">
              {visitorEventsLoading ? (
                <div className="py-10 text-center text-sm text-muted-foreground">Loading visitor activity…</div>
              ) : (
                <table className="w-full text-xs">
                  <thead>
                    <tr className="border-b border-border text-left text-muted-foreground">
                      <th className="py-2 pr-3 font-medium">Time</th>
                      <th className="py-2 pr-3 font-medium">Account</th>
                      <th className="py-2 pr-3 font-medium">Type</th>
                      <th className="py-2 pr-3 font-medium">Page</th>
                      <th className="py-2 font-medium">Action</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-border/60">
                    {visitorEvents.map((ev) => (
                      <tr key={ev.id}>
                        <td className="py-2 pr-3 text-muted-foreground whitespace-nowrap">
                          {new Date(ev.created_at).toLocaleString()}
                        </td>
                        <td className="py-2 pr-3 text-muted-foreground">{ev.user_email || "Anonymous"}</td>
                        <td className="py-2 pr-3">
                          <Badge variant="outline" className="text-[10px]">{ev.event_type}</Badge>
                        </td>
                        <td className="py-2 pr-3 font-mono text-[11px]">{ev.path}</td>
                        <td className="py-2">{ev.action}</td>
                      </tr>
                    ))}
                    {visitorEvents.length === 0 && (
                      <tr>
                        <td colSpan={5} className="py-6 text-center text-muted-foreground">
                          No detailed events logged for this IP yet.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              )}
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
