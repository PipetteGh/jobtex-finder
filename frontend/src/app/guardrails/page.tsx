"use client";

import React, { useEffect, useState } from "react";
import { Plus, ShieldAlert, Trash2 } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { apiFetch, statusColor } from "@/lib/api";

export default function GuardrailsPage() {
  const [rules, setRules] = useState<any[]>([]);
  const [name, setName] = useState("");
  const [scope, setScope] = useState("application");
  const [pattern, setPattern] = useState("");
  const [action, setAction] = useState("require_approval");
  const [desc, setDesc] = useState("");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const res = await apiFetch<{ rules: any[] }>("/api/guardrails").catch(() => ({ rules: [] }));
    setRules(res.rules || []);
  };

  useEffect(() => {
    load();
  }, []);

  const createRule = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/guardrails", {
        method: "POST",
        body: JSON.stringify({ name, scope, match_pattern: pattern || "*", action, description: desc }),
      });
      setName("");
      setPattern("");
      setDesc("");
      setMsg("Guardrail interception rule created.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const toggleRule = async (id: string, enabled: boolean) => {
    await apiFetch(`/api/guardrails/${id}`, { method: "PUT", body: JSON.stringify({ enabled }) });
    await load();
  };

  const deleteRule = async (id: string) => {
    await apiFetch(`/api/guardrails/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
          <ShieldAlert className="w-5 h-5" /> Guardrail &amp; Interception Rules
        </h1>
        <p className="text-sm text-muted-foreground">
          Govern when autonomous agents pause for operator approval, block unsafe actions, or enforce legal, privacy, and SSRF boundaries.
        </p>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      <form onSubmit={createRule} className="card p-4 space-y-3">
        <div className="text-sm font-medium flex items-center gap-1.5"><Plus className="w-4 h-4" /> Add Policy Rule</div>
        <div className="grid grid-cols-1 md:grid-cols-5 gap-2.5 text-xs">
          <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Rule Name (e.g. Block Staffing Agencies)" required />
          <select className="input-field text-xs" value={scope} onChange={(e) => setScope(e.target.value)}>
            <option value="application">Application</option>
            <option value="portal">Portal / Egress</option>
            <option value="browser">Browser Automation</option>
            <option value="llm">LLM Privacy</option>
            <option value="skill">Skills Sandbox</option>
          </select>
          <Input className="font-mono text-xs" value={pattern} onChange={(e) => setPattern(e.target.value)} placeholder="Match pattern (*agency*)" />
          <select className="input-field text-xs" value={action} onChange={(e) => setAction(e.target.value)}>
            <option value="require_approval">Require Approval</option>
            <option value="block">Block</option>
            <option value="warn">Warn</option>
            <option value="allow">Allow</option>
          </select>
          <Button type="submit">Create Rule</Button>
        </div>
        <Input value={desc} onChange={(e) => setDesc(e.target.value)} placeholder="Short rationale for operators and audit logs" className="text-xs" />
      </form>

      <div className="card p-4">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Rule</TableHead>
              <TableHead>Scope</TableHead>
              <TableHead>Match Pattern</TableHead>
              <TableHead>Action</TableHead>
              <TableHead>Enabled</TableHead>
              <TableHead className="text-right">Delete</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rules.map((r) => (
              <TableRow key={r.id}>
                <TableCell className="whitespace-normal max-w-md">
                  <div className="font-medium text-xs">{r.name}</div>
                  <div className="text-[11px] text-muted-foreground leading-snug mt-0.5">{r.description}</div>
                </TableCell>
                <TableCell><Badge variant="secondary" className="text-[10px]">{r.scope}</Badge></TableCell>
                <TableCell className="font-mono text-[11px]">{r.match_pattern}</TableCell>
                <TableCell>
                  <span className={`badge ${statusColor(r.action === "block" ? "blocked" : r.action === "require_approval" ? "pending_approval" : "active")}`}>
                    {r.action}
                  </span>
                </TableCell>
                <TableCell>
                  <Switch checked={!!r.enabled} onCheckedChange={(v) => toggleRule(r.id, v)} />
                </TableCell>
                <TableCell className="text-right">
                  <Button variant="ghost" size="icon-sm" className="text-destructive" onClick={() => deleteRule(r.id)}>
                    <Trash2 className="w-3.5 h-3.5" />
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
