export const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "";

export function getStoredToken(): string {
  if (typeof window === "undefined") return "";
  return window.localStorage.getItem("jobtex_token") || "";
}

export function setStoredToken(token: string) {
  if (typeof window === "undefined") return;
  if (token) {
    window.localStorage.setItem("jobtex_token", token);
  } else {
    window.localStorage.removeItem("jobtex_token");
  }
}

export async function apiFetch<T = any>(path: string, init?: RequestInit & { skipDeleteConfirm?: boolean }): Promise<T> {
  if (
    typeof window !== "undefined" &&
    String(init?.method || "").toUpperCase() === "DELETE" &&
    !init?.skipDeleteConfirm
  ) {
    const ok = window.confirm("Are you sure you want to permanently delete this item? This action cannot be undone.");
    if (!ok) {
      throw new Error("Deletion cancelled.");
    }
  }
  const token = getStoredToken();
  const headers = new Headers(init?.headers || {});
  if (token && !headers.has("Authorization")) {
    headers.set("Authorization", `Bearer ${token}`);
  }
  if (!(init?.body instanceof FormData) && !headers.has("Content-Type") && init?.body) {
    headers.set("Content-Type", "application/json");
  }
  const resp = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers,
    credentials: "include",
  });
  const text = await resp.text();
  let data: any = {};
  try {
    data = text ? JSON.parse(text) : {};
  } catch {
    data = { raw: text };
  }
  if (!resp.ok) {
    throw new Error(data.error || `Request failed (HTTP ${resp.status})`);
  }
  return data as T;
}

export function downloadDocumentURL(filePath: string): string {
  const tok = encodeURIComponent(getStoredToken());
  return `${API_BASE}/api/documents/download?path=${encodeURIComponent(filePath)}&token=${tok}`;
}

export function exportReportURL(format: "markdown" | "csv" | "json"): string {
  const tok = encodeURIComponent(getStoredToken());
  return `${API_BASE}/api/reports/export?format=${encodeURIComponent(format)}&token=${tok}`;
}

export function logStreamURL(): string {
  const tok = encodeURIComponent(getStoredToken());
  return `${API_BASE}/api/logs/stream?token=${tok}`;
}

export function formatTime(iso?: string): string {
  if (!iso) return "—";
  try {
    return new Date(iso).toLocaleTimeString([], { hour12: false });
  } catch {
    return iso;
  }
}

export function formatDateTime(iso?: string): string {
  if (!iso) return "—";
  try {
    return new Date(iso).toLocaleString();
  } catch {
    return iso;
  }
}

export function statusColor(status: string): string {
  const s = (status || "").toLowerCase();
  if (["running", "submitted", "healthy", "active", "verified", "passed", "installed", "strong", "completed", "approved", "authenticated", "fully_supported"].includes(s)) {
    return "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30";
  }
  if (["pending_approval", "waiting_approval", "warning", "paused", "submission_uncertain", "degraded", "needs_manual_import", "manual_assisted", "medium", "pending", "ready_for_review", "good"].includes(s)) {
    return "bg-amber-500/15 text-amber-600 dark:text-amber-400 border border-amber-500/30";
  }
  if (["failed", "error", "blocked", "rejected", "unavailable", "dead_letter", "cancelled", "unsupported", "conflict"].includes(s)) {
    return "bg-rose-500/15 text-rose-600 dark:text-rose-400 border border-rose-500/30";
  }
  return "bg-slate-500/15 text-slate-600 dark:text-slate-300 border border-slate-500/30";
}
