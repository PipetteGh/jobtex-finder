"use client";

import React, { useEffect, useState } from "react";
import { Camera, MonitorPlay, Play } from "lucide-react";
import { apiFetch, downloadDocumentURL, formatDateTime, statusColor } from "@/lib/api";

export default function BrowserSessionsPage() {
  const [sessions, setSessions] = useState<any[]>([]);
  const [actions, setActions] = useState<any[]>([]);
  const [portalName, setPortalName] = useState("Local Mock Employer");
  const [url, setUrl] = useState("http://127.0.0.1:9388/mock-employer");
  const [previewShot, setPreviewShot] = useState("");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const [s, a] = await Promise.all([
      apiFetch<{ sessions: any[] }>("/api/browser/sessions").catch(() => ({ sessions: [] })),
      apiFetch<{ actions: any[] }>("/api/browser/actions").catch(() => ({ actions: [] })),
    ]);
    setSessions(s.sessions || []);
    setActions(a.actions || []);
  };

  useEffect(() => {
    load();
  }, []);

  const startSession = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      const res = await apiFetch<any>("/api/browser/sessions", {
        method: "POST",
        body: JSON.stringify({ portal_name: portalName, url }),
      });
      if (res.browser_result?.screenshot_path) setPreviewShot(res.browser_result.screenshot_path);
      setMsg(res.browser_error ? `Session recorded (browser warning: ${res.browser_error})` : "Interactive Playwright session launched.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const captureSession = async (id: string) => {
    try {
      const res = await apiFetch<any>(`/api/browser/sessions/${id}/capture`, { method: "POST" });
      if (res.screenshot_path) setPreviewShot(res.screenshot_path);
      setMsg("Authenticated browser storage state encrypted & persisted.");
      await load();
    } catch (err: any) {
      setMsg(`Capture error: ${err.message}`);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Playwright Browser Sessions & Audit Viewer</h1>
        <p className="text-sm text-[var(--fg-muted)]">
          Authenticate manually into job portals, securely encrypt browser storage states, and audit every Playwright automation action & screenshot.
        </p>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      <form onSubmit={startSession} className="card p-4 grid grid-cols-1 md:grid-cols-4 gap-3 items-end">
        <input className="input-field text-xs" value={portalName} onChange={(e) => setPortalName(e.target.value)} placeholder="Portal Name (e.g. LinkedIn)" required />
        <input className="input-field text-xs font-mono md:col-span-2" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://www.linkedin.com/login" required />
        <button type="submit" className="btn-primary text-xs flex items-center justify-center gap-1.5"><Play className="w-3.5 h-3.5" /> Launch Session</button>
      </form>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><MonitorPlay className="w-4 h-4 text-teal-500" /> Persistent Browser Sessions ({sessions.length})</h2>
          {sessions.length === 0 ? (
            <div className="text-xs text-[var(--fg-muted)] py-6 text-center">No persistent sessions created yet.</div>
          ) : (
            sessions.map((s) => (
              <div key={s.id} className="p-3 rounded-lg bg-[var(--surface-muted)] flex items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold">{s.portal_name} <span className={`badge ml-1 ${statusColor(s.auth_status)}`}>{s.auth_status}</span></div>
                  <div className="text-[11px] font-mono text-[var(--fg-muted)]">{s.domain} · Last used: {formatDateTime(s.last_used_at)}</div>
                </div>
                <div className="flex gap-1.5">
                  <button onClick={() => captureSession(s.id)} className="btn-secondary !px-2 !py-1 text-xs flex items-center gap-1"><Camera className="w-3 h-3" /> Save State</button>
                  {s.last_screenshot && <button onClick={() => setPreviewShot(s.last_screenshot)} className="btn-secondary !px-2 !py-1 text-xs">Preview</button>}
                </div>
              </div>
            ))
          )}

          {previewShot && (
            <div className="pt-2">
              <div className="text-xs font-semibold mb-1.5">Live Screenshot Capture</div>
              <img src={downloadDocumentURL(previewShot)} alt="Browser capture" className="w-full rounded-lg border border-[var(--border)]" />
            </div>
          )}
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Browser Action Audit Trail ({actions.length})</h2>
          <div className="space-y-2 max-h-[500px] overflow-y-auto text-xs">
            {actions.length === 0 ? (
              <div className="text-[var(--fg-muted)] py-6 text-center">No browser actions executed yet.</div>
            ) : (
              actions.map((a) => (
                <div key={a.id} className="p-2.5 rounded bg-[var(--surface-muted)] space-y-1">
                  <div className="flex items-center justify-between">
                    <span className="font-semibold">{a.action} <span className="font-mono text-[var(--fg-muted)]">({a.worker_id})</span></span>
                    <span className={`badge ${statusColor(a.result === "ok" ? "active" : "error")}`}>{a.result}</span>
                  </div>
                  <div className="text-[11px] font-mono text-[var(--fg-muted)] truncate">{a.url}</div>
                  {a.error_details && <div className="text-rose-400">{a.error_details}</div>}
                  <div className="flex items-center justify-between text-[11px] text-[var(--fg-muted)]">
                    <span>{formatDateTime(a.created_at)}</span>
                    {a.screenshot_path && (
                      <button onClick={() => setPreviewShot(a.screenshot_path)} className="text-teal-500 underline">View Screenshot</button>
                    )}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
