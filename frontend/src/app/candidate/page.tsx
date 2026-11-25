"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle, Download, FileUp, Linkedin, RefreshCw, ShieldCheck, Unlink } from "lucide-react";
import { apiFetch, downloadDocumentURL, formatDateTime, statusColor } from "@/lib/api";

export default function CandidatePage() {
  const [profile, setProfile] = useState<any>(null);
  const [liURL, setLiURL] = useState("");
  const [fullName, setFullName] = useState("");
  const [headline, setHeadline] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [country, setCountry] = useState("");
  const [city, setCity] = useState("");
  const [summary, setSummary] = useState("");
  const [cloudConsent, setCloudConsent] = useState(false);
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);

  const load = async () => {
    const res = await apiFetch<{ profile: any }>("/api/candidate").catch(() => null);
    if (res?.profile) {
      const p = res.profile;
      setProfile(p);
      setFullName(p.full_name || "");
      setHeadline(p.headline || "");
      setEmail(p.email || "");
      setPhone(p.telephone || "");
      setCountry(p.country || "");
      setCity(p.city || "");
      setSummary(p.professional_summary || "");
      setLiURL(p.linkedin?.profile_url || p.linkedin_url || "");
      setCloudConsent(Boolean(p.preferences?.cloud_llm_data_consent));
    }
  };

  useEffect(() => {
    load();
  }, []);

  const uploadFile = async (endpoint: string, file: File) => {
    setBusy(true);
    setNotice("");
    try {
      const fd = new FormData();
      fd.append("file", file);
      await apiFetch(endpoint, { method: "POST", body: fd });
      setNotice(`Processed ${file.name} and updated structured candidate intelligence.`);
      await load();
    } catch (err: any) {
      setNotice(`Upload error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const saveProfile = async (approve = false) => {
    setBusy(true);
    setNotice("");
    try {
      await apiFetch("/api/candidate", {
        method: "PUT",
        body: JSON.stringify({
          full_name: fullName,
          headline,
          email,
          telephone: phone,
          country,
          city,
          professional_summary: summary,
          approve_profile: approve,
          preferences: { cloud_llm_data_consent: cloudConsent },
        }),
      });
      setNotice(approve ? "Candidate profile verified & approved for autonomous agents." : "Candidate profile saved.");
      await load();
    } catch (err: any) {
      setNotice(`Save error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const connectLinkedIn = async () => {
    setBusy(true);
    setNotice("");
    try {
      const res = await apiFetch<{ linkedin: any }>("/api/candidate/linkedin/connect", {
        method: "POST",
        body: JSON.stringify({ profile_url: liURL }),
      });
      setNotice(`LinkedIn URL validated (${res.linkedin.vanity_slug}). ${res.linkedin.last_error || ""}`);
      await load();
    } catch (err: any) {
      setNotice(`LinkedIn error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const disconnectLinkedIn = async () => {
    await apiFetch("/api/candidate/linkedin", { method: "DELETE" });
    setNotice("LinkedIn profile disconnected.");
    await load();
  };

  const resolveConflict = async (id: string, decision: string) => {
    await apiFetch(`/api/candidate/reconciliation/${id}/resolve`, { method: "POST", body: JSON.stringify({ decision }) });
    setNotice(`Reconciliation decision applied (${decision}).`);
    await load();
  };

  const generateCV = async (language: string) => {
    setBusy(true);
    try {
      await apiFetch("/api/candidate/cv/generate", {
        method: "POST",
        body: JSON.stringify({ role_focus: headline || "Cybersecurity Engineer", language, template: "executive_eu" }),
      });
      setNotice(`Generated downloadable ${language.toUpperCase()} Master CV (PDF & DOCX) strictly from verified facts.`);
      await load();
    } catch (err: any) {
      setNotice(`CV generation error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const pendingConflicts = (profile?.reconciliation_items || []).filter((x: any) => x.approval_status === "pending");

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold">Candidate Profile & LinkedIn Intelligence</h1>
          <p className="text-sm text-[var(--fg-muted)]">
            Upload CVs (PDF/DOCX/DOC/TXT), connect LinkedIn, reconcile conflicting information, and track field provenance.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span className={`badge ${statusColor(profile?.verified ? "verified" : "pending")}`}>
            {profile?.verified ? "Profile Approved" : "Awaiting User Approval"} · {profile?.completeness_score ?? 0}% Complete
          </span>
          <button onClick={() => saveProfile(true)} disabled={busy} className="btn-primary flex items-center gap-1.5 text-xs">
            <ShieldCheck className="w-4 h-4" /> Verify & Approve Profile
          </button>
        </div>
      </div>

      {notice && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{notice}</div>}

      {/* Top Row: CV Upload + LinkedIn Intelligence Card (§9A.11) */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-5 space-y-3">
          <h2 className="font-semibold text-base flex items-center gap-2"><FileUp className="w-4 h-4 text-teal-500" /> Upload CV Document</h2>
          <p className="text-xs text-[var(--fg-muted)]">Supports PDF, DOCX, DOC, and TXT. Files are validated, malware-scanned, extracted, and stored with version history.</p>
          <input
            type="file"
            accept=".pdf,.docx,.doc,.txt"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) uploadFile("/api/candidate/cv/upload", f);
            }}
            className="input-field text-xs"
          />
          <div className="flex flex-wrap gap-2 pt-2">
            <button onClick={() => generateCV("en")} disabled={busy} className="btn-primary text-xs">Generate Master CV (EN · PDF+DOCX)</button>
            <button onClick={() => generateCV("de")} disabled={busy} className="btn-secondary text-xs">Generate Master CV (DE · PDF+DOCX)</button>
          </div>
        </div>

        {/* LinkedIn Profile Intelligence Card (§9A) */}
        <div className="card p-5 space-y-3 border-sky-500/30">
          <div className="flex items-center justify-between">
            <h2 className="font-semibold text-base flex items-center gap-2">
              <Linkedin className="w-4 h-4 text-sky-500" /> LinkedIn Profile Intelligence
            </h2>
            {profile?.linkedin && (
              <span className={`badge ${statusColor(profile.linkedin.extraction_status)}`}>
                {profile.linkedin.extraction_status}
              </span>
            )}
          </div>
          <div className="flex gap-2">
            <input
              className="input-field text-xs"
              value={liURL}
              onChange={(e) => setLiURL(e.target.value)}
              placeholder="https://www.linkedin.com/in/your-profile/"
            />
            <button onClick={connectLinkedIn} disabled={busy} className="btn-primary text-xs shrink-0">Connect URL</button>
            {profile?.linkedin && (
              <button onClick={disconnectLinkedIn} className="btn-secondary !px-2.5 text-rose-500" title="Disconnect">
                <Unlink className="w-4 h-4" />
              </button>
            )}
          </div>
          <div className="space-y-1.5">
            <label className="text-xs font-medium block">Import Official LinkedIn PDF or Authorized JSON Export</label>
            <input
              type="file"
              accept=".pdf,.json"
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) uploadFile("/api/candidate/linkedin/import", f);
              }}
              className="input-field text-xs"
            />
          </div>
          {profile?.linkedin && (
            <div className="text-[11px] text-[var(--fg-muted)] flex items-center justify-between">
              <span>Method: <strong>{profile.linkedin.connection_method}</strong> · Last Sync: {formatDateTime(profile.linkedin.last_synced_at)}</span>
              <button onClick={() => apiFetch("/api/candidate/linkedin/refresh", { method: "POST" }).then(load)} className="text-teal-500 flex items-center gap-1">
                <RefreshCw className="w-3 h-3" /> Refresh
              </button>
            </div>
          )}
        </div>
      </div>

      {/* LinkedIn & CV Conflict Reconciliation Interface (§9A.4) */}
      {pendingConflicts.length > 0 && (
        <div className="card p-5 border-amber-500/40 bg-amber-500/5 space-y-3">
          <h2 className="font-semibold text-sm text-amber-500">
            LinkedIn vs. CV Reconciliation Queue ({pendingConflicts.length} items awaiting your approval)
          </h2>
          <div className="space-y-2">
            {pendingConflicts.map((item: any) => (
              <div key={item.id} className="p-3 rounded-lg bg-[var(--surface)] border border-[var(--border)] flex flex-wrap items-center justify-between gap-3 text-xs">
                <div className="space-y-0.5 max-w-2xl">
                  <div className="font-semibold">
                    [{item.field_category}] {item.field_name}
                    <span className={`badge ml-2 ${statusColor(item.conflict_type)}`}>{item.conflict_type}</span>
                  </div>
                  <div className="text-[var(--fg-muted)]">CV: {JSON.stringify(item.existing_cv_value)}</div>
                  <div className="text-sky-400">LinkedIn: {JSON.stringify(item.linkedin_value)}</div>
                </div>
                <div className="flex gap-2">
                  <button onClick={() => resolveConflict(item.id, "approved_linkedin")} className="btn-primary text-xs">Accept LinkedIn</button>
                  <button onClick={() => resolveConflict(item.id, "approved_cv")} className="btn-secondary text-xs">Keep CV</button>
                  <button onClick={() => resolveConflict(item.id, "dismissed")} className="btn-secondary text-xs">Dismiss</button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Structured Candidate Editor */}
      <div className="card p-5 space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="font-semibold text-base">Canonical Candidate Details</h2>
          <button onClick={() => saveProfile(false)} disabled={busy} className="btn-secondary text-xs">Save Draft</button>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
          <div><label className="block mb-1 font-medium">Full Name</label><input className="input-field" value={fullName} onChange={(e) => setFullName(e.target.value)} /></div>
          <div><label className="block mb-1 font-medium">Headline / Target Role</label><input className="input-field" value={headline} onChange={(e) => setHeadline(e.target.value)} /></div>
          <div><label className="block mb-1 font-medium">Email</label><input className="input-field" value={email} onChange={(e) => setEmail(e.target.value)} /></div>
          <div><label className="block mb-1 font-medium">Telephone</label><input className="input-field" value={phone} onChange={(e) => setPhone(e.target.value)} /></div>
          <div><label className="block mb-1 font-medium">Country</label><input className="input-field" value={country} onChange={(e) => setCountry(e.target.value)} /></div>
          <div><label className="block mb-1 font-medium">City</label><input className="input-field" value={city} onChange={(e) => setCity(e.target.value)} /></div>
        </div>
        <div>
          <label className="block mb-1 text-xs font-medium">Professional Summary</label>
          <textarea className="input-field min-h-[80px]" value={summary} onChange={(e) => setSummary(e.target.value)} />
        </div>
        <label className="flex items-center gap-2 text-xs">
          <input type="checkbox" checked={cloudConsent} onChange={(e) => setCloudConsent(e.target.checked)} />
          Authorize transmitting private CV content to configured non-local cloud LLM providers (leave unchecked to restrict private CV processing to local Ollama)
        </label>
      </div>

      {/* Extracted Skills, Experience, Certs & Generated CV Versions */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Verified Skills ({profile?.skills?.length || 0}) & Certifications ({profile?.certifications?.length || 0})</h2>
          <div className="flex flex-wrap gap-1.5">
            {(profile?.skills || []).map((s: any) => (
              <span key={s.id} className="badge bg-teal-500/15 text-teal-400 border border-teal-500/30">
                {s.name} <span className="opacity-60">({s.source_type})</span>
              </span>
            ))}
          </div>
          <div className="space-y-1.5 pt-2">
            {(profile?.certifications || []).map((c: any) => (
              <div key={c.id} className="text-xs flex items-center gap-2">
                <CheckCircle className="w-3.5 h-3.5 text-emerald-500" />
                <span><strong>{c.name}</strong> {c.issuer && `· ${c.issuer}`} {c.issue_date && `(${c.issue_date})`}</span>
              </div>
            ))}
          </div>
          <h3 className="font-semibold text-xs text-[var(--fg-muted)] uppercase pt-2">Employment History ({profile?.experience?.length || 0})</h3>
          <div className="space-y-2 max-h-64 overflow-y-auto">
            {(profile?.experience || []).map((e: any) => (
              <div key={e.id} className="p-2.5 rounded bg-[var(--surface-muted)] text-xs">
                <div className="font-semibold">{e.job_title} — {e.employer}</div>
                <div className="text-[11px] text-[var(--fg-muted)]">{e.start_date} – {e.end_date || "Present"} · Source: {e.source_type}</div>
              </div>
            ))}
          </div>
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Generated CV Versions ({profile?.cv_versions?.length || 0}) & Field Provenance</h2>
          <div className="space-y-2 max-h-52 overflow-y-auto">
            {(profile?.cv_versions || []).map((cv: any) => (
              <div key={cv.id} className="p-2.5 rounded bg-[var(--surface-muted)] flex items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold">{cv.version_name}</div>
                  <div className="text-[11px] text-[var(--fg-muted)]">{cv.template_name} · {cv.language.toUpperCase()}</div>
                </div>
                <div className="flex gap-1.5">
                  {cv.pdf_path && (
                    <a href={downloadDocumentURL(cv.pdf_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1">
                      <Download className="w-3 h-3" /> PDF
                    </a>
                  )}
                  {cv.docx_path && (
                    <a href={downloadDocumentURL(cv.docx_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1">
                      <Download className="w-3 h-3" /> DOCX
                    </a>
                  )}
                </div>
              </div>
            ))}
          </div>
          <h3 className="font-semibold text-xs text-[var(--fg-muted)] uppercase pt-2">Source Provenance Audit ({profile?.provenance?.length || 0})</h3>
          <div className="space-y-1 max-h-40 overflow-y-auto text-[11px]">
            {(profile?.provenance || []).map((pr: any) => (
              <div key={pr.field_path} className="flex items-center justify-between py-1 border-b border-[var(--border)]">
                <span className="font-mono">{pr.field_path}</span>
                <span className="text-[var(--fg-muted)]">{pr.source_type} · {pr.verification_status}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
