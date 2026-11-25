"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle2, ClipboardList, RefreshCw, XCircle } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function ApprovalsPage() {
  const [approvals, setApprovals] = useState<any[]>([]);
  const [statusFilter, setStatusFilter] = useState("all");
  const [msg, setMsg] = useState("");

  const load = async (st = statusFilter) => {
    const res = await apiFetch<{ approvals: any[] }>(`/api/approvals?status=${st}`).catch(() => ({ approvals: [] }));
    setApprovals(res.approvals || []);
  };

  useEffect(() => {
    load(statusFilter);
  }, [statusFilter]);

  const decide = async (id: string, decision: "approved" | "rejected") => {
    setMsg("");
    try {
      await apiFetch(`/api/approvals/${id}/decide`, {
        method: "POST",
        body: JSON.stringify({ decision, note: `Operator ${decision} from Approval Records` }),
      });
      setMsg(`Approval request marked ${decision}.`);
      await load(statusFilter);
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <ClipboardList className="w-5 h-5" /> Approval Records &amp; Human-in-the-Loop Queue
          </h1>
          <p className="text-sm text-muted-foreground">
            Review, authorize, or reject paused application submissions, legal declarations, browser challenges, and third-party skill installations.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => load(statusFilter)}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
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
        {approvals.length === 0 ? (
          <div className="card p-8 text-center text-xs text-muted-foreground">No approval records for this filter.</div>
        ) : (
          approvals.map((ap) => (
            <div key={ap.id} className="card p-4 flex flex-wrap items-center justify-between gap-3">
              <div className="space-y-1 text-xs max-w-2xl">
                <div className="font-semibold flex flex-wrap items-center gap-2">
                  {ap.title}
                  <Badge variant="secondary" className="text-[10px]">{ap.request_type}</Badge>
                  <span className={`badge ${statusColor(ap.status)}`}>{ap.status}</span>
                </div>
                <div className="text-muted-foreground">{ap.description}</div>
                <div className="text-[11px] text-muted-foreground">
                  Created: {formatDateTime(ap.created_at)}
                  {ap.decided_at ? ` · Decided: ${formatDateTime(ap.decided_at)} (${ap.decision_note || ap.decision_source})` : ""}
                </div>
              </div>
              {ap.status === "pending" && (
                <div className="flex gap-2">
                  <Button size="sm" onClick={() => decide(ap.id, "approved")}>
                    <CheckCircle2 className="w-3.5 h-3.5 mr-1" /> Approve &amp; Execute
                  </Button>
                  <Button variant="outline" size="sm" className="text-destructive" onClick={() => decide(ap.id, "rejected")}>
                    <XCircle className="w-3.5 h-3.5 mr-1" /> Reject
                  </Button>
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
}
