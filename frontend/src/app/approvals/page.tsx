"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle2, ClipboardList, ExternalLink, RefreshCw, XCircle } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { CardGridSkeleton, SmartPreloader } from "@/components/Skeletons";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function ApprovalsPage() {
  const [approvals, setApprovals] = useState<any[]>([]);
  const [statusFilter, setStatusFilter] = useState("pending");
  const [otpCodes, setOtpCodes] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");

  const load = async (st = statusFilter) => {
    try {
      const res = await apiFetch<{ approvals: any[] }>(`/api/approvals?status=${st}`).catch(() => ({ approvals: [] }));
      setApprovals(res.approvals || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    setLoading(true);
    load(statusFilter);
  }, [statusFilter]);

  const decide = async (id: string, decision: "approved" | "rejected", title?: string) => {
    setMsg("");
    setBusy(true);
    try {
      await apiFetch(`/api/approvals/${id}/decide`, {
        method: "POST",
        body: JSON.stringify({ decision, note: `Operator ${decision} from Approval Records` }),
      });
      const text = decision === "approved"
        ? `Approved & dispatched application execution${title ? ` for ${title}` : ""}.`
        : `Rejected approval request${title ? ` for ${title}` : ""}.`;
      setMsg(text);
      emitToast({
        title: decision === "approved" ? "Approved & Applying" : "Request Rejected",
        message: text,
        variant: decision === "approved" ? "success" : "warning",
      });
      await load(statusFilter);
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
      emitToast({ title: "Approval Action Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const decideAll = async (decision: "approved" | "rejected") => {
    const pendingCount = approvals.filter((a) => a.status === "pending").length;
    if (pendingCount === 0) return;
    if (decision === "rejected") {
      if (typeof window !== "undefined" && !window.confirm(`Reject all ${pendingCount} pending approval request(s)? Rejected applications will be marked withdrawn and will not be re-queued.`)) {
        return;
      }
    }
    setMsg("");
    setBusy(true);
    try {
      const res = await apiFetch<{ resolved_count: number; applications: number }>("/api/approvals/decide-all", {
        method: "POST",
        body: JSON.stringify({ decision, note: `Operator bulk ${decision} all pending approvals` }),
      });
      const text = decision === "approved"
        ? `Approved all ${res.resolved_count} pending request(s) and dispatched ${res.applications} application(s) in background.`
        : `Rejected all ${res.resolved_count} pending request(s) cleanly — they will not reappear.`;
      setMsg(text);
      emitToast({
        title: decision === "approved" ? "Approved All Pending" : "Rejected All Pending",
        message: text,
        variant: decision === "approved" ? "success" : "warning",
      });
      await load(statusFilter);
    } catch (err: any) {
      setMsg(`Bulk action error: ${err.message}`);
      emitToast({ title: "Bulk Action Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const submitOtp = async (ap: any) => {
    const code = (otpCodes[ap.id] || "").trim();
    if (!code) {
      emitToast({ title: "Enter Verification Code", message: "Please paste the OTP code sent to your email first.", variant: "warning" });
      return;
    }
    setMsg("");
    setBusy(true);
    try {
      const res = await apiFetch<any>(`/api/applications/${ap.application_id}/submit-otp`, {
        method: "POST",
        body: JSON.stringify({ code, otp_session_id: ap.payload?.otp_session_id || "" }),
      });
      if (res.confirmed || res.status === "submitted") {
        const text = `Verified OTP & submitted application!${res.reference ? ` Ref: ${res.reference}` : ""}`;
        setMsg(text);
        emitToast({ title: "OTP Verified — Submitted!", message: text, variant: "success" });
      } else {
        const text = res.error || res.summary || "OTP submitted — check application status.";
        setMsg(text);
        emitToast({ title: "OTP Result", message: text, variant: res.ok ? "info" : "warning" });
      }
      await load(statusFilter);
    } catch (err: any) {
      setMsg(`OTP error: ${err.message}`);
      emitToast({ title: "OTP Submission Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const pendingCount = approvals.filter((a) => a.status === "pending").length;

  return (
    <div className="space-y-5">
      <SmartPreloader open={busy} title="Processing Approval Decision…" subtitle="Dispatching browser application worker and updating audit trail" />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <ClipboardList className="w-5 h-5" /> Approval Records &amp; Human-in-the-Loop Queue
          </h1>
          <p className="text-sm text-muted-foreground">
            Review, authorize, or reject paused application submissions, legal declarations, browser challenges, and third-party skill installations.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {pendingCount > 0 && (
            <>
              <Button size="sm" disabled={busy} onClick={() => decideAll("approved")}>
                <CheckCircle2 className="w-3.5 h-3.5 mr-1.5" /> Approve All ({pendingCount})
              </Button>
              <Button variant="outline" size="sm" disabled={busy} className="text-destructive" onClick={() => decideAll("rejected")}>
                <XCircle className="w-3.5 h-3.5 mr-1.5" /> Reject All ({pendingCount})
              </Button>
            </>
          )}
          <Button variant="outline" size="sm" onClick={() => load(statusFilter)}>
            <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
          </Button>
        </div>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      <Tabs value={statusFilter} onValueChange={setStatusFilter}>
        <TabsList>
          <TabsTrigger value="all">All Records</TabsTrigger>
          <TabsTrigger value="pending">Pending</TabsTrigger>
          <TabsTrigger value="approved">Approved</TabsTrigger>
          <TabsTrigger value="rejected">Rejected</TabsTrigger>
        </TabsList>
      </Tabs>

      <div className="space-y-2.5">
        {loading ? (
          <CardGridSkeleton count={4} />
        ) : approvals.length === 0 ? (
          <div className="card p-8 text-center text-xs text-muted-foreground">No approval records for this filter.</div>
        ) : (
          approvals.map((ap) => {
            const jobURL = ap.payload?.application_url || ap.payload?.url || "";
            const isOtp = ap.status === "pending" && (ap.request_type === "email_otp" || Boolean(ap.payload?.otp_session_id));
            return (
              <div key={ap.id} className={`card p-4 flex flex-wrap items-center justify-between gap-3 ${isOtp ? "border-2 border-teal-500 bg-teal-500/10" : ""}`}>
                <div className="space-y-1 text-xs max-w-2xl">
                  <div className="font-semibold flex flex-wrap items-center gap-2">
                    {isOtp && <Badge className="bg-teal-600 text-white text-[10px]">ACTIVE EMAIL OTP · 1 AT A TIME</Badge>}
                    {ap.title}
                    <Badge variant="secondary" className="text-[10px]">{ap.request_type}</Badge>
                    <span className={`badge ${statusColor(ap.status)}`}>{ap.status}</span>
                  </div>
                  <div className={isOtp ? "text-foreground font-medium" : "text-muted-foreground"}>{ap.description}</div>
                  {isOtp && ap.payload?.sent_at && (
                    <div className="text-[11px] text-teal-700 dark:text-teal-300 font-medium">
                      Check your email for the code sent at <strong>{ap.payload.sent_at}</strong> (other Greenhouse jobs are paused in queue until you submit this one so codes never conflict).
                    </div>
                  )}
                  <div className="text-[11px] text-muted-foreground">
                    Created: {formatDateTime(ap.created_at)}
                    {ap.decided_at ? ` · Decided: ${formatDateTime(ap.decided_at)} (${ap.decision_note || ap.decision_source})` : ""}
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  {jobURL && (
                    <a href={jobURL} target="_blank" rel="noopener noreferrer">
                      <Button variant="outline" size="sm">
                        <ExternalLink className="w-3.5 h-3.5 mr-1" /> Open Job Page
                      </Button>
                    </a>
                  )}
                  {ap.status === "pending" && (ap.request_type === "email_otp" || ap.payload?.otp_session_id) ? (
                    <div className="flex flex-wrap items-center gap-2">
                      <input
                        className="input-field !w-44 text-xs font-mono tracking-widest uppercase"
                        placeholder="Enter email OTP code"
                        value={otpCodes[ap.id] || ""}
                        onChange={(e) => setOtpCodes((prev) => ({ ...prev, [ap.id]: e.target.value }))}
                      />
                      <Button size="sm" disabled={busy} onClick={() => submitOtp(ap)}>
                        <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Verify &amp; Submit OTP
                      </Button>
                      <Button variant="outline" size="sm" disabled={busy} className="text-destructive" onClick={() => decide(ap.id, "rejected", ap.title)}>
                        <XCircle className="w-3.5 h-3.5 mr-1" /> Reject
                      </Button>
                    </div>
                  ) : ap.status === "pending" && (
                    <>
                      <Button size="sm" disabled={busy} onClick={() => decide(ap.id, "approved", ap.title)}>
                        <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Approve &amp; Apply
                      </Button>
                      <Button variant="outline" size="sm" disabled={busy} className="text-destructive" onClick={() => decide(ap.id, "rejected", ap.title)}>
                        <XCircle className="w-3.5 h-3.5 mr-1" /> Reject
                      </Button>
                    </>
                  )}
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
