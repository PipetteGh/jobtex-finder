"use client";

import React, { useEffect, useState } from "react";
import { Bell, Database, Shield, Users } from "lucide-react";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function SettingsPage() {
  const [settingsData, setSettingsData] = useState<any>(null);
  const [users, setUsers] = useState<any[]>([]);
  const [channels, setChannels] = useState<any[]>([]);
  const [audits, setAudits] = useState<any[]>([]);
  const [msg, setMsg] = useState("");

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
    const [st, us, ch, au] = await Promise.all([
      apiFetch("/api/settings").catch(() => null),
      apiFetch<{ users: any[] }>("/api/users").catch(() => ({ users: [] })),
      apiFetch<{ channels: any[] }>("/api/notifications/channels").catch(() => ({ channels: [] })),
      apiFetch<{ audit_logs: any[] }>("/api/audit-logs").catch(() => ({ audit_logs: [] })),
    ]);
    setSettingsData(st);
    setUsers(us.users || []);
    setChannels(ch.channels || []);
    setAudits(au.audit_logs || []);
  };

  useEffect(() => {
    load();
  }, []);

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

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">System Settings, Security & Backups</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            RBAC user management, encrypted notification channels, runtime security snapshot, encrypted backups, and immutable audit logs.
          </p>
        </div>
        <button onClick={triggerBackup} className="btn-primary text-xs flex items-center gap-1.5">
          <Database className="w-4 h-4" /> Create Encrypted Backup
        </button>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {/* Users & RBAC */}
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
