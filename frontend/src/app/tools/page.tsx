"use client";

import React, { useEffect, useState } from "react";
import { RefreshCw, Search, Wrench } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { apiFetch, formatDateTime } from "@/lib/api";

export default function ToolsPage() {
  const [tools, setTools] = useState<any[]>([]);
  const [search, setSearch] = useState("");
  const [cat, setCat] = useState("");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const res = await apiFetch<{ tools: any[] }>("/api/tools").catch(() => ({ tools: [] }));
    setTools(res.tools || []);
  };

  useEffect(() => {
    load();
  }, []);

  const updatePolicy = async (toolKey: string, patch: { enabled?: boolean; require_approval?: boolean }) => {
    setMsg("");
    try {
      await apiFetch(`/api/tools/${encodeURIComponent(toolKey)}`, {
        method: "PUT",
        body: JSON.stringify(patch),
      });
      setMsg(`Updated tool policy for ${toolKey}.`);
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const categories = Array.from(new Set(tools.map((t) => t.category)));
  const filtered = tools.filter((t) => {
    if (cat && t.category !== cat) return false;
    if (!search.trim()) return true;
    const q = search.toLowerCase();
    return t.name.toLowerCase().includes(q) || t.tool_key.toLowerCase().includes(q) || t.description.toLowerCase().includes(q);
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <Wrench className="w-5 h-5" /> Tools Governance &amp; Usage
          </h1>
          <p className="text-sm text-muted-foreground">
            Control built-in Jobtex-Finder agent capabilities, approval gates, and live invocation telemetry.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      {msg && <div className="card p-3 text-xs bg-muted">{msg}</div>}

      <div className="flex flex-wrap gap-2.5 items-center">
        <div className="relative flex-1 min-w-[220px]">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-muted-foreground" />
          <Input className="pl-9 h-9 text-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search built-in tools…" />
        </div>
        <select className="input-field !w-48 text-xs" value={cat} onChange={(e) => setCat(e.target.value)}>
          <option value="">All Categories ({tools.length})</option>
          {categories.map((c) => (
            <option key={c} value={c}>{c}</option>
          ))}
        </select>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3.5">
        {filtered.map((t) => (
          <div key={t.tool_key} className="card p-4 flex flex-col justify-between gap-3">
            <div className="space-y-1.5">
              <div className="flex items-start justify-between gap-2">
                <div>
                  <div className="font-semibold text-sm">{t.name}</div>
                  <div className="font-mono text-[11px] text-muted-foreground">{t.tool_key}</div>
                </div>
                <Badge variant="secondary" className="text-[10px]">{t.category}</Badge>
              </div>
              <p className="text-xs text-muted-foreground">{t.description}</p>
            </div>

            <div className="pt-2.5 border-t border-border space-y-2 text-xs">
              <div className="flex items-center justify-between text-[11px] text-muted-foreground">
                <span>Invocations: <strong className="text-foreground">{t.invocation_count}</strong></span>
                <span>{t.last_invoked_at ? formatDateTime(t.last_invoked_at) : "Never invoked"}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-xs">Enabled</span>
                <Switch checked={!!t.enabled} onCheckedChange={(v) => updatePolicy(t.tool_key, { enabled: v })} />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-xs">Require Human Approval</span>
                <Switch checked={!!t.require_approval} onCheckedChange={(v) => updatePolicy(t.tool_key, { require_approval: v })} />
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
