"use client";

import React, { useEffect, useState } from "react";
import {
  Bell,
  CheckCircle2,
  Database,
  Eye,
  EyeOff,
  Gauge,
  KeyRound,
  Mail,
  Rocket,
  Shield,
  ShieldCheck,
  Sparkles,
  Terminal,
  UserPlus,
  Users,
} from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import {
  MessageScroller,
  MessageScrollerContent,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller";
import { apiFetch, formatDateTime, logStreamURL, statusColor } from "@/lib/api";

const EGRESS_PROFILES = [
  { id: "off", label: "Off", desc: "Unlimited (trusted local tests only)" },
  { id: "quiet", label: "Quiet", desc: "2 req/s · 1/host · gentle politeness" },
  { id: "balanced", label: "Balanced", desc: "5 req/s · 2/host · default recommended" },
  { id: "aggressive", label: "Aggressive", desc: "20 req/s · 4/host · high-throughput discovery" },
];

export default function SettingsPage() {
  const [settingsData, setSettingsData] = useState<any>(null);
  const [users, setUsers] = useState<any[]>([]);
  const [channels, setChannels] = useState<any[]>([]);
  const [audits, setAudits] = useState<any[]>([]);
  const [egress, setEgress] = useState<any>(null);
  const [logs, setLogs] = useState<any[]>([]);
  const [logConnected, setLogConnected] = useState(false);
  const [msg, setMsg] = useState("");

  // Automation, Gmail Auto-OTP & Public Registration Preferences
  const [isAdmin, setIsAdmin] = useState(false);
  const [allowRegistration, setAllowRegistration] = useState(false);
  const [approvalMode, setApprovalMode] = useState<"manual_review" | "auto_consent_all">("manual_review");
  const [gmailEnabled, setGmailEnabled] = useState(false);
  const [gmailEmail, setGmailEmail] = useState("");
  const [gmailAppPassword, setGmailAppPassword] = useState("");
  const [gmailPassConfigured, setGmailPassConfigured] = useState(false);
  const [savingPrefs, setSavingPrefs] = useState(false);
  const [testingGmail, setTestingGmail] = useState(false);
  const [scanningFollowups, setScanningFollowups] = useState(false);
  const [gmailTest, setGmailTest] = useState<{ ok: boolean; message: string } | null>(null);

  // Account self-service password change (for Super Admin, Admin & all users)
  const [curPass, setCurPass] = useState("");
  const [newPass, setNewPass] = useState("");
  const [confirmPass, setConfirmPass] = useState("");
  const [showPassFields, setShowPassFields] = useState(false);
  const [changingPass, setChangingPass] = useState(false);
  const [passMsg, setPassMsg] = useState<{ ok: boolean; text: string } | null>(null);

  // New user form
  const [uEmail, setUEmail] = useState("");
  const [uName, setUName] = useState("");
  const [uPass, setUPass] = useState("");
  const [uRole, setURole] = useState("operator");

  // Notification channel form
  const [chName, setChName] = useState("");
  const [chType, setChType] = useState("webhook");
  const [chTarget, setChTarget] = useState("");

  const load = async () => {
    const [st, prefs, us, ch, au, eg, lg] = await Promise.all([
      apiFetch("/api/settings").catch(() => null),
      apiFetch<any>("/api/settings/preferences").catch(() => null),
      apiFetch<{ users: any[] }>("/api/users").catch(() => ({ users: [] })),
      apiFetch<{ channels: any[] }>("/api/notifications/channels").catch(() => ({ channels: [] })),
      apiFetch<{ audit_logs: any[] }>("/api/audit-logs").catch(() => ({ audit_logs: [] })),
      apiFetch("/api/egress/profile").catch(() => null),
      apiFetch<{ logs: any[] }>("/api/logs").catch(() => ({ logs: [] })),
    ]);
    setSettingsData(st);
    if (prefs) {
      setIsAdmin(Boolean(prefs.is_admin));
      setAllowRegistration(Boolean(prefs.allow_registration));
      setApprovalMode(prefs.approval_mode === "auto_consent_all" ? "auto_consent_all" : "manual_review");
      setGmailEnabled(Boolean(prefs.gmail_otp_enabled));
      setGmailEmail(prefs.gmail_otp_email || "");
      setGmailPassConfigured(Boolean(prefs.gmail_otp_password_configured));
    }
    setUsers(us.users || []);
    setChannels(ch.channels || []);
    setAudits(au.audit_logs || []);
    setEgress(eg);
    setLogs(lg.logs || []);
  };

  useEffect(() => {
    load();
    const es = new EventSource(logStreamURL());
    es.onopen = () => setLogConnected(true);
    es.onerror = () => setLogConnected(false);
    es.addEventListener("log", (ev: MessageEvent) => {
      try {
        const entry = JSON.parse(ev.data);
        setLogs((prev) => {
          if (prev.some((x) => x.seq === entry.seq)) return prev;
          return [...prev.slice(-199), entry];
        });
      } catch {}
    });
    return () => es.close();
  }, []);

  const savePreferences = async (patch: Record<string, any>, successMessage: string) => {
    setSavingPrefs(true);
    setMsg("");
    try {
      const updated = await apiFetch<any>("/api/settings/preferences", {
        method: "PUT",
        body: JSON.stringify(patch),
      });
      setAllowRegistration(Boolean(updated.allow_registration));
      setApprovalMode(updated.approval_mode === "auto_consent_all" ? "auto_consent_all" : "manual_review");
      setGmailEnabled(Boolean(updated.gmail_otp_enabled));
      setGmailEmail(updated.gmail_otp_email || "");
      setGmailPassConfigured(Boolean(updated.gmail_otp_password_configured));
      if (patch.gmail_otp_app_password || patch.clear_gmail_password) {
        setGmailAppPassword("");
      }
      setMsg(successMessage);
    } catch (err: any) {
      setMsg(`Settings error: ${err.message}`);
    } finally {
      setSavingPrefs(false);
    }
  };

  const handleTestGmail = async () => {
    setTestingGmail(true);
    setGmailTest(null);
    try {
      const res = await apiFetch<{ ok: boolean; message: string }>("/api/settings/gmail/test", {
        method: "POST",
        body: JSON.stringify({
          email: gmailEmail,
          app_password: gmailAppPassword,
        }),
      });
      setGmailTest(res);
    } catch (err: any) {
      setGmailTest({ ok: false, message: err.message || "Gmail connection test failed" });
    } finally {
      setTestingGmail(false);
    }
  };

  const handleScanFollowUps = async () => {
    setScanningFollowups(true);
    setGmailTest(null);
    try {
      const res = await apiFetch<{ ok: boolean; processed: number; message: string }>("/api/settings/gmail/process-followups", {
        method: "POST",
      });
      setGmailTest({ ok: true, message: res.message });
    } catch (err: any) {
      setGmailTest({ ok: false, message: err.message || "Follow-up scan failed" });
    } finally {
      setScanningFollowups(false);
    }
  };

  const switchEgressProfile = async (profile: string) => {
    setMsg("");
    try {
      const updated = await apiFetch("/api/egress/profile", {
        method: "PUT",
        body: JSON.stringify({ profile }),
      });
      setEgress(updated);
      setMsg(`Outbound portal egress governor switched to "${profile}" at runtime.`);
    } catch (err: any) {
      setMsg(`Egress update error: ${err.message}`);
    }
  };

  const createUser = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/users", {
        method: "POST",
        body: JSON.stringify({ email: uEmail, full_name: uName, password: uPass, role: uRole }),
      });
      setUEmail("");
      setUName("");
      setUPass("");
      setMsg("User account created.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const saveChannel = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      const cfg = chType === "webhook" ? { url: chTarget } : chType === "telegram" ? { chat_id: chTarget } : { host: chTarget };
      await apiFetch("/api/notifications/channels", {
        method: "POST",
        body: JSON.stringify({ name: chName, channel_type: chType, config: cfg, is_enabled: true }),
      });
      setChName("");
      setChTarget("");
      setMsg("Notification channel saved.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const triggerBackup = async () => {
    try {
      const res = await apiFetch<any>("/api/system/backup", { method: "POST" });
      setMsg(`Encrypted backup snapshot created: ${res.backup_file}`);
      await load();
    } catch (err: any) {
      setMsg(`Backup error: ${err.message}`);
    }
  };

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setPassMsg(null);
    if (!newPass.trim() && !confirmPass.trim()) {
      setPassMsg({ ok: true, text: "No new password entered — your current password is kept unchanged." });
      return;
    }
    if (!curPass) {
      setPassMsg({ ok: false, text: "Please enter your current password." });
      return;
    }
    if (newPass !== confirmPass) {
      setPassMsg({ ok: false, text: "New password and confirmation do not match." });
      return;
    }
    setChangingPass(true);
    try {
      const res = await apiFetch<{ ok: boolean; changed: boolean; message: string }>("/api/auth/change-password", {
        method: "POST",
        body: JSON.stringify({
          current_password: curPass,
          new_password: newPass,
          confirm_password: confirmPass,
        }),
      });
      setCurPass("");
      setNewPass("");
      setConfirmPass("");
      setPassMsg({ ok: true, text: res.message || "Password updated successfully." });
    } catch (err: any) {
      setPassMsg({ ok: false, text: err?.message || "Failed to update password." });
    } finally {
      setChangingPass(false);
    }
  };

  const openOnboardingGuide = () => {
    window.dispatchEvent(new CustomEvent("jobtex:open-onboarding"));
  };

  const activeProfile = egress?.profile?.name || "balanced";

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">System Settings, Auto-OTP & Access Control</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Gmail Auto-OTP verification, application consent mode, self-registration controls, egress pacing, live logs, RBAC accounts, and backups.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={openOnboardingGuide}>
            <Sparkles className="w-4 h-4 text-teal-500" /> Onboarding Guide
          </Button>
          {isAdmin && (
            <button onClick={triggerBackup} className="btn-primary text-xs flex items-center gap-1.5">
              <Database className="w-4 h-4" /> Create Encrypted Backup
            </button>
          )}
        </div>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      {/* 0. Account Security — Change Password (Available to Super Admin & All Users) */}
      <Card className="border-[var(--border)] bg-[var(--surface)]">
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle className="text-base flex items-center gap-2">
                <KeyRound className="w-4 h-4 text-teal-500" /> Account Security — Change Password
              </CardTitle>
              <CardDescription>
                Update your login password at any time, or leave these fields blank to keep your existing password.
              </CardDescription>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setShowPassFields((v) => !v)}
              className="text-xs"
            >
              {showPassFields ? <EyeOff className="w-3.5 h-3.5 mr-1" /> : <Eye className="w-3.5 h-3.5 mr-1" />}
              {showPassFields ? "Hide" : "Show"}
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleChangePassword} className="space-y-3 text-xs">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Current Password</label>
                <Input
                  type={showPassFields ? "text" : "password"}
                  value={curPass}
                  onChange={(e) => setCurPass(e.target.value)}
                  placeholder="Enter current password"
                  autoComplete="current-password"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">New Password</label>
                <Input
                  type={showPassFields ? "text" : "password"}
                  value={newPass}
                  onChange={(e) => setNewPass(e.target.value)}
                  placeholder="Leave blank to keep current password"
                  autoComplete="new-password"
                />
              </div>
              <div className="space-y-1">
                <label className="block font-medium text-[var(--fg-muted)]">Confirm New Password</label>
                <Input
                  type={showPassFields ? "text" : "password"}
                  value={confirmPass}
                  onChange={(e) => setConfirmPass(e.target.value)}
                  placeholder="Re-enter new password"
                  autoComplete="new-password"
                />
              </div>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="text-[11px] text-[var(--fg-muted)]">
                Password requirement: at least 8 characters with letters, numbers, and a special character (e.g. <code>@</code>, <code>#</code>, <code>$</code>, <code>!</code>).
              </p>
              <Button type="submit" size="sm" disabled={changingPass}>
                {changingPass ? "Updating..." : "Update Password"}
              </Button>
            </div>
            {passMsg && (
              <div
                className={`p-2.5 rounded-md border text-xs ${
                  passMsg.ok
                    ? "bg-emerald-500/10 border-emerald-500/30 text-emerald-700 dark:text-emerald-300"
                    : "bg-rose-500/10 border-rose-500/30 text-rose-700 dark:text-rose-300"
                }`}
              >
                {passMsg.text}
              </div>
            )}
          </form>
        </CardContent>
      </Card>

      {/* 1. Gmail Account Auto-OTP Verification */}
      <Card className="border-[var(--border)] bg-[var(--surface)]">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle className="flex items-center gap-2 text-base">
                <Mail className="w-4 h-4 text-teal-500" /> Gmail Auto-OTP Verification (TLS IMAP)
              </CardTitle>
              <CardDescription>
                Connect your Gmail account with a Google App Password so employer verification OTP codes (Greenhouse 8-char codes, 6-digit security codes) are read over TLS 1.2+ IMAP and submitted automatically — cutting human-in-the-loop friction.
              </CardDescription>
            </div>
            <div className="flex items-center gap-2.5">
              <Badge variant="secondary" className={gmailEnabled && gmailPassConfigured ? "bg-emerald-500/15 text-emerald-500" : ""}>
                {gmailEnabled && gmailPassConfigured ? "Auto-OTP Active (Vault-Encrypted)" : "Manual OTP Mode"}
              </Badge>
              <Switch
                checked={gmailEnabled}
                onCheckedChange={(checked) => {
                  setGmailEnabled(checked);
                  savePreferences(
                    { gmail_otp_enabled: checked },
                    checked ? "Gmail Auto-OTP enabled." : "Gmail Auto-OTP paused — using manual /approvals OTP."
                  );
                }}
              />
            </div>
          </div>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div className="space-y-1">
              <label className="text-xs font-medium">Gmail Address</label>
              <Input
                type="email"
                value={gmailEmail}
                onChange={(e) => setGmailEmail(e.target.value)}
                placeholder="yourname@gmail.com"
              />
            </div>
            <div className="space-y-1">
              <label className="text-xs font-medium flex items-center justify-between">
                <span>Google 16-Character App Password</span>
                {gmailPassConfigured && (
                  <span className="text-[11px] text-emerald-500 flex items-center gap-1">
                    <CheckCircle2 className="w-3 h-3" /> AES-256-GCM Encrypted
                  </span>
                )}
              </label>
              <Input
                type="password"
                value={gmailAppPassword}
                onChange={(e) => setGmailAppPassword(e.target.value)}
                placeholder={gmailPassConfigured ? "Saved in Vault (paste new password to replace)" : "abcd efgh ijkl mnop"}
              />
            </div>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
            <p className="text-xs text-[var(--fg-muted)]">
              Enable 2-Step Verification on Google, then generate an App Password at{" "}
              <span className="font-mono text-[var(--fg)]">myaccount.google.com/apppasswords</span>. Stored encrypted in Jobtex Vault and never displayed again.
            </p>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingGmail || (!gmailEmail && !gmailPassConfigured)}
                onClick={handleTestGmail}
              >
                {testingGmail ? "Testing IMAP…" : "Test Connection"}
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={scanningFollowups || !gmailPassConfigured}
                onClick={handleScanFollowUps}
              >
                {scanningFollowups ? "Scanning Emails…" : "Process Follow-Up Links Now"}
              </Button>
              <Button
                type="button"
                size="sm"
                disabled={savingPrefs}
                className="bg-teal-600 hover:bg-teal-700 text-white"
                onClick={() =>
                  savePreferences(
                    {
                      gmail_otp_enabled: gmailAppPassword.trim() ? true : gmailEnabled,
                      gmail_otp_email: gmailEmail,
                      ...(gmailAppPassword.trim() ? { gmail_otp_app_password: gmailAppPassword.trim() } : {}),
                    },
                    "Gmail Auto-OTP settings encrypted, saved, and activated."
                  )
                }
              >
                {savingPrefs ? "Saving…" : "Save Gmail Settings"}
              </Button>
            </div>
          </div>
          {gmailTest && (
            <Alert variant={gmailTest.ok ? "default" : "destructive"} className={gmailTest.ok ? "border-emerald-500/40 bg-emerald-500/10" : ""}>
              <AlertTitle>{gmailTest.ok ? "Gmail IMAP Connected" : "Connection Check Failed"}</AlertTitle>
              <AlertDescription>{gmailTest.message}</AlertDescription>
            </Alert>
          )}
        </CardContent>
      </Card>

      {/* 2. Approval / Consent Mode + 3. Public Registration Access (Admin Only) */}
      <div className={`grid grid-cols-1 ${isAdmin ? "lg:grid-cols-3" : ""} gap-4`}>
        <Card className={`${isAdmin ? "lg:col-span-2" : ""} border-[var(--border)] bg-[var(--surface)]`}>
          <CardHeader>
            <div className="flex items-center justify-between gap-2">
              <div>
                <CardTitle className="flex items-center gap-2 text-base">
                  <ShieldCheck className="w-4 h-4 text-teal-500" /> Application Approval &amp; Consent Policy
                </CardTitle>
                <CardDescription>
                  Choose whether agents pause for your manual approval before submitting, or automatically consent to standard GDPR/application declarations and submit end-to-end.
                </CardDescription>
              </div>
              <Badge variant="secondary" className="uppercase text-[10px]">
                {approvalMode === "auto_consent_all" ? "Auto-Consent Active" : "Manual Review"}
              </Badge>
            </div>
          </CardHeader>
          <CardContent className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <button
              type="button"
              disabled={savingPrefs}
              onClick={() =>
                savePreferences(
                  { approval_mode: "manual_review" },
                  "Approval policy switched to Manual Review — you will approve before submitting."
                )
              }
              className={`rounded-xl border p-3.5 text-left transition ${
                approvalMode === "manual_review"
                  ? "border-teal-500 bg-teal-500/10"
                  : "border-[var(--border)] bg-[var(--surface-muted)] hover:border-teal-500/50"
              }`}
            >
              <div className="flex items-center justify-between text-xs font-semibold">
                <span className="flex items-center gap-1.5">
                  <ShieldCheck className="w-4 h-4 text-teal-500" /> Approve Before Submitting
                </span>
                {approvalMode === "manual_review" && <Badge variant="secondary">Active</Badge>}
              </div>
              <p className="text-[11px] text-[var(--fg-muted)] mt-1.5">
                Fills forms, uploads your dynamic CV &amp; cover letter, and pauses in <strong>Approvals</strong> so you can review and approve legal declarations before submission.
              </p>
            </button>

            <button
              type="button"
              disabled={savingPrefs}
              onClick={() =>
                savePreferences(
                  { approval_mode: "auto_consent_all" },
                  "Approval policy switched to Auto-Consent Everything — standard declarations auto-submit (CAPTCHAs still pause safely)."
                )
              }
              className={`rounded-xl border p-3.5 text-left transition ${
                approvalMode === "auto_consent_all"
                  ? "border-emerald-500 bg-emerald-500/10"
                  : "border-[var(--border)] bg-[var(--surface-muted)] hover:border-emerald-500/50"
              }`}
            >
              <div className="flex items-center justify-between text-xs font-semibold">
                <span className="flex items-center gap-1.5">
                  <Rocket className="w-4 h-4 text-emerald-500" /> Auto-Approve &amp; Consent All
                </span>
                {approvalMode === "auto_consent_all" && <Badge variant="secondary">Active</Badge>}
              </div>
              <p className="text-[11px] text-[var(--fg-muted)] mt-1.5">
                Automatically consents to privacy/GDPR/application declarations and submits immediately. Interactive CAPTCHAs and login walls always still pause cleanly for human assistance.
              </p>
            </button>
          </CardContent>
        </Card>

        {/* Public Self-Registration Toggle (Strictly Admin / Super Admin Only) */}
        {isAdmin && (
        <Card className="border-[var(--border)] bg-[var(--surface)]">
          <CardHeader>
            <div className="flex items-center justify-between gap-2">
              <CardTitle className="flex items-center gap-2 text-base">
                <UserPlus className="w-4 h-4 text-teal-500" /> Allow Registration
              </CardTitle>
              <Badge
                variant="secondary"
                className={allowRegistration ? "bg-emerald-500/15 text-emerald-500" : "bg-amber-500/15 text-amber-500"}
              >
                {allowRegistration ? "Open (/register)" : "Off (Default)"}
              </Badge>
            </div>
            <CardDescription>
              Controls whether visitors see a <strong>Register</strong> link on the login page and can create new accounts with first-time onboarding.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex items-center justify-between rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] p-3">
              <div>
                <div className="text-xs font-semibold">Allow Public Self-Registration</div>
                <div className="text-[11px] text-[var(--fg-muted)]">
                  {allowRegistration
                    ? "Users can click Register on /login and complete onboarding."
                    : "Disabled by default — only admins can provision accounts."}
                </div>
              </div>
              <Switch
                checked={allowRegistration}
                disabled={!isAdmin || savingPrefs}
                onCheckedChange={(checked) =>
                  savePreferences(
                    { allow_registration: checked },
                    checked
                      ? "Public registration enabled — the Register link is now live on /login."
                      : "Public registration turned OFF — /register is now locked."
                  )
                }
              />
            </div>
            {!isAdmin && (
              <p className="text-[11px] text-[var(--fg-muted)]">Only administrator accounts can modify registration access.</p>
            )}
          </CardContent>
        </Card>
        )}
      </div>

      {/* Outbound Egress Politeness Governor (Admin Only) */}
      {isAdmin && (
      <div className="card p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="font-semibold text-sm flex items-center gap-1.5">
            <Gauge className="w-4 h-4 text-teal-500" /> Outbound Egress & Portal Politeness Governor
          </h2>
          <Badge variant="secondary" className="uppercase text-[10px]">
            Active: {activeProfile}
          </Badge>
        </div>
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-2.5 text-xs">
          {EGRESS_PROFILES.map((p) => {
            const selected = activeProfile === p.id;
            return (
              <button
                key={p.id}
                type="button"
                onClick={() => switchEgressProfile(p.id)}
                className={`p-3 rounded-lg border text-left transition ${
                  selected
                    ? "border-teal-500 bg-teal-500/15"
                    : "border-[var(--border)] bg-[var(--surface-muted)] hover:border-teal-500/50"
                }`}
              >
                <div className="font-semibold flex items-center justify-between">
                  {p.label}
                  {selected && <span className="text-[10px] text-teal-400 uppercase">Active</span>}
                </div>
                <div className="text-[11px] text-[var(--fg-muted)] mt-0.5">{p.desc}</div>
              </button>
            );
          })}
        </div>
        {Array.isArray(egress?.host_stats) && egress.host_stats.length > 0 && (
          <div className="text-xs pt-2">
            <div className="text-[10px] uppercase font-semibold text-[var(--fg-muted)] mb-1">Per-Host Pacing Telemetry</div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-2">
              {egress.host_stats.map((h: any) => (
                <div key={h.host} className="p-2 rounded bg-[var(--surface-muted)] font-mono text-[11px]">
                  <div className="font-semibold truncate">{h.host}</div>
                  <div className="text-[var(--fg-muted)]">
                    sent={h.requests_sent} · 429/503={h.rate_limited} · retries={h.retries} · peak={h.peak_in_flight}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
      )}

      {/* Live Backend Log Stream (SSE — Admin Only) */}
      {isAdmin && (
      <div className="card p-4 space-y-2.5">
        <div className="flex items-center justify-between">
          <h2 className="font-semibold text-sm flex items-center gap-1.5">
            <Terminal className="w-4 h-4 text-emerald-500" /> Live Backend Log Stream (SSE)
          </h2>
          <span className={`badge ${statusColor(logConnected ? "active" : "warning")}`}>
            {logConnected ? "SSE Connected" : "Reconnecting…"}
          </span>
        </div>
        <div className="h-52 rounded-lg bg-slate-950 text-slate-200 p-3 font-mono text-[11px] overflow-hidden">
          <MessageScrollerProvider>
            <MessageScroller className="h-full">
              <MessageScrollerViewport className="h-full">
                <MessageScrollerContent className="gap-1">
                  {logs.length === 0 ? (
                    <div className="text-slate-400">Awaiting backend log lines…</div>
                  ) : (
                    logs.map((entry) => (
                      <div key={entry.seq} className="leading-relaxed break-all">
                        <span className="text-slate-500 mr-2">{entry.timestamp?.slice(11, 19)}</span>
                        <span className={entry.level === "error" ? "text-rose-400" : entry.level === "warn" ? "text-amber-400" : "text-teal-300"}>
                          {entry.line || entry.message}
                        </span>
                      </div>
                    ))
                  )}
                </MessageScrollerContent>
              </MessageScrollerViewport>
            </MessageScroller>
          </MessageScrollerProvider>
        </div>
      </div>
      )}

      <div className={`grid grid-cols-1 ${isAdmin ? "lg:grid-cols-2" : ""} gap-4`}>
        {/* Users & RBAC (Admin Only) */}
        {isAdmin && (
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><Users className="w-4 h-4 text-teal-500" /> User Accounts & RBAC ({users.length})</h2>
          <form onSubmit={createUser} className="grid grid-cols-2 gap-2 text-xs">
            <input className="input-field" value={uName} onChange={(e) => setUName(e.target.value)} placeholder="Full Name" required />
            <input className="input-field" type="email" value={uEmail} onChange={(e) => setUEmail(e.target.value)} placeholder="Email" required />
            <input className="input-field" type="password" value={uPass} onChange={(e) => setUPass(e.target.value)} placeholder="Password (min 8)" minLength={8} required />
            <select className="input-field" value={uRole} onChange={(e) => setURole(e.target.value)}>
              <option value="operator">Operator</option>
              <option value="admin">Admin</option>
              <option value="viewer">Viewer</option>
            </select>
            <button type="submit" className="btn-primary col-span-2">Provision User</button>
          </form>
          <div className="space-y-1.5 pt-2 text-xs">
            {users.map((u) => (
              <div key={u.id} className="p-2 rounded bg-[var(--surface-muted)] flex items-center justify-between">
                <span>{u.full_name} ({u.email})</span>
                <span className="badge bg-teal-500/15 text-teal-400">{u.role}</span>
              </div>
            ))}
          </div>
        </div>
        )}

        {/* Notifications */}
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><Bell className="w-4 h-4 text-amber-500" /> Notification Channels ({channels.length})</h2>
          <form onSubmit={saveChannel} className="grid grid-cols-2 gap-2 text-xs">
            <input className="input-field" value={chName} onChange={(e) => setChName(e.target.value)} placeholder="Channel Name" required />
            <select className="input-field" value={chType} onChange={(e) => setChType(e.target.value)}>
              <option value="webhook">Webhook (SSRF-Guarded)</option>
              <option value="telegram">Telegram Bot</option>
              <option value="smtp">SMTP Email</option>
              <option value="gmail">Gmail Integration</option>
            </select>
            <input className="input-field col-span-2 font-mono" value={chTarget} onChange={(e) => setChTarget(e.target.value)} placeholder="Webhook URL / Chat ID / SMTP Host" required />
            <button type="submit" className="btn-secondary col-span-2">Save Notification Channel</button>
          </form>
          <div className="space-y-1.5 pt-2 text-xs">
            {channels.map((c) => (
              <div key={c.id} className="p-2 rounded bg-[var(--surface-muted)] flex items-center justify-between">
                <span>{c.name} ({c.channel_type})</span>
                <span className={`badge ${statusColor(c.is_enabled ? "active" : "disabled")}`}>{c.is_enabled ? "Active" : "Disabled"}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Security Runtime Snapshot + Audit Log */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-2">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><Shield className="w-4 h-4 text-emerald-500" /> Redacted Runtime Security Configuration</h2>
          <pre className="p-3 rounded bg-[var(--surface-muted)] text-[11px] overflow-auto max-h-72">
            {JSON.stringify(settingsData?.runtime || {}, null, 2)}
          </pre>
        </div>

        <div className="card p-4 space-y-2">
          <h2 className="font-semibold text-sm">Immutable Security Audit Logs ({audits.length})</h2>
          <div className="space-y-1.5 max-h-72 overflow-y-auto text-xs font-mono">
            {audits.map((a) => (
              <div key={a.id} className="p-2 rounded bg-[var(--surface-muted)]">
                <div className="flex justify-between">
                  <strong>{a.action}</strong>
                  <span className={`badge ${statusColor(a.outcome === "success" ? "active" : "error")}`}>{a.outcome}</span>
                </div>
                <div className="text-[11px] text-[var(--fg-muted)]">{a.actor} · {a.ip_address} · {formatDateTime(a.created_at)}</div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
