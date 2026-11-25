"use client";

import React, { useEffect, useState } from "react";
import { Plug, Puzzle, Search, ShieldAlert, ShieldCheck, Trash2 } from "lucide-react";
import { apiFetch, statusColor } from "@/lib/api";

export default function SkillsAndMCPPage() {
  const [skills, setSkills] = useState<any[]>([]);
  const [mcpServers, setMcpServers] = useState<any[]>([]);
  const [mcpExecs, setMcpExecs] = useState<any[]>([]);
  const [query, setQuery] = useState("playwright");
  const [mcpName, setMcpName] = useState("");
  const [mcpURL, setMcpURL] = useState("");
  const [mcpTransport, setMcpTransport] = useState("http");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  const load = async () => {
    const [sk, ms, me] = await Promise.all([
      apiFetch<{ skills: any[] }>("/api/skills").catch(() => ({ skills: [] })),
      apiFetch<{ servers: any[] }>("/api/mcp/servers").catch(() => ({ servers: [] })),
      apiFetch<{ executions: any[] }>("/api/mcp/executions").catch(() => ({ executions: [] })),
    ]);
    setSkills(sk.skills || []);
    setMcpServers(ms.servers || []);
    setMcpExecs(me.executions || []);
  };

  useEffect(() => {
    load();
  }, []);

  const discoverSkills = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setMsg("");
    try {
      const res = await apiFetch<{ count: number }>("/api/skills/discover", {
        method: "POST",
        body: JSON.stringify({ query, limit: 8 }),
      });
      setMsg(`Discovered ${res.count} candidate skills from live skills.sh & GitHub registries.`);
      await load();
    } catch (err: any) {
      setMsg(`Discovery error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const reviewSkill = async (id: string) => {
    setBusy(true);
    try {
      const res = await apiFetch<{ skill: any }>(`/api/skills/${id}/review`, { method: "POST", body: JSON.stringify({}) });
      setMsg(`Sandbox review finished: security_status=${res.skill.security_status}, install_status=${res.skill.install_status}.`);
      await load();
    } catch (err: any) {
      setMsg(`Review error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const installSkill = async (id: string) => {
    setBusy(true);
    try {
      const res = await apiFetch<{ skill: any }>(`/api/skills/${id}/install`, { method: "POST" });
      setMsg(`Installed verified skill "${res.skill.name}" into isolated extension environment.`);
      await load();
    } catch (err: any) {
      setMsg(`Install error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const addMCP = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/mcp/servers", {
        method: "POST",
        body: JSON.stringify({ name: mcpName, transport: mcpTransport, endpoint_url: mcpURL, is_enabled: true }),
      });
      setMcpName("");
      setMcpURL("");
      setMsg("MCP server added.");
      await load();
    } catch (err: any) {
      setMsg(`MCP error: ${err.message}`);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Skills Discovery & MCP Integrations</h1>
        <p className="text-sm text-[var(--fg-muted)]">
          Discover capabilities from <code>skills.sh</code> & GitHub, run isolated sandbox security reviews before admin installation, and govern external MCP tool servers.
        </p>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      {/* Skills Discovery Bar */}
      <form onSubmit={discoverSkills} className="card p-4 flex flex-wrap gap-3 items-center">
        <div className="relative flex-1 min-w-[240px]">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-[var(--fg-muted)]" />
          <input className="input-field !pl-9 text-xs" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search skills.sh & GitHub (e.g. playwright, pdf, browser-use)…" />
        </div>
        <button type="submit" disabled={busy} className="btn-primary text-xs">
          {busy ? "Searching…" : "Discover Skills"}
        </button>
      </form>

      {/* Skills Registry */}
      <div className="card p-4 space-y-3">
        <h2 className="font-semibold text-sm flex items-center gap-1.5"><Puzzle className="w-4 h-4 text-teal-500" /> Skills Registry ({skills.length})</h2>
        <div className="space-y-2.5">
          {skills.map((s) => (
            <div key={s.id} className="p-3 rounded-lg bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-3 text-xs">
              <div className="space-y-0.5 max-w-2xl">
                <div className="font-semibold flex flex-wrap items-center gap-2">
                  {s.name}
                  <span className={`badge ${statusColor(s.install_status)}`}>{s.install_status}</span>
                  <span className={`badge ${statusColor(s.security_status)}`}>security: {s.security_status}</span>
                  <span className="badge bg-[var(--surface)]">{s.source_registry}</span>
                </div>
                <div className="text-[var(--fg-muted)]">{s.description}</div>
                {s.sha256_integrity && <div className="text-[10px] font-mono text-[var(--fg-muted)]">SHA-256: {s.sha256_integrity.slice(0, 24)}…</div>}
              </div>
              <div className="flex gap-1.5">
                {s.install_status === "discovered" && (
                  <button onClick={() => reviewSkill(s.id)} disabled={busy} className="btn-secondary text-xs flex items-center gap-1">
                    <ShieldAlert className="w-3.5 h-3.5" /> Sandbox Review
                  </button>
                )}
                {s.install_status === "pending_approval" && s.security_status !== "blocked" && (
                  <button onClick={() => installSkill(s.id)} disabled={busy} className="btn-primary text-xs flex items-center gap-1">
                    <ShieldCheck className="w-3.5 h-3.5" /> Approve & Install
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* MCP Servers Section */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm flex items-center gap-1.5"><Plug className="w-4 h-4 text-indigo-400" /> External MCP Servers ({mcpServers.length})</h2>
          <form onSubmit={addMCP} className="space-y-2 text-xs">
            <div className="grid grid-cols-3 gap-2">
              <input className="input-field" value={mcpName} onChange={(e) => setMcpName(e.target.value)} placeholder="Server Name" required />
              <select className="input-field" value={mcpTransport} onChange={(e) => setMcpTransport(e.target.value)}>
                <option value="http">Streamable HTTP</option>
                <option value="sse">Legacy SSE</option>
                <option value="stdio">Stdio</option>
              </select>
              <button type="submit" className="btn-primary">Add MCP</button>
            </div>
            <input className="input-field font-mono" value={mcpURL} onChange={(e) => setMcpURL(e.target.value)} placeholder="https://mcp.example.com/mcp" required />
          </form>
          <div className="space-y-2 pt-2">
            {mcpServers.map((m) => (
              <div key={m.id} className="p-2.5 rounded bg-[var(--surface-muted)] flex items-center justify-between text-xs">
                <div>
                  <div className="font-semibold">{m.name} <span className={`badge ml-1 ${statusColor(m.health_status)}`}>{m.health_status}</span></div>
                  <div className="font-mono text-[11px] text-[var(--fg-muted)]">{m.transport} · {m.endpoint_url}</div>
                </div>
                <div className="flex gap-1.5">
                  <button onClick={() => apiFetch(`/api/mcp/servers/${m.id}/discover`, { method: "POST" }).then(load)} className="btn-secondary !px-2 !py-1 text-xs">Discover</button>
                  <button onClick={() => apiFetch(`/api/mcp/servers/${m.id}`, { method: "DELETE" }).then(load)} className="btn-secondary !px-2 !py-1 text-rose-500"><Trash2 className="w-3.5 h-3.5" /></button>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Audited MCP Tool Executions ({mcpExecs.length})</h2>
          <div className="space-y-2 max-h-72 overflow-y-auto text-xs">
            {mcpExecs.length === 0 ? (
              <div className="text-[var(--fg-muted)] py-6 text-center">All MCP tool outputs are automatically framed as untrusted data and logged here.</div>
            ) : (
              mcpExecs.map((ex) => (
                <div key={ex.id} className="p-2 rounded bg-[var(--surface-muted)]">
                  <div className="font-semibold">{ex.server_name} :: {ex.tool_name} ({ex.duration_ms}ms)</div>
                  <div className="text-[11px] text-[var(--fg-muted)] truncate">{ex.result_summary}</div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
