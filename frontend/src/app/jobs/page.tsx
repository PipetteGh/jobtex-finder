"use client";

import React, { useEffect, useState } from "react";
import { ExternalLink, Globe, Loader2, Search, Sparkles } from "lucide-react";
import { CardGridSkeleton, SmartPreloader } from "@/components/Skeletons";
import { emitToast } from "@/components/ToastCenter";
import { apiFetch, statusColor } from "@/lib/api";

export default function JobsPage() {
  const [jobs, setJobs] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [q, setQ] = useState("");
  const [country, setCountry] = useState("");
  const [minScore, setMinScore] = useState("");
  const [searchAdapter, setSearchAdapter] = useState("arbeitnow");
  const [customURL, setCustomURL] = useState("");
  const [keywords, setKeywords] = useState("software engineer, cloud, devops, cybersecurity, IT, data, network");
  const [busy, setBusy] = useState(false);
  const [busyJobId, setBusyJobId] = useState<string | null>(null);
  const [busyTitle, setBusyTitle] = useState("Processing…");
  const [busySub, setBusySub] = useState("Preparing verified CV, cover letter & browser application");
  const [notice, setNotice] = useState("");

  const load = async () => {
    try {
      const params = new URLSearchParams();
      if (q) params.set("q", q);
      if (country) params.set("country", country);
      if (minScore) params.set("min_score", minScore);
      const res = await apiFetch<{ jobs: any[] }>(`/api/jobs?${params.toString()}`).catch(() => ({ jobs: [] }));
      setJobs(res.jobs || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const triggerLiveSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusyTitle("Discovering live IT vacancies…");
    setBusySub(`Querying ${customURL.trim() || searchAdapter} and deduplicating results`);
    setBusy(true);
    setNotice("");
    try {
      const res = await apiFetch<{ count: number }>("/api/jobs/search", {
        method: "POST",
        body: JSON.stringify({
          adapter_key: searchAdapter,
          custom_url: customURL.trim(),
          keywords: keywords.split(",").map((x) => x.trim()).filter(Boolean),
          countries: country ? [country] : [],
          limit: 25,
        }),
      });
      const msg = `Discovered & deduplicated ${res.count} live vacancies.`;
      setNotice(msg);
      emitToast({ title: "Discovery Complete", message: msg, variant: "success" });
      await load();
    } catch (err: any) {
      setNotice(`Discovery error: ${err.message}`);
      emitToast({ title: "Discovery Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
    }
  };

  const analyzeJob = async (id: string, title?: string) => {
    setBusyJobId(id);
    setBusyTitle(`Scoring match for ${title || "vacancy"}…`);
    setBusySub("Evaluating technical skills, experience, salary & visa fit");
    setBusy(true);
    try {
      const res = await apiFetch<{ match: any }>(`/api/jobs/${id}/analyze`, { method: "POST" });
      const msg = `Match score computed: ${res.match.overall_score}% (${res.match.suitability_tier})`;
      setNotice(msg);
      emitToast({ title: "Match Scored", message: msg, variant: "info" });
      await load();
    } catch (err: any) {
      setNotice(`Analysis error: ${err.message}`);
      emitToast({ title: "Analysis Error", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
      setBusyJobId(null);
    }
  };

  const prepareApp = async (id: string, title?: string, employer?: string) => {
    setBusyJobId(id);
    setBusyTitle(`Preparing CV & Applying to ${employer || "Employer"}…`);
    setBusySub(`Attaching CV, generating tailored cover letter & filling ${title || "application form"} via Playwright`);
    setBusy(true);
    setNotice("");
    try {
      const res = await apiFetch<{ application_id: string; status: string; confirmation_ref?: string; apply_error?: string }>(`/api/applications/${id}/prepare`, {
        method: "POST",
        body: JSON.stringify({ apply_now: true }),
      });
      if (res.status === "submitted") {
        const msg = `Application submitted to ${employer || "employer"}!${res.confirmation_ref ? ` Ref: ${res.confirmation_ref}` : ""}`;
        setNotice(msg);
        emitToast({ title: "Application Submitted", message: msg, variant: "success" });
      } else if (res.status === "pending_approval") {
        const msg = `CV & Cover Letter prepared and form pre-filled for ${title || "role"} — awaiting your CAPTCHA/approval in Pending Approvals.`;
        setNotice(msg);
        emitToast({ title: "Staged in Approvals", message: msg, variant: "warning" });
      } else if (res.apply_error) {
        const msg = `CV & Cover Letter saved in Applications, but employer form paused: ${res.apply_error}`;
        setNotice(msg);
        emitToast({ title: "Prepared — Form Paused", message: msg, variant: "warning" });
      } else {
        const msg = `CV & Cover Letter prepared and processed (${res.status || "ready_for_review"}). Check Applications for details.`;
        setNotice(msg);
        emitToast({ title: "Application Processed", message: msg, variant: "info" });
      }
      await load();
    } catch (err: any) {
      setNotice(`Prepare & Apply error: ${err.message}`);
      emitToast({ title: "Prepare & Apply Failed", message: err.message, variant: "error" });
    } finally {
      setBusy(false);
      setBusyJobId(null);
    }
  };

  return (
    <div className="space-y-6">
      <SmartPreloader open={busy} title={busyTitle} subtitle={busySub} />
      <div>
        <h1 className="text-2xl font-bold">Job Opportunities Database</h1>
        <p className="text-sm text-[var(--fg-muted)]">
          Live discovery across public recruitment APIs, ATS boards, or user-provided URLs with weighted match, salary, and visa intelligence.
        </p>
      </div>

      {/* Live Search & Custom URL Bar */}
      <form onSubmit={triggerLiveSearch} className="card p-4 grid grid-cols-1 md:grid-cols-5 gap-3 items-end">
        <div>
          <label className="text-xs font-medium block mb-1">Portal Adapter</label>
          <select className="input-field" value={searchAdapter} onChange={(e) => setSearchAdapter(e.target.value)}>
            <option value="arbeitnow">Arbeitnow (Germany / EU)</option>
            <option value="remotive">Remotive (Global Remote)</option>
            <option value="remoteok">Remote OK</option>
            <option value="greenhouse">Greenhouse Security Boards</option>
            <option value="lever">Lever Career Pages</option>
            <option value="smartrecruiters">SmartRecruiters EU</option>
            <option value="mock_test">Local Mock Employer Test Lab</option>
          </select>
        </div>
        <div>
          <label className="text-xs font-medium block mb-1">Keywords</label>
          <input className="input-field" value={keywords} onChange={(e) => setKeywords(e.target.value)} />
        </div>
        <div className="md:col-span-2">
          <label className="text-xs font-medium block mb-1">Or Custom Website URL (Mode A)</label>
          <input className="input-field font-mono text-xs" value={customURL} onChange={(e) => setCustomURL(e.target.value)} placeholder="https://www.stellenanzeigen.de/ or http://127.0.0.1:9388/mock-employer" />
        </div>
        <button type="submit" disabled={busy} className="btn-primary flex items-center justify-center gap-1.5">
          <Globe className="w-4 h-4" /> {busy ? "Searching…" : "Discover Live"}
        </button>
      </form>

      {notice && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{notice}</div>}

      {/* Filter Bar */}
      <div className="flex flex-wrap gap-3">
        <div className="relative flex-1 min-w-[200px]">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-[var(--fg-muted)]" />
          <input className="input-field !pl-9" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filter by title, employer, skill…" />
        </div>
        <input className="input-field !w-44" value={country} onChange={(e) => setCountry(e.target.value)} placeholder="Country (e.g. Germany)" />
        <input className="input-field !w-36" type="number" value={minScore} onChange={(e) => setMinScore(e.target.value)} placeholder="Min Score %" />
        <button onClick={load} className="btn-secondary">Apply Filters</button>
      </div>

      {/* Results Table */}
      <div className="space-y-3">
        {loading ? (
          <CardGridSkeleton count={6} />
        ) : jobs.length === 0 ? (
          <div className="card p-8 text-center text-sm text-[var(--fg-muted)]">No vacancies match your filter. Click <strong>Discover Live</strong> or launch a Task.</div>
        ) : (
          jobs.map((j) => (
            <div key={j.id} className="card p-4 space-y-2.5">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="font-semibold text-base">{j.title}</h3>
                    <span className={`badge ${statusColor(j.suitability_tier)}`}>
                      {j.match_score ? `${j.match_score}% (${j.suitability_tier})` : "Unrated"}
                    </span>
                    <span className={`badge ${statusColor(j.status)}`}>{j.status}</span>
                    {j.visa_sponsorship && <span className="badge bg-indigo-500/15 text-indigo-400 border border-indigo-500/30">Visa Sponsorship</span>}
                  </div>
                  <div className="text-xs text-[var(--fg-muted)] mt-1">
                    <strong>{j.employer_name}</strong> · {j.location || j.country} · {j.work_mode} · Portal: {j.source_portal}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <button onClick={() => analyzeJob(j.id, j.title)} disabled={busy} className="btn-secondary text-xs flex items-center gap-1">
                    <Sparkles className="w-3.5 h-3.5" /> Score Match
                  </button>
                  <button onClick={() => prepareApp(j.id, j.title, j.employer_name)} disabled={busy} className="btn-primary text-xs flex items-center gap-1.5">
                    {busyJobId === j.id && <Loader2 className="w-3.5 h-3.5 animate-spin" />}
                    Prepare CV &amp; Apply
                  </button>
                  {j.application_url && (
                    <a href={j.application_url} target="_blank" rel="noreferrer" className="btn-secondary !p-2" title="Open Job Page">
                      <ExternalLink className="w-3.5 h-3.5" />
                    </a>
                  )}
                </div>
              </div>
              {(j.salary_fit_note || j.visa_fit_note) && (
                <div className="text-xs text-[var(--fg-muted)] flex flex-wrap gap-4 pt-1">
                  {j.salary_fit_note && <span>💶 {j.salary_fit_note}</span>}
                  {j.visa_fit_note && <span>🛂 {j.visa_fit_note}</span>}
                </div>
              )}
              {Array.isArray(j.required_skills) && j.required_skills.length > 0 && (
                <div className="flex flex-wrap gap-1.5">
                  {j.required_skills.slice(0, 10).map((sk: string) => (
                    <span key={sk} className="px-2 py-0.5 text-[11px] rounded bg-[var(--surface-muted)]">{sk}</span>
                  ))}
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
}
