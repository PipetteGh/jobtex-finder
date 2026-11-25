"use client";

import React, { useEffect, useState } from "react";
import { Globe, Plus, Search } from "lucide-react";
import { apiFetch, statusColor } from "@/lib/api";

export default function PortalsPage() {
  const [portals, setPortals] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [q, setQ] = useState("");
  const [country, setCountry] = useState("");
  const [support, setSupport] = useState("");
  const [newName, setNewName] = useState("");
  const [newURL, setNewURL] = useState("");
  const [newCountry, setNewCountry] = useState("Germany");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const p = new URLSearchParams();
    if (q) p.set("q", q);
    if (country) p.set("country", country);
    if (support) p.set("support", support);
    const res = await apiFetch<{ portals: any[]; total: number }>(`/api/portals?${p.toString()}`).catch(() => ({ portals: [], total: 0 }));
    setPortals(res.portals || []);
    setTotal(res.total || 0);
  };

  useEffect(() => {
    load();
  }, [support]);

  const addPortal = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/portals", {
        method: "POST",
        body: JSON.stringify({ name: newName, base_url: newURL, country: newCountry, region: "Custom", categories: ["Custom"] }),
      });
      setNewName("");
      setNewURL("");
      setMsg("Custom recruitment portal added.");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const togglePortal = async (id: string, isEnabled: boolean) => {
    await apiFetch(`/api/portals/${id}`, { method: "PUT", body: JSON.stringify({ is_enabled: !isEnabled }) });
    await load();
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Global Job Portals Directory ({total})</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            200+ reputable worldwide recruitment platforms honestly classified by API, browser automation, and assisted workflow support.
          </p>
        </div>
        <button onClick={() => apiFetch("/api/portals/discover", { method: "POST" }).then(load)} className="btn-secondary text-xs flex items-center gap-1.5">
          <Globe className="w-4 h-4" /> Sync Portal Registry
        </button>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      <form onSubmit={addPortal} className="card p-4 grid grid-cols-1 md:grid-cols-4 gap-3 items-end">
        <input className="input-field text-xs" value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="Portal Name" required />
        <input className="input-field text-xs font-mono" value={newURL} onChange={(e) => setNewURL(e.target.value)} placeholder="https://careers.employer.de/" required />
        <input className="input-field text-xs" value={newCountry} onChange={(e) => setNewCountry(e.target.value)} placeholder="Country" />
        <button type="submit" className="btn-primary text-xs flex items-center justify-center gap-1"><Plus className="w-3.5 h-3.5" /> Add Portal</button>
      </form>

      <div className="flex flex-wrap gap-3">
        <div className="relative flex-1 min-w-[200px]">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-[var(--fg-muted)]" />
          <input className="input-field !pl-9 text-xs" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search portals…" />
        </div>
        <input className="input-field !w-44 text-xs" value={country} onChange={(e) => setCountry(e.target.value)} placeholder="Country / Region" />
        <select className="input-field !w-48 text-xs" value={support} onChange={(e) => setSupport(e.target.value)}>
          <option value="">All Support Tiers</option>
          <option value="fully_supported">Fully Supported</option>
          <option value="search_only">Search Only</option>
          <option value="manual_assisted">Manual Assisted</option>
          <option value="requires_auth">Requires Auth</option>
          <option value="requires_integration">Requires API Key</option>
        </select>
        <button onClick={load} className="btn-secondary text-xs">Filter</button>
      </div>

      <div className="card overflow-x-auto">
        <table className="w-full text-xs text-left">
          <thead className="border-b border-[var(--border)] bg-[var(--surface-muted)]">
            <tr>
              <th className="p-3">Portal</th>
              <th className="p-3">Country / Region</th>
              <th className="p-3">Automation Support</th>
              <th className="p-3">Adapter</th>
              <th className="p-3">Restrictions</th>
              <th className="p-3">Enabled</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--border)]">
            {portals.map((p) => (
              <tr key={p.id} className="hover:bg-[var(--surface-muted)]/40">
                <td className="p-3">
                  <div className="font-semibold">{p.name}</div>
                  <div className="text-[11px] font-mono text-[var(--fg-muted)]">{p.base_url}</div>
                </td>
                <td className="p-3">{p.country} · <span className="text-[var(--fg-muted)]">{p.region}</span></td>
                <td className="p-3">
                  <span className={`badge ${statusColor(p.application_auto_support)}`}>{p.application_auto_support}</span>
                </td>
                <td className="p-3 font-mono">{p.adapter_key}</td>
                <td className="p-3 text-[var(--fg-muted)] max-w-xs">{p.automation_restrictions}</td>
                <td className="p-3">
                  <button onClick={() => togglePortal(p.id, p.is_enabled)} className={`badge cursor-pointer ${p.is_enabled ? statusColor("active") : statusColor("disabled")}`}>
                    {p.is_enabled ? "Enabled" : "Disabled"}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
