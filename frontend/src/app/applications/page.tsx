"use client";

import React, { useEffect, useRef, useState } from "react";
import {
  Ban,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Download,
  FileCheck2,
  MessageSquarePlus,
  RotateCcw,
  Search,
  ShieldCheck,
  Trash2,
  XCircle,
} from "lucide-react";
import { CardGridSkeleton, SmartPreloader } from "@/components/Skeletons";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, exportReportURL, formatDateTime, statusColor } from "@/lib/api";

const STATUS_LIST = [
  "draft",
  "ready_for_review",
  "pending_approval",
  "submitting",
  "submitted",
  "submission_uncertain",
  "failed",
  "interview",
  "offer",
  "rejected",
  "withdrawn",
];

export default function ApplicationsPage() {
  const [apps, setApps] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [statusCounts, setStatusCounts] = useState<Record<string, number>>({});
  const [approvals, setApprovals] = useState<any[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [selectAllMatching, setSelectAllMatching] = useState(false);

  const [filter, setFilter] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [pageSize, setPageSize] = useState(50);
  const [page, setPage] = useState(1);

  const [detail, setDetail] = useState<any>(null);
  const [prep, setPrep] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [busyLabel, setBusyLabel] = useState("Processing…");
  const [busySub, setBusySub] = useState("");
  const [notice, setNotice] = useState("");

  const headerCheckboxRef = useRef<HTMLInputElement | null>(null);
  const reqSeqRef = useRef(0);

  const load = async (targetFilter = filter, targetSearch = searchQuery, targetPage = page, targetSize = pageSize) => {
    const seq = ++reqSeqRef.current;
    try {
      const params = new URLSearchParams();
      if (targetFilter) params.set("status", targetFilter);
      if (targetSearch.trim()) params.set("q", targetSearch.trim());
      params.set("limit", String(targetSize));
      params.set("offset", String((targetPage - 1) * targetSize));

      const [aRes, apRes] = await Promise.all([
        apiFetch<{ applications: any[]; total: number; status_counts?: Record<string, number> }>(
          `/api/applications?${params.toString()}`
        ).catch(() => ({ applications: [], total: 0, status_counts: {} })),
        apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] })),
      ]);

      // Ignore out-of-order responses when user switches status filters quickly
      if (seq !== reqSeqRef.current) return;

      const list = aRes.applications || [];
      setApps(list);
      setTotal(typeof aRes.total === "number" ? aRes.total : list.length);
      if (aRes.status_counts) setStatusCounts(aRes.status_counts);
      setApprovals(apRes.approvals || []);
      const visible = new Set(list.map((x) => x.id));
      setSelectedIds((prev) => new Set(Array.from(prev).filter((id) => visible.has(id))));
    } finally {
      if (seq === reqSeqRef.current) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    setLoading(true);
    load(filter, searchQuery, page, pageSize);
  }, [filter, searchQuery, page, pageSize]);

  // Standard data-table Select All (current page only) + indeterminate header checkbox state
  const allOnPageSelected = apps.length > 0 && apps.every((a) => selectedIds.has(a.id));
  const someOnPageSelected = apps.some((a) => selectedIds.has(a.id)) && !allOnPageSelected;

  useEffect(() => {
    if (headerCheckboxRef.current) {
      headerCheckboxRef.current.indeterminate = someOnPageSelected;
    }
  }, [someOnPageSelected]);

  const onFilterChange = (nextFilter: string) => {
    // Reset selection & pagination immediately so switching from All -> failed never carries stale IDs
    setSelectedIds(new Set());
    setSelectAllMatching(false);
    setPage(1);
    setFilter(nextFilter);
  };

  const toggleSelect = (id: string) => {
    setSelectAllMatching(false);
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const toggleSelectPage = () => {
    setSelectAllMatching(false);
    if (allOnPageSelected) {
      setSelectedIds(new Set());
    } else {
      setSelectedIds(new Set(apps.map((a) => a.id)));
    }
  };

  const selectedEffectiveCount = selectAllMatching ? total : selectedIds.size;

  const runBulkAction = async (action: "retry" | "withdraw" | "delete") => {
    const ids = Array.from(selectedIds);
    if (!selectAllMatching && ids.length === 0) return;

    const scopeDesc = filter ? `${selectedEffectiveCount} "${filter}" application(s)` : `${selectedEffectiveCount} selected application(s)`;
    if (action === "delete" && !window.confirm(`Permanently delete ${scopeDesc}?`)) {
      return;
    }
    setNotice("");
    setBusyLabel(
      action === "delete"
        ? `Deleting ${scopeDesc}…`
        : action === "retry"
          ? `Retrying ${scopeDesc}…`
          : `Withdrawing ${scopeDesc}…`
    );
    setBusySub(
      action === "retry"
        ? "Dispatching matching applications into the 4-slot Playwright & Gmail Auto-OTP recovery engine"
        : "Updating your private applications ledger"
    );
    setBusy(true);
    try {
      const res = await apiFetch<any>("/api/applications/bulk", {
        method: "POST",
        body: JSON.stringify({
          action,
          application_ids: selectAllMatching ? [] : ids,
          select_all_matching: selectAllMatching,
          status_filter: filter,
          search: searchQuery.trim(),
        }),
      });
      const count = res?.affected ?? res?.queued ?? selectedEffectiveCount;
      const msg =
        action === "delete"
          ? `Deleted ${count}${filter ? ` "${filter}"` : ""} application(s).`
          : action === "retry"
            ? `Queued ${count}${filter ? ` "${filter}"` : ""} application(s) for live retry & verification.`
            : `Marked ${count}${filter ? ` "${filter}"` : ""} application(s) as withdrawn.`;
      setNotice(msg);
      emitToast({
        title: action === "delete" ? "Applications Deleted" : action === "retry" ? "Retry Dispatched" : "Applications Withdrawn",
        message: msg,
        variant: action === "delete" ? "warning" : "success",
      });
      if (action === "delete" && detail?.application?.id && (selectAllMatching || selectedIds.has(detail.application.id))) {
        setDetail(null);
        setPrep(null);
      }
      setSelectedIds(new Set());
      setSelectAllMatching(false);
      await load(filter, searchQuery, page, pageSize);
    } catch (err: any) {
      setNotice(`Bulk action error: ${err.message}`);
      emitToast({ title: "Bulk Action Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const inspect = async (id: string) => {
    setPrep(null);
    const res = await apiFetch(`/api/applications/${id}`).catch(() => null);
    if (res) setDetail(res);
    const p = await apiFetch<{ interview_prep?: any }>(`/api/applications/${id}/interview-prep`).catch(() => null);
    if (p?.interview_prep) setPrep(p.interview_prep);
  };

  const approveAndSubmit = async (appId: string) => {
    setNotice("");
    setBusyLabel("Submitting Authorized Application…");
    setBusySub("Playwright is attaching your tailored CV, completing the form, and running the Verification Auditor");
    setBusy(true);
    try {
      const res = await apiFetch<any>(`/api/applications/${appId}/approve`, { method: "POST", body: JSON.stringify({ note: "Approved via dashboard" }) });
      const msg = res?.status === "submitted"
        ? `Verified submitted! Confirmation ref: ${res.reference || "captured"}.`
        : res?.summary || "Application authorized for live Playwright submission & verification.";
      setNotice(msg);
      emitToast({
        title: res?.status === "submitted" ? "Application Submitted" : "Submission Update",
        message: msg,
        variant: res?.status === "submitted" ? "success" : "info",
      });
      await load(filter, searchQuery, page, pageSize);
      await inspect(appId);
    } catch (err: any) {
      setNotice(`Error: ${err.message}`);
      emitToast({ title: "Submission Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const deleteSingle = async (appId: string) => {
    if (!window.confirm("Delete this application record?")) return;
    setBusyLabel("Deleting Application…");
    setBusySub("Removing application from your account");
    setBusy(true);
    try {
      await apiFetch(`/api/applications/${appId}`, { method: "DELETE" });
      if (detail?.application?.id === appId) {
        setDetail(null);
        setPrep(null);
      }
      setSelectedIds((prev) => {
        const next = new Set(prev);
        next.delete(appId);
        return next;
      });
      emitToast({ title: "Application Deleted", message: "Removed from your applications list.", variant: "warning" });
      await load(filter, searchQuery, page, pageSize);
    } catch (err: any) {
      emitToast({ title: "Delete Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const decideApproval = async (approvalId: string, decision: "approved" | "rejected") => {
    setBusyLabel(decision === "approved" ? "Approving & Executing…" : "Rejecting Request…");
    setBusySub("Updating approval gate and application workflow");
    setBusy(true);
    try {
      await apiFetch(`/api/approvals/${approvalId}/decide`, { method: "POST", body: JSON.stringify({ decision, note: `Operator ${decision}` }) });
      const msg = `Approval request ${decision}.`;
      setNotice(msg);
      emitToast({ title: decision === "approved" ? "Approved & Executing" : "Rejected", message: msg, variant: decision === "approved" ? "success" : "warning" });
      await load(filter, searchQuery, page, pageSize);
    } catch (err: any) {
      setNotice(`Error: ${err.message}`);
      emitToast({ title: "Approval Error", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const generatePrep = async (appId: string) => {
    setNotice("");
    setBusyLabel("Generating Interview Prep Brief…");
    setBusySub("Analyzing vacancy requirements and crafting tailored technical, behavioral & gap-mitigation coaching via LLM");
    setBusy(true);
    try {
      const res = await apiFetch<{ interview_prep: any }>(`/api/applications/${appId}/interview-prep`, { method: "POST" });
      if (res?.interview_prep) {
        setPrep(res.interview_prep);
        emitToast({ title: "Interview Prep Brief Ready", message: "Tailored technical, behavioral, and gap mitigation notes generated.", variant: "success" });
      }
    } catch (err: any) {
      setNotice(`Interview prep error: ${err.message}`);
      emitToast({ title: "Interview Prep Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const totalAllStatuses = Object.values(statusCounts).reduce((a, b) => a + b, 0);

  return (
    <div className="space-y-5">
      <SmartPreloader open={busy} title={busyLabel} subtitle={busySub} />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Applications & Approval Gates</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Filterable data table with page &amp; matching-set selection, strict filter-scoped bulk actions, and Auditor receipts.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <a href={exportReportURL("markdown")} className="btn-secondary !py-1.5 text-xs flex items-center gap-1">
            <Download className="w-3.5 h-3.5" /> Report (.md)
          </a>
          <a href={exportReportURL("csv")} className="btn-secondary !py-1.5 text-xs flex items-center gap-1">
            <Download className="w-3.5 h-3.5" /> CSV
          </a>
          <a href={exportReportURL("json")} className="btn-secondary !py-1.5 text-xs flex items-center gap-1">
            <Download className="w-3.5 h-3.5" /> JSON
          </a>
        </div>
      </div>

      {notice && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{notice}</div>}

      {/* Filter & Bulk Action Toolbar */}
      <div className="card p-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative">
            <Search className="w-3.5 h-3.5 text-[var(--fg-muted)] absolute left-2.5 top-2.5" />
            <input
              type="text"
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  setSelectedIds(new Set());
                  setSelectAllMatching(false);
                  setPage(1);
                  setSearchQuery(searchInput);
                }
              }}
              placeholder="Filter employer, title, country…"
              className="input-field !pl-8 !w-56 text-xs"
            />
          </div>
          <select
            className="input-field !w-56 text-xs"
            value={filter}
            onChange={(e) => onFilterChange(e.target.value)}
          >
            <option value="">All Statuses ({totalAllStatuses})</option>
            {STATUS_LIST.map((st) => (
              <option key={st} value={st}>
                {st} ({statusCounts[st] ?? 0})
              </option>
            ))}
          </select>
          <select
            className="input-field !w-32 text-xs"
            value={pageSize}
            onChange={(e) => {
              setSelectedIds(new Set());
              setSelectAllMatching(false);
              setPage(1);
              setPageSize(Number(e.target.value));
            }}
          >
            <option value={25}>25 / page</option>
            <option value={50}>50 / page</option>
            <option value={100}>100 / page</option>
          </select>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-[var(--fg-muted)]">
            {selectedEffectiveCount > 0 ? (
              <strong className="text-[var(--fg)]">
                {selectedEffectiveCount} {filter ? `"${filter}"` : ""} selected
              </strong>
            ) : (
              `${total} matching row(s)`
            )}
          </span>
          {selectedEffectiveCount > 0 && (
            <>
              <button
                type="button"
                disabled={busy}
                onClick={() => runBulkAction("retry")}
                className="btn-primary !py-1 !px-2.5 text-xs flex items-center gap-1"
              >
                <RotateCcw className="w-3.5 h-3.5" /> Retry ({selectedEffectiveCount})
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => runBulkAction("withdraw")}
                className="btn-secondary !py-1 !px-2.5 text-xs flex items-center gap-1"
              >
                <Ban className="w-3.5 h-3.5" /> Withdraw
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => runBulkAction("delete")}
                className="btn-secondary !py-1 !px-2.5 text-xs text-rose-500 border-rose-500/30 hover:bg-rose-500/10 flex items-center gap-1"
              >
                <Trash2 className="w-3.5 h-3.5" /> Delete ({selectedEffectiveCount})
              </button>
            </>
          )}
        </div>
      </div>

      {/* Gmail-style "Select all matching N records" banner when full current page is checked */}
      {allOnPageSelected && total > apps.length && (
        <div className="card px-4 py-2 text-xs flex flex-wrap items-center justify-center gap-2 bg-teal-500/10 border-teal-500/30">
          {!selectAllMatching ? (
            <>
              <span>
                All <strong>{apps.length}</strong> {filter ? <strong>{filter}</strong> : ""} application(s) on this page are selected.
              </span>
              <button
                type="button"
                onClick={() => setSelectAllMatching(true)}
                className="font-semibold text-teal-600 dark:text-teal-400 underline hover:opacity-80"
              >
                Select all {total} matching {filter ? `"${filter}"` : ""} application(s)
              </button>
            </>
          ) : (
            <>
              <span>
                All <strong>{total}</strong> matching {filter ? <strong>{filter}</strong> : ""} application(s) across all pages are selected.
              </span>
              <button
                type="button"
                onClick={() => {
                  setSelectAllMatching(false);
                  setSelectedIds(new Set());
                }}
                className="font-semibold text-rose-500 underline hover:opacity-80"
              >
                Clear selection
              </button>
            </>
          )}
        </div>
      )}

      {/* Pending Human-in-the-Loop Approvals */}
      {approvals.length > 0 && (
        <div className="card p-4 border-amber-500/40 bg-amber-500/5 space-y-3">
          <h2 className="font-semibold text-sm flex items-center gap-2 text-amber-500">
            <ShieldCheck className="w-4 h-4" /> Pending Operator Authorizations ({approvals.length})
          </h2>
          <div className="space-y-2">
            {approvals.map((ap) => (
              <div key={ap.id} className="p-3 rounded-lg bg-[var(--surface)] border border-[var(--border)] flex flex-wrap items-center justify-between gap-3">
                <div className="text-xs">
                  <div className="font-semibold">{ap.title} <span className="badge bg-amber-500/15 text-amber-500 ml-1">{ap.request_type}</span></div>
                  <div className="text-[var(--fg-muted)] mt-0.5">{ap.description}</div>
                </div>
                <div className="flex gap-2">
                  <button onClick={() => decideApproval(ap.id, "approved")} className="btn-primary text-xs flex items-center gap-1">
                    <CheckCircle2 className="w-3.5 h-3.5" /> Approve & Execute
                  </button>
                  <button onClick={() => decideApproval(ap.id, "rejected")} className="btn-secondary text-xs text-rose-500 flex items-center gap-1">
                    <XCircle className="w-3.5 h-3.5" /> Reject
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4 items-start">
        <div className="lg:col-span-2 card overflow-hidden">
          {loading ? (
            <div className="p-4">
              <CardGridSkeleton count={5} />
            </div>
          ) : apps.length === 0 ? (
            <div className="p-8 text-center text-sm text-[var(--fg-muted)]">
              No {filter ? `"${filter}"` : ""} applications found for your account.
            </div>
          ) : (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse text-xs">
                  <thead>
                    <tr className="border-b border-[var(--border)] bg-[var(--surface-muted)] text-[11px] uppercase text-[var(--fg-muted)]">
                      <th className="py-2.5 px-3 w-10">
                        <input
                          ref={headerCheckboxRef}
                          type="checkbox"
                          checked={allOnPageSelected}
                          onChange={toggleSelectPage}
                          aria-label={`Select all ${apps.length} applications on this page`}
                          className="h-4 w-4 rounded border-border accent-teal-600 cursor-pointer"
                        />
                      </th>
                      <th className="py-2.5 px-3">Position &amp; Employer</th>
                      <th className="py-2.5 px-3">Location / Portal</th>
                      <th className="py-2.5 px-3">Match</th>
                      <th className="py-2.5 px-3">Status</th>
                      <th className="py-2.5 px-3 whitespace-nowrap">Date &amp; Time</th>
                      <th className="py-2.5 px-3 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--border)]">
                    {apps.map((a) => {
                      const checked = selectAllMatching || selectedIds.has(a.id);
                      const isSelectedDetail = detail?.application?.id === a.id;
                      return (
                        <tr
                          key={a.id}
                          onClick={() => inspect(a.id)}
                          className={`cursor-pointer transition hover:bg-[var(--surface-muted)]/60 ${
                            isSelectedDetail ? "bg-teal-500/10" : checked ? "bg-teal-500/5" : ""
                          }`}
                        >
                          <td className="py-2.5 px-3 align-middle" onClick={(e) => e.stopPropagation()}>
                            <input
                              type="checkbox"
                              checked={checked}
                              onChange={() => toggleSelect(a.id)}
                              aria-label={`Select ${a.position_title}`}
                              className="h-4 w-4 rounded border-border accent-teal-600 cursor-pointer"
                            />
                          </td>
                          <td className="py-2.5 px-3 align-middle max-w-[260px]">
                            <div className="font-semibold text-[var(--fg)] truncate" title={a.position_title}>
                              {a.position_title}
                            </div>
                            <div className="text-[11px] text-[var(--fg-muted)] truncate">
                              {a.employer_name}
                              {a.application_reference && (
                                <> · <span className="font-mono text-emerald-600 dark:text-emerald-400">{a.application_reference}</span></>
                              )}
                            </div>
                          </td>
                          <td className="py-2.5 px-3 align-middle text-[11px] text-[var(--fg-muted)] max-w-[160px]">
                            <div className="truncate">{a.country || "Global"}</div>
                            <div className="truncate opacity-80">{a.source_portal}</div>
                          </td>
                          <td className="py-2.5 px-3 align-middle font-semibold">
                            {a.match_score}%
                          </td>
                          <td className="py-2.5 px-3 align-middle whitespace-nowrap">
                            <span className={`badge ${statusColor(a.status)}`}>{a.status}</span>
                          </td>
                          <td className="py-2.5 px-3 align-middle whitespace-nowrap text-[11px] text-[var(--fg-muted)]">
                            <div>{formatDateTime(a.submitted_at || a.updated_at || a.prepared_at || a.discovered_at)}</div>
                            <div className="text-[10px] opacity-75">
                              {a.submitted_at ? "Submitted" : a.updated_at ? "Updated" : "Prepared"}
                            </div>
                          </td>
                          <td className="py-2.5 px-3 align-middle text-right whitespace-nowrap" onClick={(e) => e.stopPropagation()}>
                            <div className="inline-flex items-center gap-1.5">
                              {(a.status === "ready_for_review" || a.status === "pending_approval" || a.status === "failed" || a.status === "submission_uncertain") && (
                                <button
                                  type="button"
                                  onClick={() => approveAndSubmit(a.id)}
                                  className="btn-primary !px-2 !py-1 text-[11px] inline-flex items-center gap-1"
                                >
                                  <RotateCcw className="w-3 h-3" /> {a.status === "failed" || a.status === "submission_uncertain" ? "Retry" : "Submit"}
                                </button>
                              )}
                              <button
                                type="button"
                                onClick={() => deleteSingle(a.id)}
                                title="Delete application"
                                className="p-1.5 rounded hover:bg-rose-500/10 text-[var(--fg-muted)] hover:text-rose-500 transition"
                              >
                                <Trash2 className="w-3.5 h-3.5" />
                              </button>
                            </div>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>

              {/* Pagination Footer */}
              <div className="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5 border-t border-[var(--border)] bg-[var(--surface-muted)]/40 text-xs text-[var(--fg-muted)]">
                <span>
                  Showing <strong>{(page - 1) * pageSize + 1}</strong>–<strong>{Math.min(page * pageSize, total)}</strong> of{" "}
                  <strong>{total}</strong> {filter ? `"${filter}" ` : ""}applications
                </span>
                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    disabled={page <= 1}
                    onClick={() => {
                      setSelectedIds(new Set());
                      setSelectAllMatching(false);
                      setPage((p) => Math.max(1, p - 1));
                    }}
                    className="btn-secondary !py-1 !px-2 text-xs disabled:opacity-40"
                  >
                    <ChevronLeft className="w-3.5 h-3.5" />
                  </button>
                  <span className="px-2">
                    Page <strong>{page}</strong> / {totalPages}
                  </span>
                  <button
                    type="button"
                    disabled={page >= totalPages}
                    onClick={() => {
                      setSelectedIds(new Set());
                      setSelectAllMatching(false);
                      setPage((p) => Math.min(totalPages, p + 1));
                    }}
                    className="btn-secondary !py-1 !px-2 text-xs disabled:opacity-40"
                  >
                    <ChevronRight className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </>
          )}
        </div>

        {/* Evidence & Interview Prep Inspector */}
        <div className="card p-4 space-y-4">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><FileCheck2 className="w-4 h-4 text-teal-500" /> Verification Evidence &amp; Audit</h2>
          {!detail ? (
            <div className="text-xs text-[var(--fg-muted)]">Click any row in the table to inspect Auditor verdict, confirmation screenshots, reference receipts, and interview prep.</div>
          ) : (
            <div className="space-y-3 text-xs">
              <div className="p-2.5 rounded bg-[var(--surface-muted)] space-y-1">
                <div><strong>Status:</strong> <span className={`badge ${statusColor(detail.application.status)}`}>{detail.application.status}</span></div>
                <div><strong>Date &amp; Time:</strong> {formatDateTime(detail.application.submitted_at || detail.application.updated_at || detail.application.prepared_at || detail.application.discovered_at)}</div>
                <div><strong>Auditor Verdict:</strong> {detail.application.auditor_verdict}</div>
                {detail.application.auditor_notes && <div className="text-[var(--fg-muted)]">{detail.application.auditor_notes}</div>}
                {detail.application.application_reference && <div><strong>Reference:</strong> <span className="font-mono text-emerald-500">{detail.application.application_reference}</span></div>}
              </div>

              <div>
                <div className="font-semibold uppercase text-[10px] text-[var(--fg-muted)] mb-1">Captured Evidence ({(detail.evidence || []).length})</div>
                {(detail.evidence || []).length === 0 ? (
                  <div className="text-[var(--fg-muted)]">No submission confirmation evidence captured yet.</div>
                ) : (
                  detail.evidence.map((ev: any) => (
                    <div key={ev.id} className="p-2 rounded bg-[var(--surface-muted)] mb-1.5">
                      <div className="font-semibold">{ev.evidence_type}</div>
                      <div className="text-[var(--fg-muted)]">{ev.summary}</div>
                      {ev.verbatim_text && <div className="mt-1 font-mono text-[11px] line-clamp-3">{ev.verbatim_text}</div>}
                    </div>
                  ))
                )}
              </div>

              <button onClick={() => generatePrep(detail.application.id)} disabled={busy} className="btn-secondary w-full flex items-center justify-center gap-1.5">
                <MessageSquarePlus className="w-3.5 h-3.5" /> Generate Interview Prep Brief
              </button>

              {prep && (
                <div className="p-3 rounded bg-teal-500/10 border border-teal-500/30 space-y-2">
                  {prep.company_brief && (
                    <div>
                      <div className="font-semibold text-teal-600 dark:text-teal-400">Role &amp; Company Brief</div>
                      <div className="text-[11px] text-[var(--fg-muted)] mt-0.5">{prep.company_brief}</div>
                    </div>
                  )}
                  <div className="font-semibold text-teal-600 dark:text-teal-400">Technical Questions</div>
                  <ul className="list-disc pl-4 space-y-1">
                    {(prep.technical_questions || []).map((q: string, i: number) => <li key={i}>{q}</li>)}
                  </ul>
                  <div className="font-semibold text-teal-600 dark:text-teal-400 pt-1">Behavioral Questions</div>
                  <ul className="list-disc pl-4 space-y-1">
                    {(prep.behavioral_questions || []).map((q: string, i: number) => <li key={i}>{q}</li>)}
                  </ul>
                  {Array.isArray(prep.gap_mitigation_notes) && prep.gap_mitigation_notes.length > 0 && (
                    <div>
                      <div className="font-semibold text-teal-600 dark:text-teal-400 pt-1">Gap Mitigation Notes</div>
                      <ul className="list-disc pl-4 space-y-1">
                        {prep.gap_mitigation_notes.map((n: string, i: number) => <li key={i}>{n}</li>)}
                      </ul>
                    </div>
                  )}
                </div>
              )}

              <div>
                <div className="font-semibold uppercase text-[10px] text-[var(--fg-muted)] mb-1">Lifecycle Audit Trail</div>
                <div className="space-y-1 max-h-40 overflow-y-auto">
                  {(detail.events || []).map((ev: any) => (
                    <div key={ev.id} className="text-[11px] text-[var(--fg-muted)]">
                      {formatDateTime(ev.created_at)} · <strong>{ev.to_status}</strong> ({ev.actor}): {ev.message}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
