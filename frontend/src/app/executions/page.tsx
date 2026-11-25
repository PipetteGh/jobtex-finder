"use client";

import React, { useEffect, useState } from "react";
import { RefreshCw, Search, Terminal } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function ToolExecutionsPage() {
  const [items, setItems] = useState<any[]>([]);
  const [search, setSearch] = useState("");
  const [sourceFilter, setSourceFilter] = useState("");

  const load = async () => {
    const res = await apiFetch<{ executions: any[] }>("/api/executions").catch(() => ({ executions: [] }));
    setItems(res.executions || []);
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 6000);
    return () => clearInterval(t);
  }, []);

  const filtered = items.filter((it) => {
    if (sourceFilter && it.source !== sourceFilter) return false;
    if (!search.trim()) return true;
    const q = search.toLowerCase();
    return (
      String(it.actor || "").toLowerCase().includes(q) ||
      String(it.tool || "").toLowerCase().includes(q) ||
      String(it.summary || "").toLowerCase().includes(q)
    );
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Terminal className="w-5 h-5" /> Tool Execution Ledger
          </h1>
          <p className="text-sm text-muted-foreground">
            Unified real-time audit trail of autonomous worker runs, Playwright browser actions, and runtime skill invocations.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      <div className="card p-4 space-y-4">
        <div className="flex flex-wrap gap-2.5 items-center">
          <div className="relative flex-1 min-w-[220px]">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-muted-foreground" />
            <Input className="pl-9 h-9 text-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Filter by worker, tool, skill, or target URL…" />
          </div>
          <select className="input-field !w-48 text-xs" value={sourceFilter} onChange={(e) => setSourceFilter(e.target.value)}>
            <option value="">All Sources ({items.length})</option>
            <option value="worker_run">Worker Runs</option>
            <option value="playwright_browser">Playwright Browser</option>
            <option value="skill_runtime">Skill Runtime</option>
          </select>
        </div>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Source</TableHead>
              <TableHead>Actor / Worker</TableHead>
              <TableHead>Tool / Action</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Summary / Target</TableHead>
              <TableHead>Timestamp</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-muted-foreground py-8 text-xs">
                  No tool executions match the current filter.
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((it) => (
                <TableRow key={`${it.source}-${it.id}`}>
                  <TableCell><Badge variant="secondary" className="text-[10px] font-mono">{it.source}</Badge></TableCell>
                  <TableCell className="font-mono text-xs">{it.actor || "system"}</TableCell>
                  <TableCell className="font-mono text-xs font-medium">{it.tool}</TableCell>
                  <TableCell><span className={`badge ${statusColor(it.status)}`}>{it.status}</span></TableCell>
                  <TableCell className="text-xs max-w-md truncate">{it.error || it.summary || "—"}</TableCell>
                  <TableCell className="text-xs text-muted-foreground whitespace-nowrap">{formatDateTime(it.timestamp)}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
