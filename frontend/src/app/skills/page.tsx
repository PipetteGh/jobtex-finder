"use client";

import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  AlertTriangle,
  BarChart3,
  FileText,
  Play,
  Plug,
  Plus,
  Puzzle,
  Save,
  Search,
  ShieldAlert,
  ShieldCheck,
  SlidersHorizontal,
  Trash2,
  Upload,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { apiFetch, formatDateTime, statusColor } from "@/lib/api";

export default function SkillsAndMCPPage() {
  const [skills, setSkills] = useState<any[]>([]);
  const [stats, setStats] = useState<any[]>([]);
  const [recentCalls, setRecentCalls] = useState<any[]>([]);
  const [agentRoles, setAgentRoles] = useState<string[]>([]);
  const [gaps, setGaps] = useState<any[]>([]);
  const [mcpServers, setMcpServers] = useState<any[]>([]);
  const [mcpExecs, setMcpExecs] = useState<any[]>([]);

  // Inspector & File Editor state
  const [selectedSlug, setSelectedSlug] = useState<string>("");
  const [skillFiles, setSkillFiles] = useState<string[]>([]);
  const [activeFile, setActiveFile] = useState<string>("SKILL.md");
  const [fileContent, setFileContent] = useState<string>("");
  const [visibility, setVisibility] = useState<Record<string, boolean>>({});
  const [invokeOutput, setInvokeOutput] = useState<any>(null);

  // Create new skill modal/drawer state
  const [showCreate, setShowCreate] = useState(false);
  const [newSlug, setNewSlug] = useState("");
  const [newName, setNewName] = useState("");
  const [newDesc, setNewDesc] = useState("");
  const [newBody, setNewBody] = useState("# Playbook\n\nDescribe the operational rules, verification checks, and safety boundaries for this skill.\n");

  // Discovery & MCP forms
  const [query, setQuery] = useState("playwright");
  const [mcpName, setMcpName] = useState("");
  const [mcpURL, setMcpURL] = useState("");
  const [mcpTransport, setMcpTransport] = useState("http");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const uploadRef = useRef<HTMLInputElement>(null);

  const load = async () => {
    const [sk, st, gp, ms, me] = await Promise.all([
      apiFetch<{ skills: any[] }>("/api/skills").catch(() => ({ skills: [] })),
      apiFetch<{ stats: any[]; recent: any[]; agent_roles: string[] }>("/api/skills/stats").catch(() => ({ stats: [], recent: [], agent_roles: [] })),
      apiFetch<{ gaps: any[] }>("/api/skills/gaps").catch(() => ({ gaps: [] })),
      apiFetch<{ servers: any[] }>("/api/mcp/servers").catch(() => ({ servers: [] })),
      apiFetch<{ executions: any[] }>("/api/mcp/executions").catch(() => ({ executions: [] })),
    ]);
    const list = sk.skills || [];
    setSkills(list);
    setStats(st.stats || []);
    setRecentCalls(st.recent || []);
    setAgentRoles(st.agent_roles || []);
    setGaps(gp.gaps || []);
    setMcpServers(ms.servers || []);
    setMcpExecs(me.executions || []);
    if (!selectedSlug && list.length > 0) {
      const firstDisk = list.find((x: any) => x.install_status === "installed" && x.slug);
      if (firstDisk) inspectSkill(firstDisk.slug);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const inspectSkill = async (slug: string, relPath = "SKILL.md") => {
    setSelectedSlug(slug);
    setActiveFile(relPath);
    setInvokeOutput(null);
    const [fl, fc, vis] = await Promise.all([
      apiFetch<{ files: string[] }>(`/api/skills/${encodeURIComponent(slug)}/files`).catch(() => ({ files: [] })),
      apiFetch<{ content: string }>(`/api/skills/${encodeURIComponent(slug)}/file?path=${encodeURIComponent(relPath)}`).catch(() => ({ content: "" })),
      apiFetch<{ visibility: Record<string, boolean> }>(`/api/skills/${encodeURIComponent(slug)}/visibility`).catch(() => ({ visibility: {} })),
    ]);
    setSkillFiles(fl.files || []);
    setFileContent(fc.content || "");
    setVisibility(vis.visibility || {});
  };

  const openFile = async (relPath: string) => {
    if (!selectedSlug) return;
    setActiveFile(relPath);
    const fc = await apiFetch<{ content: string }>(`/api/skills/${encodeURIComponent(selectedSlug)}/file?path=${encodeURIComponent(relPath)}`).catch(() => ({ content: "" }));
    setFileContent(fc.content || "");
  };

  const saveFile = async () => {
    if (!selectedSlug) return;
    setBusy(true);
    setMsg("");
    try {
      await apiFetch(`/api/skills/${encodeURIComponent(selectedSlug)}/file`, {
        method: "PUT",
        body: JSON.stringify({ path: activeFile, content: fileContent }),
      });
      setMsg(`Saved ${selectedSlug}/${activeFile} and updated SHA-256 integrity.`);
      await load();
    } catch (err: any) {
      setMsg(`Save error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const toggleRoleVisibility = async (role: string, enabled: boolean) => {
    if (!selectedSlug) return;
    const next = { ...visibility, [role]: enabled };
    setVisibility(next);
    try {
      await apiFetch(`/api/skills/${encodeURIComponent(selectedSlug)}/visibility`, {
        method: "PUT",
        body: JSON.stringify({ visibility: { [role]: enabled } }),
      });
      setMsg(`Updated ${selectedSlug} visibility for role "${role}" -> ${enabled ? "enabled" : "disabled"}.`);
    } catch (err: any) {
      setMsg(`Visibility error: ${err.message}`);
    }
  };

  const invokeSkill = async (slug: string) => {
    setBusy(true);
    setMsg("");
    try {
      const res = await apiFetch<{ result: any }>(`/api/skills/${encodeURIComponent(slug)}/invoke`, {
        method: "POST",
        body: JSON.stringify({ agent_role: "main_brain", args: "dashboard verification run" }),
      });
      setInvokeOutput(res.result);
      setMsg(`Invoked skill "${slug}" successfully (SHA-256 verified & metered in skill_usage).`);
      await load();
    } catch (err: any) {
      setMsg(`Invoke error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const createSkill = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setMsg("");
    try {
      const res = await apiFetch<{ skill: any }>("/api/skills/create", {
        method: "POST",
        body: JSON.stringify({ slug: newSlug, name: newName || newSlug, description: newDesc, content: newBody }),
      });
      setShowCreate(false);
      setNewSlug("");
      setNewName("");
      setNewDesc("");
      setMsg(`Created new skill "${res.skill.slug}" with SHA-256 integrity.`);
      await load();
      await inspectSkill(res.skill.slug);
    } catch (err: any) {
      setMsg(`Create error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const uploadSkillFile = async (file: File) => {
    setBusy(true);
    setMsg("");
    try {
      const fd = new FormData();
      fd.append("file", file);
      const res = await apiFetch<{ skill: any }>("/api/skills/upload", { method: "POST", body: fd });
      setMsg(`Uploaded & security-verified skill "${res.skill.slug}" (${file.name}).`);
      await load();
      await inspectSkill(res.skill.slug);
    } catch (err: any) {
      setMsg(`Upload error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const deleteSkill = async (slug: string) => {
    try {
      await apiFetch(`/api/skills/${encodeURIComponent(slug)}`, { method: "DELETE" });
      if (selectedSlug === slug) {
        setSelectedSlug("");
        setSkillFiles([]);
        setFileContent("");
      }
      setMsg(`Deleted skill "${slug}".`);
      await load();
    } catch (err: any) {
      setMsg(`Delete error: ${err.message}`);
    }
  };

  const discoverSkills = async (e?: React.FormEvent, overrideQuery?: string) => {
    if (e) e.preventDefault();
    const q = overrideQuery ?? query;
    if (overrideQuery) setQuery(overrideQuery);
    setBusy(true);
    setMsg("");
    try {
      const res = await apiFetch<{ count: number }>("/api/skills/discover", {
        method: "POST",
        body: JSON.stringify({ query: q, limit: 8 }),
      });
      setMsg(`Discovered ${res.count} candidate skills from live skills.sh & GitHub registries for "${q}".`);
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
      setMsg(`Installed verified skill "${res.skill.name}" into isolated skill library.`);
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

  const callsBySlug = useMemo(() => {
    const m: Record<string, number> = {};
    for (const s of stats) m[s.slug] = s.calls;
    return m;
  }, [stats]);

  const installedSkills = useMemo(() => skills.filter((s) => s.install_status === "installed"), [skills]);
  const totalInvocations = useMemo(() => stats.reduce((acc, s) => acc + (s.calls || 0), 0), [stats]);
  const unusedCount = useMemo(() => installedSkills.filter((s) => !(callsBySlug[s.slug || s.name] > 0)).length, [installedSkills, callsBySlug]);
  const topCalls = stats[0]?.calls || 1;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Skills Library, Runtime Metering & MCP</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Manage on-disk <code>SKILL.md</code> playbooks & references, upload <code>.md</code>/<code>.zip</code> bundles, control per-agent visibility, inspect usage & skill gaps, and govern <code>skills.sh</code> + MCP integrations.
          </p>
        </div>
        <div className="flex gap-2">
          <input
            ref={uploadRef}
            type="file"
            accept=".md,.zip"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) uploadSkillFile(f);
              e.target.value = "";
            }}
          />
          <Button variant="outline" size="sm" onClick={() => uploadRef.current?.click()} disabled={busy}>
            <Upload className="w-3.5 h-3.5 mr-1.5" /> Upload .md / .zip
          </Button>
          <Button size="sm" onClick={() => setShowCreate(!showCreate)}>
            <Plus className="w-3.5 h-3.5 mr-1.5" /> New Skill
          </Button>
        </div>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      {/* Summary KPI Bar */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
        <Card size="sm">
          <CardHeader className="pb-1"><CardDescription className="text-xs">Installed Skills</CardDescription></CardHeader>
          <CardContent><div className="text-2xl font-bold text-teal-500">{installedSkills.length}</div></CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1"><CardDescription className="text-xs">Runtime Invocations</CardDescription></CardHeader>
          <CardContent><div className="text-2xl font-bold">{totalInvocations}</div></CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1"><CardDescription className="text-xs">Unused Skills</CardDescription></CardHeader>
          <CardContent><div className="text-2xl font-bold">{unusedCount}</div></CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1"><CardDescription className="text-xs">Detected Skill Gaps</CardDescription></CardHeader>
          <CardContent><div className="text-2xl font-bold text-amber-500">{gaps.length}</div></CardContent>
        </Card>
      </div>

      {/* Create Skill Drawer */}
      {showCreate && (
        <form onSubmit={createSkill} className="card p-4 space-y-3 border-teal-500/40">
          <h2 className="font-semibold text-sm">Author New On-Disk Skill Playbook</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-2.5">
            <Input value={newSlug} onChange={(e) => setNewSlug(e.target.value)} placeholder="slug (e.g. german-blue-card)" required />
            <Input value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="Display Name" />
            <Input value={newDesc} onChange={(e) => setNewDesc(e.target.value)} placeholder="Short description for agent skill index" required />
          </div>
          <Textarea value={newBody} onChange={(e) => setNewBody(e.target.value)} className="font-mono text-xs min-h-[140px]" />
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => setShowCreate(false)}>Cancel</Button>
            <Button type="submit" size="sm" disabled={busy}>Create & Pin SHA-256</Button>
          </div>
        </form>
      )}

      <Tabs defaultValue="library" className="space-y-4">
        <TabsList>
          <TabsTrigger value="library">Skill Library & Editor ({installedSkills.length})</TabsTrigger>
          <TabsTrigger value="analytics">Usage Analytics & Gaps ({totalInvocations})</TabsTrigger>
          <TabsTrigger value="discover">skills.sh & GitHub Sandbox ({skills.length})</TabsTrigger>
          <TabsTrigger value="mcp">External MCP Servers ({mcpServers.length})</TabsTrigger>
        </TabsList>

        {/* TAB 1: Library + File Browser + Editor + Per-Agent Visibility */}
        <TabsContent value="library">
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <div className="card p-3 space-y-2 max-h-[620px] overflow-y-auto">
              <div className="text-xs font-semibold uppercase text-[var(--fg-muted)] px-1">Installed On-Disk Playbooks</div>
              {installedSkills.map((s) => {
                const slug = s.slug || s.name;
                const calls = callsBySlug[slug] || 0;
                return (
                  <div
                    key={s.id}
                    onClick={() => inspectSkill(slug)}
                    className={`p-2.5 rounded-lg cursor-pointer transition border text-xs ${
                      selectedSlug === slug
                        ? "border-teal-500 bg-teal-500/10"
                        : "border-transparent bg-[var(--surface-muted)] hover:border-teal-500/40"
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold font-mono truncate">{slug}</span>
                      <Badge variant="secondary" className="text-[10px] shrink-0">{calls} calls</Badge>
                    </div>
                    <div className="text-[11px] text-[var(--fg-muted)] line-clamp-2 mt-0.5">{s.description}</div>
                  </div>
                );
              })}
            </div>

            <div className="lg:col-span-2 space-y-4">
              {!selectedSlug ? (
                <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">
                  Select a skill on the left to inspect its <code>SKILL.md</code> &amp; <code>references/</code>, test-invoke it, or configure per-agent role visibility.
                </div>
              ) : (
                <>
                  <div className="card p-4 space-y-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div>
                        <div className="font-semibold font-mono text-sm flex items-center gap-2">
                          <Puzzle className="w-4 h-4 text-teal-500" /> {selectedSlug}
                        </div>
                        <div className="flex flex-wrap gap-1.5 mt-1.5">
                          {skillFiles.filter((f) => !f.endsWith("/")).map((f) => (
                            <button
                              key={f}
                              type="button"
                              onClick={() => openFile(f)}
                              className={`px-2 py-0.5 rounded text-[11px] font-mono flex items-center gap-1 border ${
                                activeFile === f ? "border-teal-500 bg-teal-500/15 text-teal-400" : "border-[var(--border)] bg-[var(--surface-muted)]"
                              }`}
                            >
                              <FileText className="w-3 h-3" /> {f}
                            </button>
                          ))}
                        </div>
                      </div>
                      <div className="flex gap-1.5">
                        <Button variant="outline" size="sm" onClick={() => invokeSkill(selectedSlug)} disabled={busy}>
                          <Play className="w-3.5 h-3.5 mr-1 text-emerald-500" /> Test Invoke
                        </Button>
                        <Button size="sm" onClick={saveFile} disabled={busy}>
                          <Save className="w-3.5 h-3.5 mr-1" /> Save File
                        </Button>
                        <Button variant="outline" size="sm" className="text-rose-500" onClick={() => deleteSkill(selectedSlug)}>
                          <Trash2 className="w-3.5 h-3.5" />
                        </Button>
                      </div>
                    </div>

                    <Textarea
                      value={fileContent}
                      onChange={(e) => setFileContent(e.target.value)}
                      className="font-mono text-xs min-h-[260px]"
                    />

                    {invokeOutput && (
                      <div className="p-2.5 rounded-lg bg-emerald-500/10 border border-emerald-500/30 text-xs font-mono">
                        Loaded {invokeOutput.slug} ({invokeOutput.content?.length || 0} bytes · refs: {(invokeOutput.references || []).length} · SHA-256: {invokeOutput.sha256?.slice(0, 16)}…)
                      </div>
                    )}
                  </div>

                  {/* Per-Agent Role Visibility Matrix */}
                  <div className="card p-4 space-y-2.5">
                    <h3 className="font-semibold text-xs flex items-center gap-1.5 uppercase tracking-wide text-[var(--fg-muted)]">
                      <SlidersHorizontal className="w-3.5 h-3.5 text-teal-500" /> Per-Agent Role Visibility for <code>{selectedSlug}</code>
                    </h3>
                    <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 text-xs">
                      {(agentRoles.length ? agentRoles : Object.keys(visibility)).map((role) => (
                        <div key={role} className="flex items-center justify-between p-2 rounded bg-[var(--surface-muted)]">
                          <span className="font-mono text-[11px]">{role}</span>
                          <Switch
                            checked={visibility[role] !== false}
                            onCheckedChange={(checked) => toggleRoleVisibility(role, checked)}
                          />
                        </div>
                      ))}
                    </div>
                  </div>
                </>
              )}
            </div>
          </div>
        </TabsContent>

        {/* TAB 2: Usage Metering & Skill Gaps */}
        <TabsContent value="analytics" className="space-y-4">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="card p-4 space-y-3">
              <h2 className="font-semibold text-sm flex items-center gap-1.5">
                <BarChart3 className="w-4 h-4 text-teal-500" /> Runtime Skill Call Ranking
              </h2>
              {stats.length === 0 ? (
                <div className="text-xs text-[var(--fg-muted)] py-6 text-center">No skill invocations metered yet. Run a task or click Test Invoke.</div>
              ) : (
                <div className="space-y-2">
                  {stats.map((s) => (
                    <div key={s.slug} className="space-y-1 text-xs">
                      <div className="flex items-center justify-between">
                        <span className="font-mono font-semibold">{s.slug}</span>
                        <span className="text-[var(--fg-muted)]">{s.calls} calls · roles: {(s.agents || []).join(", ") || "—"}</span>
                      </div>
                      <div className="h-2 rounded-full bg-[var(--surface-muted)] overflow-hidden">
                        <div className="h-full bg-teal-500 rounded-full" style={{ width: `${Math.max(8, (s.calls / topCalls) * 100)}%` }} />
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="card p-4 space-y-3">
              <h2 className="font-semibold text-sm flex items-center gap-1.5">
                <AlertTriangle className="w-4 h-4 text-amber-500" /> Evidence-Backed Skill Gaps (Missed Requests)
              </h2>
              {gaps.length === 0 ? (
                <div className="text-xs text-[var(--fg-muted)] py-6 text-center">Zero missing-skill requests recorded. Every skill requested by workers resolved cleanly.</div>
              ) : (
                <div className="space-y-2 text-xs">
                  {gaps.map((g) => (
                    <div key={g.slug} className="p-2.5 rounded bg-[var(--surface-muted)] flex items-center justify-between gap-2">
                      <div>
                        <div className="font-mono font-semibold text-amber-400">{g.slug}</div>
                        <div className="text-[11px] text-[var(--fg-muted)]">
                          {g.misses} miss(es) · requested by {(g.agents || []).join(", ")}
                        </div>
                      </div>
                      <Button variant="outline" size="sm" className="text-xs" onClick={() => discoverSkills(undefined, g.slug)}>
                        Search skills.sh
                      </Button>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>

          <div className="card p-4 space-y-2">
            <h2 className="font-semibold text-sm">Recent Runtime Skill Invocations ({recentCalls.length})</h2>
            <div className="space-y-1.5 max-h-60 overflow-y-auto text-xs font-mono">
              {recentCalls.map((c) => (
                <div key={c.id} className="p-2 rounded bg-[var(--surface-muted)] flex flex-wrap items-center justify-between gap-2">
                  <span>
                    <strong>{c.slug}</strong> · role={c.agent_role || "system"}
                  </span>
                  <div className="flex items-center gap-2">
                    <span className={`badge ${statusColor(c.found ? "passed" : "warning")}`}>{c.found ? "loaded" : "miss"}</span>
                    <span className="text-[var(--fg-muted)]">{formatDateTime(c.created_at)}</span>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </TabsContent>

        {/* TAB 3: skills.sh & GitHub Discovery Sandbox */}
        <TabsContent value="discover" className="space-y-4">
          <form onSubmit={(e) => discoverSkills(e)} className="card p-4 flex flex-wrap gap-3 items-center">
            <div className="relative flex-1 min-w-[240px]">
              <Search className="w-4 h-4 absolute left-3 top-2.5 text-[var(--fg-muted)]" />
              <input className="input-field !pl-9 text-xs" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search skills.sh & GitHub (e.g. playwright, resume, pdf, docx, browser-use)…" />
            </div>
            <button type="submit" disabled={busy} className="btn-primary text-xs">
              {busy ? "Searching…" : "Discover Skills"}
            </button>
          </form>

          <div className="card p-4 space-y-3">
            <h2 className="font-semibold text-sm flex items-center gap-1.5"><Puzzle className="w-4 h-4 text-teal-500" /> Complete Skills Registry ({skills.length})</h2>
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
        </TabsContent>

        {/* TAB 4: External MCP Servers */}
        <TabsContent value="mcp">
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
        </TabsContent>
      </Tabs>
    </div>
  );
}
