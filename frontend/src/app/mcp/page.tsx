"use client";

import React, { useEffect, useState } from "react";
import { Plug, Plus, RefreshCw, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function MCPPage() {
  const [servers, setServers] = useState<any[]>([]);
  const [execs, setExecs] = useState<any[]>([]);
  const [name, setName] = useState("");
  const [url, setUrl] = useState("");
  const [transport, setTransport] = useState("http");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const [ms, me] = await Promise.all([
      apiFetch<{ servers: any[] }>("/api/mcp/servers").catch(() => ({ servers: [] })),
      apiFetch<{ executions: any[] }>("/api/mcp/executions").catch(() => ({ executions: [] })),
    ]);
    setServers(ms.servers || []);
    setExecs(me.executions || []);
  };

  useEffect(() => {
    load();
  }, []);

  const addServer = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/mcp/servers", {
        method: "POST",
        body: JSON.stringify({ name, transport, endpoint_url: url, is_enabled: true }),
      });
      setName("");
      setUrl("");
      setMsg("MCP server added with SSRF egress validation.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Plug className="w-5 h-5" /> Model Context Protocol (MCP) Servers
          </h1>
          <p className="text-sm text-muted-foreground">
            Connect Streamable HTTP, SSE, or Stdio MCP tool servers with per-tool governance and untrusted output framing.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      <form onSubmit={addServer} className="card p-4 space-y-3">
        <div className="text-sm font-medium flex items-center gap-1.5"><Plus className="w-4 h-4" /> Register External MCP Server</div>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-2.5">
          <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Server Name (e.g. Company Research MCP)" required />
          <select className="input-field text-xs" value={transport} onChange={(e) => setTransport(e.target.value)}>
            <option value="http">Streamable HTTP</option>
            <option value="sse">Legacy SSE</option>
            <option value="stdio">Stdio Subprocess</option>
          </select>
          <Input className="font-mono text-xs" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://mcp.example.com/mcp" required />
          <Button type="submit">Add MCP Server</Button>
        </div>
      </form>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Configured Servers ({servers.length})</h2>
          {servers.length === 0 ? (
            <div className="text-xs text-muted-foreground py-6 text-center">No external MCP servers configured yet.</div>
          ) : (
            <div className="space-y-2">
              {servers.map((m) => (
                <div key={m.id} className="p-3 rounded-lg border border-border flex items-center justify-between gap-2 text-xs">
                  <div>
                    <div className="font-semibold flex items-center gap-2">
                      {m.name}
                      <span className={`badge ${statusColor(m.health_status)}`}>{m.health_status}</span>
                    </div>
                    <div className="font-mono text-[11px] text-muted-foreground mt-0.5">{m.transport} · {m.endpoint_url}</div>
                  </div>
                  <div className="flex gap-1.5">
                    <Button variant="outline" size="sm" onClick={() => apiFetch(`/api/mcp/servers/${m.id}/discover`, { method: "POST" }).then(load)}>Discover</Button>
                    <Button variant="ghost" size="icon-sm" className="text-destructive" onClick={() => apiFetch(`/api/mcp/servers/${m.id}`, { method: "DELETE" }).then(load)}>
                      <Trash2 className="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Audited MCP Tool Executions ({execs.length})</h2>
          {execs.length === 0 ? (
            <div className="text-xs text-muted-foreground py-6 text-center">All MCP tool responses are framed in cryptographic untrusted-data boundaries and audited here.</div>
          ) : (
            <div className="space-y-2 max-h-80 overflow-y-auto text-xs">
              {execs.map((ex) => (
                <div key={ex.id} className="p-2.5 rounded-lg bg-muted">
                  <div className="font-semibold">{ex.server_name} :: {ex.tool_name} ({ex.duration_ms}ms)</div>
                  <div className="text-[11px] text-muted-foreground truncate">{ex.result_summary}</div>
                  <div className="text-[10px] text-muted-foreground mt-0.5">{formatDateTime(ex.created_at)}</div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
