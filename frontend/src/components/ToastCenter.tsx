"use client";

import React, { useEffect, useState } from "react";
import { AlertTriangle, CheckCircle2, Info, X, XCircle } from "lucide-react";

export type ToastVariant = "success" | "info" | "warning" | "error";

export interface ToastItem {
  id: string;
  title: string;
  message?: string;
  variant: ToastVariant;
}

export function emitToast(toast: { title: string; message?: string; variant?: ToastVariant }) {
  if (typeof window === "undefined") return;
  window.dispatchEvent(
    new CustomEvent("jobtex:toast", {
      detail: {
        title: toast.title,
        message: toast.message || "",
        variant: toast.variant || "info",
      },
    }),
  );
}

const SSE_TOAST_EVENTS = new Set([
  "application_submitted",
  "application_prepared",
  "application_failed",
  "application_submission_uncertain",
  "strategy_pivot",
  "worker_auto_spawned",
  "task_started",
  "task_completed",
  "approval_required",
  "notification:high_match",
  "notification:task_completed",
  "notification:application_failed",
  "notification:approval_required",
]);

export default function ToastCenter() {
  const [toasts, setToasts] = useState<ToastItem[]>([]);

  const pushToast = (t: Omit<ToastItem, "id">) => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
    setToasts((prev) => [...prev.slice(-4), { ...t, id }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 5500);
  };

  useEffect(() => {
    const onCustomToast = (e: Event) => {
      const detail = (e as CustomEvent).detail || {};
      if (!detail.title) return;
      pushToast({
        title: String(detail.title),
        message: detail.message ? String(detail.message) : undefined,
        variant: (detail.variant as ToastVariant) || "info",
      });
    };
    window.addEventListener("jobtex:toast", onCustomToast);

    // Subscribe to live SSE stream for real-time agent/planner/submission toast alerts
    let es: EventSource | null = null;
    try {
      const tok = window.localStorage.getItem("jobtex_token") || "";
      const url = tok ? `/api/events/stream?token=${encodeURIComponent(tok)}` : "/api/events/stream";
      es = new EventSource(url);
      es.onmessage = (ev) => {
        try {
          const data = JSON.parse(ev.data);
          const et = String(data?.event_type || "");
          if (!SSE_TOAST_EVENTS.has(et)) return;
          let variant: ToastVariant = "info";
          if (et.includes("submitted") || et.includes("completed") || et.includes("high_match") || et.includes("prepared")) {
            variant = "success";
          } else if (et.includes("failed") || et.includes("uncertain")) {
            variant = "warning";
          } else if (et.includes("approval")) {
            variant = "warning";
          }
          const titleMap: Record<string, string> = {
            application_submitted: "Application Submitted",
            application_prepared: "Application Package Ready",
            application_failed: "Application Update",
            application_submission_uncertain: "Verification Auditor Notice",
            strategy_pivot: "Adaptive Strategy Pivot",
            worker_auto_spawned: "Specialist Worker Spawned",
            task_started: "Autonomous Task Started",
            task_completed: "Autonomous Task Completed",
            approval_required: "Approval Required",
          };
          pushToast({
            title: titleMap[et] || et.replace(/^notification:/, "").replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase()),
            message: String(data?.message || ""),
            variant,
          });
        } catch {}
      };
    } catch {}

    return () => {
      window.removeEventListener("jobtex:toast", onCustomToast);
      if (es) es.close();
    };
  }, []);

  if (toasts.length === 0) return null;

  return (
    <div
      aria-live="polite"
      className="fixed bottom-4 right-4 z-50 flex flex-col gap-2 w-full max-w-sm pointer-events-none"
    >
      {toasts.map((t) => {
        const styles: Record<ToastVariant, string> = {
          success: "border-emerald-500/40 bg-emerald-50/95 dark:bg-emerald-950/95 text-emerald-950 dark:text-emerald-100",
          info: "border-teal-500/40 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-slate-100",
          warning: "border-amber-500/50 bg-amber-50/95 dark:bg-amber-950/95 text-amber-950 dark:text-amber-100",
          error: "border-rose-500/50 bg-rose-50/95 dark:bg-rose-950/95 text-rose-950 dark:text-rose-100",
        };
        const Icon =
          t.variant === "success"
            ? CheckCircle2
            : t.variant === "warning"
              ? AlertTriangle
              : t.variant === "error"
                ? XCircle
                : Info;
        const iconColor =
          t.variant === "success"
            ? "text-emerald-600 dark:text-emerald-400"
            : t.variant === "warning"
              ? "text-amber-600 dark:text-amber-400"
              : t.variant === "error"
                ? "text-rose-600 dark:text-rose-400"
                : "text-teal-600 dark:text-teal-400";

        return (
          <div
            key={t.id}
            className={`pointer-events-auto rounded-xl border shadow-lg backdrop-blur-md p-3.5 flex items-start gap-2.5 text-xs transition-all ${styles[t.variant]}`}
          >
            <Icon className={`w-4 h-4 shrink-0 mt-0.5 ${iconColor}`} />
            <div className="flex-1 min-w-0 space-y-0.5">
              <div className="font-semibold leading-tight">{t.title}</div>
              {t.message && <div className="opacity-85 leading-snug break-words">{t.message}</div>}
            </div>
            <button
              type="button"
              onClick={() => setToasts((prev) => prev.filter((x) => x.id !== t.id))}
              className="opacity-60 hover:opacity-100 p-0.5 shrink-0"
              aria-label="Dismiss notification"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          </div>
        );
      })}
    </div>
  );
}
