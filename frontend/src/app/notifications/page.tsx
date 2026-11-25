"use client";

import React, { useEffect, useState } from "react";
import { BellRing, Check, Mail, Plus, RefreshCw } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function NotificationsPage() {
  const [items, setItems] = useState<any[]>([]);
  const [channels, setChannels] = useState<any[]>([]);
  const [chName, setChName] = useState("");
  const [chType, setChType] = useState("webhook");
  const [chTarget, setChTarget] = useState("");
  const [emailSubj, setEmailSubj] = useState("Interview Invitation — Senior Cloud Security Engineer");
  const [emailBody, setEmailBody] = useState("Hi Alex, we were impressed by your AWS & Kubernetes experience and would like to invite you to a technical interview next week.");
  const [emailResult, setEmailResult] = useState<any>(null);
  const [msg, setMsg] = useState("");

  const load = async () => {
    const [n, c] = await Promise.all([
      apiFetch<{ notifications: any[] }>("/api/notifications").catch(() => ({ notifications: [] })),
      apiFetch<{ channels: any[] }>("/api/notifications/channels").catch(() => ({ channels: [] })),
    ]);
    setItems(n.notifications || []);
    setChannels(c.channels || []);
  };

  useEffect(() => {
    load();
  }, []);

  const markRead = async (id: string) => {
    await apiFetch(`/api/notifications/${id}/read`, { method: "POST" });
    await load();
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
      setMsg("Notification channel saved with encrypted configuration.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const classifyEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await apiFetch("/api/notifications/classify-email", {
      method: "POST",
      body: JSON.stringify({ subject: emailSubj, body: emailBody }),
    });
    setEmailResult(res);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <BellRing className="w-5 h-5" /> Notifications &amp; Recruiter Email Triage
          </h1>
          <p className="text-sm text-muted-foreground">
            Manage real-time recruitment alerts, outbound delivery channels (Webhook, Telegram, SMTP, Gmail), and recruiter email classification.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        {/* Inbox */}
        <div className="lg:col-span-2 card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Notification Inbox ({items.length})</h2>
          {items.length === 0 ? (
            <div className="text-xs text-muted-foreground py-8 text-center">No notifications recorded yet.</div>
          ) : (
            <div className="space-y-2 max-h-[520px] overflow-y-auto">
              {items.map((n) => (
                <div key={n.id} className={`p-3 rounded-lg border border-border flex items-start justify-between gap-3 text-xs ${n.is_read ? "opacity-65" : "bg-muted/40"}`}>
                  <div className="space-y-1">
                    <div className="font-semibold flex items-center gap-2">
                      {n.title}
                      <span className={`badge ${statusColor(n.severity)}`}>{n.event_type}</span>
                    </div>
                    <div className="text-muted-foreground">{n.body}</div>
                    <div className="text-[10px] text-muted-foreground">{formatDateTime(n.created_at)}</div>
                  </div>
                  {!n.is_read && (
                    <Button variant="outline" size="sm" onClick={() => markRead(n.id)}>
                      <Check className="w-3.5 h-3.5 mr-1" /> Read
                    </Button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Channels + Email Triage */}
        <div className="space-y-4">
          <div className="card p-4 space-y-3">
            <h2 className="font-semibold text-sm flex items-center gap-1.5"><Plus className="w-4 h-4" /> Delivery Channels ({channels.length})</h2>
            <form onSubmit={saveChannel} className="space-y-2 text-xs">
              <Input value={chName} onChange={(e) => setChName(e.target.value)} placeholder="Channel Name" required />
              <select className="input-field text-xs" value={chType} onChange={(e) => setChType(e.target.value)}>
                <option value="webhook">Webhook (SSRF-Guarded)</option>
                <option value="telegram">Telegram Bot</option>
                <option value="smtp">SMTP Email</option>
                <option value="gmail">Gmail Integration</option>
              </select>
              <Input className="font-mono text-xs" value={chTarget} onChange={(e) => setChTarget(e.target.value)} placeholder="Webhook URL / Chat ID / SMTP Host" required />
              <Button type="submit" size="sm" className="w-full">Save Channel</Button>
            </form>
            <div className="space-y-1.5 pt-2 text-xs">
              {channels.map((c) => (
                <div key={c.id} className="p-2 rounded bg-muted flex items-center justify-between">
                  <span>{c.name} ({c.channel_type})</span>
                  <Badge variant="secondary" className="text-[10px]">{c.is_enabled ? "Active" : "Off"}</Badge>
                </div>
              ))}
            </div>
          </div>

          <div className="card p-4 space-y-3">
            <h2 className="font-semibold text-sm flex items-center gap-1.5"><Mail className="w-4 h-4" /> Recruiter Email Classifier</h2>
            <form onSubmit={classifyEmail} className="space-y-2 text-xs">
              <Input value={emailSubj} onChange={(e) => setEmailSubj(e.target.value)} placeholder="Email subject" />
              <Textarea value={emailBody} onChange={(e) => setEmailBody(e.target.value)} className="text-xs min-h-[84px]" />
              <Button type="submit" variant="outline" size="sm" className="w-full">Classify with recruiter-email-triage skill</Button>
            </form>
            {emailResult && (
              <div className="p-2.5 rounded bg-muted text-xs font-mono">
                Classification: <strong>{emailResult.classification}</strong> · auto_replied={String(emailResult.auto_replied)}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
