"use client";

import React, { useEffect, useState } from "react";
import { Ban, CheckCircle2, CheckSquare, Download, FileCheck2, MessageSquarePlus, RotateCcw, ShieldCheck, Square, Trash2, XCircle } from "lucide-react";
import { CardGridSkeleton, SmartPreloader } from "@/components/Skeletons";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, exportReportURL, formatDateTime, statusColor } from "@/lib/api";

export default function ApplicationsPage() {
  const [apps, setApps] = useState<any[]>([]);
  const [approvals, setApprovals] = useState<any[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [detail, setDetail] = useState<any>(null);
  const [prep, setPrep] = useState<any>(null);
  const [filter, setFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [busyLabel, setBusyLabel] = useState("Processing…");
  const [busySub, setBusySub] = useState("");
  const [notice, setNotice] = useState("");

  const load = async () => {
    try {
      const [aRes, apRes] = await Promise.all([
        apiFetch<{ applications: any[] }>(`/api/applications${filter ? `?status=${filter}` : ""}`).catch(() => ({ applications: [] })),
        apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] })),
      ]);
      const list = aRes.applications || [];
      setApps(list);
      setApprovals(apRes.approvals || []);
      // Keep selection restricted to currently visible applications
      const visible = new Set(list.map((x) => x.id));
      setSelectedIds((prev) => new Set(Array.from(prev).filter((id) => visible.has(id))));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    setLoading(true);
    load();
  }, [filter]);

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const allSelected = apps.length > 0 && selectedIds.size === apps.length;
  const toggleSelectAll = () => {
    if (allSelected) {
      setSelectedIds(new Set());
    } else {
      setSelectedIds(new Set(apps.map((a) => a.id)));
    }
  };

  const runBulkAction = async (action: "retry" | "withdraw" | "delete") => {
    const ids = Array.from(selectedIds);
    if (ids.length === 0) return;
    if (action === "delete" && !window.confirm(`Permanently delete ${ids.length} selected application(s)?`)) {
      return;
    }
    setNotice("");
    setBusyLabel(
      action === "delete"
        ? `Deleting ${ids.length} application(s)…`
        : action === "retry"
          ? `Retrying ${ids.length} application(s)…`
          : `Withdrawing ${ids.length} application(s)…`
    );
    setBusySub(
      action === "retry"
        ? "Dispatching selected applications into the 4-slot Playwright & Gmail Auto-OTP recovery engine"
        : "Updating your private applications ledger"
    );
    setBusy(true);
    try {
      const res = await apiFetch<any>("/api/applications/bulk", {
        method: "POST",
        body: JSON.stringify({ action, application_ids: ids }),
      });
      const count = res?.affected ?? res?.queued ?? ids.length;
      const msg =
        action === "delete"
          ? `Deleted ${count} application(s).`
          : action === "retry"
            ? `Queued ${count} application(s) for live retry & verification.`
            : `Marked ${count} application(s) as withdrawn.`;
      setNotice(msg);
      emitToast({
        title: action === "delete" ? "Applications Deleted" : action === "retry" ? "Retry Dispatched" : "Applications Withdrawn",
        message: msg,
        variant: action === "delete" ? "warning" : "success",
      });
      if (action === "delete" && detail?.application?.id && selectedIds.has(detail.application.id)) {
        setDetail(null);
        setPrep(null);
      }
      setSelectedIds(new Set());
      await load();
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
      await load();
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
      emitToast({ title: "Application Deleted", message: "Removed from your applications list.", variant: "warning" });
      await load();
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
      await load();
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

  return (
    <div className="space-y-6">
      <SmartPreloader open={busy} title={busyLabel} subtitle={busySub} />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Applications & Approval Gates</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Verifiable submission tracking with multi-select bulk retry/withdraw/delete, Auditor receipts, and interview prep.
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
          <select className="input-field !w-52 text-xs" value={filter} onChange={(e) => setFilter(e.target.value)}>
            <option value="">All Statuses</option>
            {["draft", "ready_for_review", "pending_approval", "submitting", "submitted", "submission_uncertain", "failed", "interview", "offer", "rejected", "withdrawn"].map((st) => (
              <option key={st} value={st}>{st}</option>
            ))}
          </select>
        </div>
      </div>

      {notice && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{notice}</div>}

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

      {/* Multi-Select Bulk Action Toolbar */}
      {apps.length > 0 && (
        <div className="card p-3 flex flex-wrap items-center justify-between gap-3 bg-[var(--surface)]">
          <div className="flex items-center gap-2.5 text-xs">
            <button
              type="button"
              onClick={toggleSelectAll}
              className="btn-secondary !py-1 !px-2.5 text-xs flex items-center gap-1.5"
            >
              {allSelected ? <CheckSquare className="w-3.5 h-3.5 text-teal-500" /> : <Square className="w-3.5 h-3.5" />}
              {allSelected ? "Deselect All" : `Select All (${apps.length})`}
            </button>
            <span className="text-[var(--fg-muted)]">
              {selectedIds.size > 0 ? <strong>{selectedIds.size} selected</strong> : "Select applications to retry, withdraw, or delete"}
            </span>
          </div>
          {selectedIds.size > 0 && (
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                disabled={busy}
                onClick={() => runBulkAction("retry")}
                className="btn-primary !py-1 !px-2.5 text-xs flex items-center gap-1"
              >
                <RotateCcw className="w-3.5 h-3.5" /> Retry Selected ({selectedIds.size})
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
                <Trash2 className="w-3.5 h-3.5" /> Delete ({selectedIds.size})
              </button>
            </div>
          )}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div className="lg:col-span-2 space-y-2.5">
          {loading ? (
            <CardGridSkeleton count={5} />
          ) : apps.length === 0 ? (
            <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">No applications recorded yet for your account.</div>
          ) : (
            apps.map((a) => {
              const checked = selectedIds.has(a.id);
              return (
                <div
                  key={a.id}
                  onClick={() => inspect(a.id)}
                  className={`card p-4 cursor-pointer hover:border-teal-500 transition ${detail?.application?.id === a.id ? "border-teal-500" : ""} ${checked ? "ring-1 ring-teal-500/60 bg-teal-500/5" : ""}`}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-start gap-3">
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={() => toggleSelect(a.id)}
                        onClick={(e) => e.stopPropagation()}
                        aria-label={`Select ${a.position_title}`}
                        className="mt-1 h-4 w-4 rounded border-border accent-teal-600 cursor-pointer"
                      />
                      <div>
                        <div className="font-semibold text-sm">{a.position_title} — {a.employer_name}</div>
                        <div className="text-xs text-[var(--fg-muted)] mt-0.5">
                          {a.country || "Global"} · Portal: {a.source_portal} · Match: <strong>{a.match_score}%</strong>
                          {a.application_reference && <> · Ref: <span className="font-mono text-emerald-500">{a.application_reference}</span></>}
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center gap-2" onClick={(e) => e.stopPropagation()}>
                      <span className={`badge ${statusColor(a.status)}`}>{a.status}</span>
                      {(a.status === "ready_for_review" || a.status === "pending_approval" || a.status === "failed" || a.status === "submission_uncertain") && (
                        <button onClick={() => approveAndSubmit(a.id)} className="btn-primary !px-2.5 !py-1 text-xs flex items-center gap-1">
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
                  </div>
                </div>
              );
            })
          )}
        </div>

        {/* Evidence & Interview Prep Inspector */}
        <div className="card p-4 space-y-4">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><FileCheck2 className="w-4 h-4 text-teal-500" /> Verification Evidence & Audit</h2>
          {!detail ? (
            <div className="text-xs text-[var(--fg-muted)]">Select an application to inspect Auditor verdict, confirmation screenshots, reference receipts, and interview prep.</div>
          ) : (
            <div className="space-y-3 text-xs">
              <div className="p-2.5 rounded bg-[var(--surface-muted)] space-y-1">
                <div><strong>Status:</strong> <span className={`badge ${statusColor(detail.application.status)}`}>{detail.application.status}</span></div>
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
