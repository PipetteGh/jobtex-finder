"use client";

import Link from "next/link";
import React, { useCallback, useEffect, useRef, useState } from "react";
import { Bell, CheckCheck, CheckCircle2, Volume2, VolumeX } from "lucide-react";
import { Button } from "@/components/ui/button";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, formatTime } from "@/lib/api";

interface NotificationItem {
  id: string;
  event_type: string;
  severity: string;
  title: string;
  body: string;
  is_read: boolean;
  created_at: string;
}

/** Synthesizes a clean two-tone completion chime via Web Audio API (no external audio assets required). */
export function playNotificationChime(kind: "complete" | "alert" = "complete") {
  if (typeof window === "undefined") return;
  try {
    const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    const now = ctx.currentTime;
    const notes = kind === "complete" ? [587.33, 880.0, 1174.66] : [659.25, 880.0];
    notes.forEach((freq, idx) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "sine";
      osc.frequency.setValueAtTime(freq, now + idx * 0.12);
      gain.gain.setValueAtTime(0.001, now + idx * 0.12);
      gain.gain.exponentialRampToValueAtTime(0.18, now + idx * 0.12 + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.0001, now + idx * 0.12 + 0.36);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(now + idx * 0.12);
      osc.stop(now + idx * 0.12 + 0.38);
    });
    setTimeout(() => {
      ctx.close().catch(() => {});
    }, 1000);
  } catch {
    // Ignore autoplay restriction errors before user gesture
  }
}

export default function NotificationBell() {
  const [open, setOpen] = useState(false);
  const [items, setItems] = useState<NotificationItem[]>([]);
  const [soundEnabled, setSoundEnabled] = useState(true);
  const seenIdsRef = useRef<Set<string>>(new Set());
  const initializedRef = useRef(false);
  const soundEnabledRef = useRef(true);
  const containerRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const saved = window.localStorage.getItem("jobtex_notify_sound");
    const enabled = saved !== "muted";
    setSoundEnabled(enabled);
    soundEnabledRef.current = enabled;
  }, []);

  const toggleSound = () => {
    const next = !soundEnabled;
    setSoundEnabled(next);
    soundEnabledRef.current = next;
    window.localStorage.setItem("jobtex_notify_sound", next ? "on" : "muted");
    if (next) playNotificationChime("complete");
  };

  const loadNotifications = useCallback(async () => {
    try {
      const res = await apiFetch<{ notifications: NotificationItem[] }>("/api/notifications");
      const list = res.notifications || [];
      if (!initializedRef.current) {
        list.forEach((n) => seenIdsRef.current.add(n.id));
        initializedRef.current = true;
      } else {
        for (const n of list) {
          if (!seenIdsRef.current.has(n.id)) {
            seenIdsRef.current.add(n.id);
            if (!n.is_read && (n.event_type === "task_completed" || n.event_type === "otp_required")) {
              if (soundEnabledRef.current) {
                playNotificationChime(n.event_type === "task_completed" ? "complete" : "alert");
              }
              emitToast({
                title: n.title || "Task Finished",
                message: n.body || "Open Notifications to view details.",
                variant: n.event_type === "task_completed" ? "success" : "warning",
              });
            }
          }
        }
      }
      setItems(list);
    } catch {
      // Ignore transient poll errors
    }
  }, []);

  useEffect(() => {
    loadNotifications();
    const poll = setInterval(loadNotifications, 8000);

    let es: EventSource | null = null;
    try {
      const tok = typeof window !== "undefined" ? window.localStorage.getItem("jobtex_token") || "" : "";
      const url = tok ? `/api/events/stream?token=${encodeURIComponent(tok)}` : "/api/events/stream";
      es = new EventSource(url);
      es.onmessage = (m) => {
        try {
          const ev = JSON.parse(m.data);
          if (ev?.event_type === "task_completed") {
            if (soundEnabledRef.current) playNotificationChime("complete");
            emitToast({
              title: "Autonomous Task Completed",
              message: ev.message || "Your job search task has finished.",
              variant: "success",
            });
            loadNotifications();
          } else if (ev?.event_type === "otp_required") {
            if (soundEnabledRef.current) playNotificationChime("alert");
            emitToast({
              title: "Email OTP Code Needed",
              message: ev.message || "Enter your email verification code in Approvals.",
              variant: "warning",
            });
            loadNotifications();
          }
        } catch {}
      };
    } catch {}

    return () => {
      clearInterval(poll);
      if (es) es.close();
    };
  }, [loadNotifications]);

  useEffect(() => {
    const onDocClick = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", onDocClick);
    return () => document.removeEventListener("mousedown", onDocClick);
  }, []);

  const unreadCount = items.filter((n) => !n.is_read).length;

  const markRead = async (id: string) => {
    setItems((prev) => prev.map((n) => (n.id === id ? { ...n, is_read: true } : n)));
    await apiFetch(`/api/notifications/${id}/read`, { method: "POST" }).catch(() => {});
  };

  const markAllRead = async () => {
    const unread = items.filter((n) => !n.is_read);
    setItems((prev) => prev.map((n) => ({ ...n, is_read: true })));
    await Promise.all(unread.map((n) => apiFetch(`/api/notifications/${n.id}/read`, { method: "POST" }).catch(() => {})));
  };

  const targetHref = (n: NotificationItem) => {
    if (n.event_type === "otp_required" || n.event_type === "approval_required") return "/approvals";
    if (n.event_type === "task_completed") return "/tasks";
    return "/notifications";
  };

  return (
    <div ref={containerRef} className="relative">
      <Button
        variant="outline"
        size="icon-sm"
        onClick={() => setOpen((v) => !v)}
        title={unreadCount > 0 ? `${unreadCount} unread notification(s)` : "Notifications"}
        className="relative"
      >
        <Bell className={`w-3.5 h-3.5 ${unreadCount > 0 ? "text-amber-500" : ""}`} />
        {unreadCount > 0 && (
          <span className="absolute -top-1 -right-1 inline-flex items-center justify-center min-w-4 h-4 px-1 rounded-full bg-rose-500 text-white text-[9px] font-bold leading-none">
            {unreadCount > 99 ? "99+" : unreadCount}
          </span>
        )}
      </Button>

      {open && (
        <div className="absolute right-0 mt-2 w-80 sm:w-96 rounded-xl border border-border bg-card shadow-xl z-50 overflow-hidden">
          <div className="px-3.5 py-2.5 border-b border-border flex items-center justify-between gap-2 bg-muted/40">
            <div className="flex items-center gap-2">
              <Bell className="w-3.5 h-3.5 text-teal-500" />
              <span className="text-xs font-semibold">Notifications</span>
              {unreadCount > 0 && (
                <span className="text-[10px] px-1.5 py-0.5 rounded-full bg-rose-500/15 text-rose-600 dark:text-rose-400 font-semibold">
                  {unreadCount} new
                </span>
              )}
            </div>
            <div className="flex items-center gap-1">
              <Button
                variant="ghost"
                size="icon-sm"
                onClick={toggleSound}
                title={soundEnabled ? "Mute completion chime" : "Enable completion chime"}
                className="h-7 w-7"
              >
                {soundEnabled ? <Volume2 className="w-3.5 h-3.5 text-teal-500" /> : <VolumeX className="w-3.5 h-3.5 text-muted-foreground" />}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => playNotificationChime("complete")}
                className="h-7 px-2 text-[11px]"
                title="Preview task completion chime"
              >
                Test
              </Button>
              {unreadCount > 0 && (
                <Button variant="ghost" size="icon-sm" onClick={markAllRead} title="Mark all read" className="h-7 w-7">
                  <CheckCheck className="w-3.5 h-3.5" />
                </Button>
              )}
            </div>
          </div>

          <div className="max-h-80 overflow-y-auto divide-y divide-border/70">
            {items.length === 0 ? (
              <div className="py-8 px-4 text-center text-xs text-muted-foreground">
                No notifications yet. You will hear a chime here whenever a task finishes or an Email OTP is requested.
              </div>
            ) : (
              items.slice(0, 15).map((n) => (
                <Link
                  key={n.id}
                  href={targetHref(n)}
                  onClick={() => {
                    if (!n.is_read) markRead(n.id);
                    setOpen(false);
                  }}
                  className={`block px-3.5 py-2.5 hover:bg-muted/60 transition ${!n.is_read ? "bg-teal-500/5" : ""}`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-center gap-1.5 min-w-0">
                      {n.event_type === "task_completed" && <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0" />}
                      <span className={`text-xs truncate ${!n.is_read ? "font-semibold text-foreground" : "font-medium text-muted-foreground"}`}>
                        {n.title}
                      </span>
                    </div>
                    <span className="text-[10px] text-muted-foreground shrink-0">{formatTime(n.created_at)}</span>
                  </div>
                  <p className="text-[11px] text-muted-foreground mt-0.5 line-clamp-2">{n.body}</p>
                </Link>
              ))
            )}
          </div>

          <div className="px-3.5 py-2 border-t border-border bg-muted/30 flex items-center justify-between text-[11px]">
            <span className="text-muted-foreground">{soundEnabled ? "Sound chime ON" : "Sound muted"}</span>
            <Link href="/notifications" onClick={() => setOpen(false)} className="text-teal-500 font-medium hover:underline">
              View all →
            </Link>
          </div>
        </div>
      )}
    </div>
  );
}
