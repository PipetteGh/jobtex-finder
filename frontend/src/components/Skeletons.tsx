"use client";

import React from "react";
import { Loader2 } from "lucide-react";

export function Skeleton({ className = "" }: { className?: string }) {
  return <div className={`animate-pulse rounded-md bg-[var(--surface-muted)] ${className}`} />;
}

export function SmartPreloader({
  open,
  title = "Processing…",
  subtitle = "Running AI extraction and validation",
}: {
  open: boolean;
  title?: string;
  subtitle?: string;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/35 backdrop-blur-xs p-4">
      <div className="w-full max-w-md rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-2xl p-5 space-y-3">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-teal-500/15 flex items-center justify-center shrink-0">
            <Loader2 className="w-5 h-5 text-teal-500 animate-spin" />
          </div>
          <div className="min-w-0">
            <div className="font-semibold text-sm truncate">{title}</div>
            <div className="text-xs text-[var(--fg-muted)]">{subtitle}</div>
          </div>
        </div>
        <div className="h-1.5 w-full rounded-full bg-[var(--surface-muted)] overflow-hidden">
          <div className="h-full w-2/3 rounded-full bg-teal-500 animate-pulse" />
        </div>
      </div>
    </div>
  );
}

export function CardGridSkeleton({ count = 4 }: { count?: number }) {
  return (
    <div className="space-y-3">
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} className="card p-4 space-y-3">
          <div className="flex items-center justify-between gap-3">
            <div className="space-y-2 flex-1">
              <Skeleton className="h-4 w-56" />
              <Skeleton className="h-3 w-full max-w-md" />
            </div>
            <div className="flex gap-2">
              <Skeleton className="h-7 w-16" />
              <Skeleton className="h-7 w-16" />
            </div>
          </div>
          <div className="grid grid-cols-4 gap-2 pt-2 border-t border-[var(--border)]">
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-3 w-24" />
          </div>
        </div>
      ))}
    </div>
  );
}

export function CandidatePageSkeleton() {
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="space-y-2">
          <Skeleton className="h-7 w-72" />
          <Skeleton className="h-4 w-96" />
        </div>
        <div className="flex gap-2">
          <Skeleton className="h-8 w-36" />
          <Skeleton className="h-8 w-40" />
        </div>
      </div>
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-5 space-y-3">
          <Skeleton className="h-5 w-44" />
          <Skeleton className="h-3 w-full" />
          <Skeleton className="h-9 w-full" />
          <div className="flex gap-2 pt-1">
            <Skeleton className="h-8 w-44" />
            <Skeleton className="h-8 w-44" />
          </div>
        </div>
        <div className="card p-5 space-y-3">
          <Skeleton className="h-5 w-48" />
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
          <div className="flex gap-2 pt-1">
            <Skeleton className="h-8 w-52" />
            <Skeleton className="h-8 w-52" />
          </div>
        </div>
      </div>
      <div className="card p-5 space-y-4">
        <Skeleton className="h-5 w-48" />
        <Skeleton className="h-20 w-full" />
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
        <Skeleton className="h-24 w-full" />
      </div>
    </div>
  );
}
