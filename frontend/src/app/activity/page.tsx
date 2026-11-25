"use client";

import React, { useEffect, useState } from "react";
import { Bot, Radio } from "lucide-react";
import { Card, CardContent } from "@/components/ui/card";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller";
import { Trace, TraceDescription, TraceIcon, TraceLine, TraceTitle } from "@/components/ui/trace";
import { API_BASE, apiFetch, formatTime, getStoredToken, statusColor } from "@/lib/api";

export default function LiveActivityPage() {
  const [events, setEvents] = useState<any[]>([]);
  const [connected, setConnected] = useState(false);
  const [roleFilter, setRoleFilter] = useState("");

  useEffect(() => {
    apiFetch<{ events: any[] }>("/api/events/recent")
      .then((res) => setEvents(res.events || []))
      .catch(() => {});

    const tok = encodeURIComponent(getStoredToken());
    const es = new EventSource(`${API_BASE}/api/events/stream?token=${tok}`, { withCredentials: true });
    es.onopen = () => setConnected(true);
    es.onerror = () => setConnected(false);
    es.addEventListener("activity", (msg: any) => {
      try {
        const parsed = JSON.parse(msg.data);
        setEvents((prev) => {
          if (prev.some((p) => p.id === parsed.id)) return prev;
          return [...prev.slice(-250), parsed];
        });
      } catch {}
    });
    return () => es.close();
  }, []);

  const filtered = events.filter((e) => !roleFilter || e.agent_role === roleFilter);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Live Activity Stream (SSE)</h1>
          <p className="text-sm text-muted-foreground">
            Real-time Planner, Worker, Browser Automation, and Auditor execution traces inside shadcn MessageScroller.
          </p>
        </div>
        <div className="flex items-center gap-3">
          <select className="input-field !w-48 text-xs" value={roleFilter} onChange={(e) => setRoleFilter(e.target.value)}>
            <option value="">All Agent Roles</option>
            <option value="main_brain">Main Brain</option>
            <option value="planner">Planner</option>
            <option value="job_discovery">Job Discovery</option>
            <option value="job_analysis">Job Analysis</option>
            <option value="cv_intelligence">CV Intelligence</option>
            <option value="browser_automation">Browser Automation</option>
            <option value="auditor">Auditor</option>
          </select>
          <span className={`badge ${connected ? statusColor("active") : statusColor("error")}`}>
            <Radio className="w-3 h-3" /> {connected ? "SSE Connected" : "Reconnecting"}
          </span>
        </div>
      </div>

      <Card>
        <CardContent className="p-4 h-[70vh]">
          <MessageScrollerProvider>
            <MessageScroller>
              <MessageScrollerViewport>
                <MessageScrollerContent className="gap-2">
                  {filtered.length === 0 ? (
                    <div className="text-center text-muted-foreground text-sm py-10">
                      Waiting for live autonomous agent activity…
                    </div>
                  ) : (
                    filtered.map((ev) => (
                      <MessageScrollerItem key={ev.id} scrollAnchor>
                        <Trace className="p-2.5 rounded-lg bg-muted/60 font-mono text-xs">
                          <TraceLine status={ev.severity === "error" ? "error" : undefined}>
                            <TraceIcon>
                              <Bot className="size-3.5 text-teal-500" />
                            </TraceIcon>
                            <TraceDescription>[{formatTime(ev.timestamp)}]</TraceDescription>
                            <span className={`badge shrink-0 ${statusColor(ev.severity)}`}>{ev.agent_role}</span>
                            {ev.worker_id && <span className="text-teal-500 shrink-0">{ev.worker_id}</span>}
                            <TraceTitle className="text-foreground whitespace-normal">{ev.message}</TraceTitle>
                          </TraceLine>
                        </Trace>
                      </MessageScrollerItem>
                    ))
                  )}
                </MessageScrollerContent>
              </MessageScrollerViewport>
              <MessageScrollerButton />
            </MessageScroller>
          </MessageScrollerProvider>
        </CardContent>
      </Card>
    </div>
  );
}
