"use client";

import React, { useEffect, useState } from "react";
import { Bell, Database, Gauge, Shield, Terminal, Users } from "lucide-react";
import { Badge } from "@/components/ui/badge";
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
    const [st, us, ch, au, eg, lg] = await Promise.all([
      apiFetch("/api/settings").catch(() => null),
      apiFetch<{ users: any[] }>("/api/users").catch(() => ({ users: [] })),
      apiFetch<{ channels: any[] }>("/api/notifications/channels").catch(() => ({ channels: [] })),
      apiFetch<{ audit_logs: any[] }>("/api/audit-logs").catch(() => ({ audit_logs: [] })),
      apiFetch("/api/egress/profile").catch(() => null),
      apiFetch<{ logs: any[] }>("/api/logs").catch(() => ({ logs: [] })),
    ]);
    setSettingsData(st);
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

  const activeProfile = egress?.profile?.name || "balanced";

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">System Settings, Egress Governor & Live Logs</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Runtime portal politeness pacing, live backend SSE log stream, RBAC accounts, encrypted notifications, backups, and audit logs.
          </p>
        </div>
        <button onClick={triggerBackup} className="btn-primary text-xs flex items-center gap-1.5">
          <Database className="w-4 h-4" /> Create Encrypted Backup
        </button>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      {/* Outbound Egress Politeness Governor */}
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

      {/* Live Backend Log Stream (SSE) */}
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
