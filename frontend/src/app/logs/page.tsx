"use client";

import React, { useEffect, useState } from "react";
import { Download, ScrollText, Search, ShieldAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { apiFetch, logStreamURL, statusColor } from "@/lib/api";

export default function LogsPage() {
  const [logs, setLogs] = useState<any[]>([]);
  const [connected, setConnected] = useState(false);
  const [forbidden, setForbidden] = useState(false);
  const [level, setLevel] = useState("all");
  const [query, setQuery] = useState("");

  useEffect(() => {
    let es: EventSource | null = null;
    let cancelled = false;
    apiFetch<{ logs: any[] }>("/api/logs")
      .then((res) => {
        if (cancelled) return;
        setLogs(res.logs || []);
        es = new EventSource(logStreamURL());
        es.onopen = () => setConnected(true);
        es.onerror = () => setConnected(false);
        es.addEventListener("log", (ev: MessageEvent) => {
          try {
            const entry = JSON.parse(ev.data);
            setLogs((prev) => (prev.some((x) => x.seq === entry.seq) ? prev : [...prev.slice(-499), entry]));
          } catch {}
        });
      })
      .catch(() => {
        if (!cancelled) setForbidden(true);
      });
    return () => {
      cancelled = true;
      if (es) es.close();
    };
  }, []);

  if (forbidden) {
    return (
      <div className="max-w-lg mx-auto mt-16 card p-8 text-center space-y-3">
        <ShieldAlert className="w-10 h-10 text-rose-500 mx-auto" />
        <h1 className="text-lg font-semibold">Super Admin Access Required</h1>
        <p className="text-sm text-muted-foreground">
          System logs contain internal server diagnostics and are strictly restricted to the Super Admin account.
        </p>
      </div>
    );
  }

  const filtered = logs.filter((entry) => {
    if (level !== "all" && entry.level !== level) return false;
    if (!query.trim()) return true;
    return String(entry.line || "").toLowerCase().includes(query.toLowerCase());
  });

  const downloadLog = () => {
    const text = filtered.map((e) => `${e.timestamp} [${e.level}] ${e.line}`).join("\n");
    const blob = new Blob([text], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `jobtex-logs-${new Date().toISOString().slice(0, 19).replace(/:/g, "-")}.log`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <ScrollText className="w-5 h-5" /> System Logs (Live SSE)
          </h1>
          <p className="text-sm text-muted-foreground">
            Real-time redacted Go orchestration engine, database, auth, and worker diagnostic stream.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span className={`badge ${statusColor(connected ? "active" : "warning")}`}>
            {connected ? "SSE Connected" : "Reconnecting…"}
          </span>
          <Button variant="outline" size="sm" onClick={downloadLog}>
            <Download className="w-3.5 h-3.5 mr-1.5" /> Export .log
          </Button>
        </div>
      </div>

      <div className="card p-4 space-y-3">
        <div className="flex flex-wrap gap-2.5 items-center">
          <div className="relative flex-1 min-w-[220px]">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-muted-foreground" />
            <Input className="pl-9 h-9 text-xs" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Filter log lines…" />
          </div>
          <select className="input-field !w-36 text-xs" value={level} onChange={(e) => setLevel(e.target.value)}>
            <option value="all">All Levels</option>
            <option value="info">Info</option>
            <option value="warn">Warn</option>
            <option value="error">Error</option>
          </select>
          <span className="text-xs text-muted-foreground">{filtered.length} lines</span>
        </div>

        <div className="h-[calc(100vh-17rem)] overflow-y-auto rounded-lg bg-zinc-950 text-zinc-200 p-3.5 font-mono text-[11.5px] space-y-1">
          {filtered.length === 0 ? (
            <div className="text-zinc-400">No log lines match filter…</div>
          ) : (
            filtered.map((entry) => (
              <div key={entry.seq} className="leading-relaxed break-all">
                <span className="text-zinc-500 mr-2">{entry.timestamp?.slice(11, 19)}</span>
                <span className={entry.level === "error" ? "text-rose-400" : entry.level === "warn" ? "text-amber-300" : "text-emerald-300"}>
                  {entry.line}
                </span>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
