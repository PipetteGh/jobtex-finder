"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle2, Download, FileCheck2, MessageSquarePlus, ShieldCheck, XCircle } from "lucide-react";
import { apiFetch, exportReportURL, formatDateTime, statusColor } from "@/lib/api";

export default function ApplicationsPage() {
  const [apps, setApps] = useState<any[]>([]);
  const [approvals, setApprovals] = useState<any[]>([]);
  const [detail, setDetail] = useState<any>(null);
  const [prep, setPrep] = useState<any>(null);
  const [filter, setFilter] = useState("");
  const [notice, setNotice] = useState("");

  const load = async () => {
    const [aRes, apRes] = await Promise.all([
      apiFetch<{ applications: any[] }>(`/api/applications${filter ? `?status=${filter}` : ""}`).catch(() => ({ applications: [] })),
      apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] })),
    ]);
    setApps(aRes.applications || []);
    setApprovals(apRes.approvals || []);
  };

  useEffect(() => {
    load();
  }, [filter]);

  const inspect = async (id: string) => {
    setPrep(null);
    const res = await apiFetch(`/api/applications/${id}`).catch(() => null);
    if (res) setDetail(res);
    const p = await apiFetch(`/api/applications/${id}/interview-prep`).catch(() => null);
    if (p?.interview_prep) setPrep(p.interview_prep);
  };

  const approveAndSubmit = async (appId: string) => {
    setNotice("");
    try {
      await apiFetch(`/api/applications/${appId}/approve`, { method: "POST", body: JSON.stringify({ note: "Approved via dashboard" }) });
      setNotice("Application authorized for live Playwright submission & verification.");
      await load();
      await inspect(appId);
    } catch (err: any) {
      setNotice(`Error: ${err.message}`);
    }
  };

  const decideApproval = async (approvalId: string, decision: "approved" | "rejected") => {
    try {
      await apiFetch(`/api/approvals/${approvalId}/decide`, { method: "POST", body: JSON.stringify({ decision, note: `Operator ${decision}` }) });
      setNotice(`Approval request ${decision}.`);
      await load();
    } catch (err: any) {
      setNotice(`Error: ${err.message}`);
    }
  };

  const generatePrep = async (appId: string) => {
    const res = await apiFetch<{ interview_prep: any }>(`/api/applications/${appId}/interview-prep`, { method: "POST" });
    setPrep(res.interview_prep);
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Applications & Approval Gates</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Verifiable submission tracking with duplicate prevention, Auditor confirmation receipts, and interview preparation.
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

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div className="lg:col-span-2 space-y-2.5">
          {apps.length === 0 ? (
            <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">No applications recorded yet.</div>
          ) : (
            apps.map((a) => (
              <div key={a.id} onClick={() => inspect(a.id)} className={`card p-4 cursor-pointer hover:border-teal-500 transition ${detail?.application?.id === a.id ? "border-teal-500" : ""}`}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <div className="font-semibold text-sm">{a.position_title} — {a.employer_name}</div>
                    <div className="text-xs text-[var(--fg-muted)] mt-0.5">
                      {a.country || "Global"} · Portal: {a.source_portal} · Match: <strong>{a.match_score}%</strong>
                      {a.application_reference && <> · Ref: <span className="font-mono text-emerald-500">{a.application_reference}</span></>}
                    </div>
                  </div>
                  <div className="flex items-center gap-2" onClick={(e) => e.stopPropagation()}>
                    <span className={`badge ${statusColor(a.status)}`}>{a.status}</span>
                    {(a.status === "ready_for_review" || a.status === "pending_approval") && (
                      <button onClick={() => approveAndSubmit(a.id)} className="btn-primary !px-2.5 !py-1 text-xs">Authorize & Submit</button>
                    )}
                  </div>
                </div>
              </div>
            ))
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

              <button onClick={() => generatePrep(detail.application.id)} className="btn-secondary w-full flex items-center justify-center gap-1.5">
                <MessageSquarePlus className="w-3.5 h-3.5" /> Generate Interview Prep Brief
              </button>

              {prep && (
                <div className="p-3 rounded bg-teal-500/10 border border-teal-500/30 space-y-2">
                  <div className="font-semibold text-teal-500">Interview Prep Questions</div>
                  <ul className="list-disc pl-4 space-y-1">
                    {(prep.technical_questions || []).map((q: string, i: number) => <li key={i}>{q}</li>)}
                  </ul>
                  <div className="font-semibold text-teal-500 pt-1">Behavioral</div>
                  <ul className="list-disc pl-4 space-y-1">
                    {(prep.behavioral_questions || []).map((q: string, i: number) => <li key={i}>{q}</li>)}
                  </ul>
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
