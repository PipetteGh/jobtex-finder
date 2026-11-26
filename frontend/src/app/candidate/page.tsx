"use client";

import React, { useEffect, useState } from "react";
import { ArrowDown, ArrowUp, CheckCircle, Download, FileUp, GripVertical, Linkedin, Plus, RefreshCw, ShieldCheck, Sparkles, Trash2, Unlink } from "lucide-react";
import { apiFetch, downloadDocumentURL, formatDateTime, statusColor } from "@/lib/api";

type CustomSectionItem = {
  title: string;
  role?: string;
  organization?: string;
  location?: string;
  period?: string;
  url?: string;
  highlightsText: string;
};

type CustomSectionGroupState = {
  enabled: boolean;
  items: CustomSectionItem[];
};

type CustomSectionsState = {
  projects: CustomSectionGroupState;
  leadership: CustomSectionGroupState;
  volunteering: CustomSectionGroupState;
  publications: CustomSectionGroupState;
  awards: CustomSectionGroupState;
};

const EMPTY_CUSTOM_SECTIONS: CustomSectionsState = {
  projects: { enabled: false, items: [] },
  leadership: { enabled: false, items: [] },
  volunteering: { enabled: false, items: [] },
  publications: { enabled: false, items: [] },
  awards: { enabled: false, items: [] },
};

const CUSTOM_SECTION_META: { key: keyof CustomSectionsState; label: string; addLabel: string; titlePh: string; rolePh: string; orgPh: string }[] = [
  { key: "projects", label: "Projects & Works", addLabel: "Add Project", titlePh: "Project / System Name", rolePh: "Role / Tech Stack", orgPh: "Organization / Client" },
  { key: "leadership", label: "Leadership Experience", addLabel: "Add Leadership Role", titlePh: "Leadership Role / Title", rolePh: "Scope / Committee", orgPh: "Organization / Institution" },
  { key: "volunteering", label: "Volunteering & Community", addLabel: "Add Volunteering", titlePh: "Role / Initiative", rolePh: "Focus Area", orgPh: "Organization / Community" },
  { key: "publications", label: "Publications & Research", addLabel: "Add Publication", titlePh: "Paper / Article Title", rolePh: "Author Role / Topic", orgPh: "Journal / Conference" },
  { key: "awards", label: "Awards & Honors", addLabel: "Add Award", titlePh: "Award / Honor Name", rolePh: "Distinction", orgPh: "Issuing Body" },
];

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
  const [education, setEducation] = useState<any[]>([]);
  const [dragEduIdx, setDragEduIdx] = useState<number | null>(null);
  const [dragOverEduIdx, setDragOverEduIdx] = useState<number | null>(null);
  const [experience, setExperience] = useState<any[]>([]);
  const [certifications, setCertifications] = useState<any[]>([]);
  const [skillsText, setSkillsText] = useState("");
  const [customSections, setCustomSections] = useState<CustomSectionsState>(EMPTY_CUSTOM_SECTIONS);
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
      setEducation((p.education || []).map((e: any) => ({ ...e })));
      setExperience((p.experience || []).map((e: any) => ({
        ...e,
        responsibilitiesText: Array.isArray(e.responsibilities) ? e.responsibilities.join("\n") : "",
      })));
      setCertifications((p.certifications || []).map((c: any) => ({ ...c })));
      setSkillsText((p.skills || []).map((s: any) => s.name).join(", "));
      const mapGroup = (g: any): CustomSectionGroupState => ({
        enabled: Boolean(g?.enabled),
        items: (g?.items || []).map((it: any) => ({
          title: it.title || "",
          role: it.role || "",
          organization: it.organization || "",
          location: it.location || "",
          period: it.period || "",
          url: it.url || "",
          highlightsText: Array.isArray(it.highlights) ? it.highlights.join("\n") : "",
        })),
      });
      setCustomSections({
        projects: mapGroup(p.custom_sections?.projects),
        leadership: mapGroup(p.custom_sections?.leadership),
        volunteering: mapGroup(p.custom_sections?.volunteering),
        publications: mapGroup(p.custom_sections?.publications),
        awards: mapGroup(p.custom_sections?.awards),
      });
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
          education: education.map((e) => ({
            institution: e.institution || "",
            degree: e.degree || "",
            field_of_study: e.field_of_study || "",
            start_date: e.start_date || "",
            end_date: e.end_date || "",
          })),
          experience: experience.map((e) => ({
            job_title: e.job_title || "",
            employer: e.employer || "",
            location: e.location || "",
            start_date: e.start_date || "",
            end_date: e.end_date || "",
            is_current: Boolean(e.is_current),
            responsibilities: String(e.responsibilitiesText || "")
              .split("\n")
              .map((s) => s.trim())
              .filter(Boolean),
          })),
          certifications: certifications.map((c) => ({
            name: c.name || "",
            issuer: c.issuer || "",
            issue_date: c.issue_date || "",
          })),
          skills: skillsText
            .split(",")
            .map((s) => s.trim())
            .filter(Boolean)
            .map((name) => ({ name, category: "technical", proficiency: "advanced" })),
          custom_sections: Object.fromEntries(
            (Object.keys(customSections) as (keyof CustomSectionsState)[]).map((k) => [
              k,
              {
                enabled: customSections[k].enabled,
                items: customSections[k].items.map((it) => ({
                  title: it.title || "",
                  role: it.role || "",
                  organization: it.organization || "",
                  location: it.location || "",
                  period: it.period || "",
                  url: it.url || "",
                  highlights: String(it.highlightsText || "")
                    .split("\n")
                    .map((s) => s.trim())
                    .filter(Boolean),
                })),
              },
            ]),
          ),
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

  const deduplicateProfile = async () => {
    setBusy(true);
    setNotice("");
    try {
      const res = await apiFetch<{ report: { summary: string } }>("/api/candidate/deduplicate", { method: "POST" });
      setNotice(res.report?.summary || "Duplicate check complete.");
      await load();
    } catch (err: any) {
      setNotice(`Deduplication error: ${err.message}`);
    } finally {
      setBusy(false);
    }
  };

  const moveEducation = (fromIdx: number, toIdx: number) => {
    if (fromIdx === toIdx || fromIdx < 0 || toIdx < 0 || fromIdx >= education.length || toIdx >= education.length) return;
    const next = [...education];
    const [moved] = next.splice(fromIdx, 1);
    next.splice(toIdx, 0, moved);
    setEducation(next);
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

  const generateCVFromLinkedIn = async (language: string) => {
    setBusy(true);
    setNotice("");
    try {
      const res = await apiFetch<{ qa_passed: boolean; qa_issues?: string[] }>("/api/candidate/linkedin/generate-cv", {
        method: "POST",
        body: JSON.stringify({
          profile_url: liURL,
          role_focus: headline || "Cybersecurity & Cloud Engineer",
          language,
          template: "executive_eu",
        }),
      });
      const qaMsg = res.qa_passed
        ? "Passed CV Layout & Alignment QA."
        : `QA note: ${(res.qa_issues || []).join("; ")}`;
      setNotice(`Generated full professional ${language.toUpperCase()} CV (PDF & DOCX) from LinkedIn profile. ${qaMsg}`);
      await load();
    } catch (err: any) {
      setNotice(`LinkedIn CV generation error: ${err.message}`);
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
        <div className="flex flex-wrap items-center gap-2">
          <span className={`badge ${statusColor(profile?.verified ? "verified" : "pending")}`}>
            {profile?.verified ? "Profile Approved" : "Awaiting User Approval"} · {profile?.completeness_score ?? 0}% Complete
          </span>
          <button onClick={deduplicateProfile} disabled={busy} className="btn-secondary flex items-center gap-1.5 text-xs">
            <Sparkles className="w-3.5 h-3.5 text-amber-500" /> Detect & Remove Duplicates
          </button>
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
          <div className="flex flex-wrap gap-2 pt-1">
            <button onClick={() => generateCVFromLinkedIn("en")} disabled={busy} className="btn-primary text-xs">
              Generate Full CV from LinkedIn (EN · PDF+DOCX)
            </button>
            <button onClick={() => generateCVFromLinkedIn("de")} disabled={busy} className="btn-secondary text-xs">
              Generate Full CV from LinkedIn (DE · PDF+DOCX)
            </button>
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
        <div>
          <label className="block mb-1 text-xs font-medium">Technical Skills (comma-separated — edit or remove unnecessary items before generating final CV)</label>
          <textarea className="input-field min-h-[60px] text-xs" value={skillsText} onChange={(e) => setSkillsText(e.target.value)} />
        </div>

        {/* Editable Education Section with Drag & Drop Reordering */}
        <div className="space-y-2 pt-2 border-t border-[var(--border)]">
          <div className="flex items-center justify-between">
            <div>
              <h3 className="font-semibold text-xs uppercase tracking-wide text-[var(--fg-muted)]">Education ({education.length})</h3>
              <p className="text-[11px] text-[var(--fg-muted)]">Drag and drop schools to arrange the exact order used on your generated PDF & DOCX CVs.</p>
            </div>
            <button
              type="button"
              onClick={() => setEducation([...education, { institution: "", degree: "", field_of_study: "", start_date: "", end_date: "" }])}
              className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"
            >
              <Plus className="w-3 h-3" /> Add University / School
            </button>
          </div>
          {education.map((ed, idx) => (
            <div
              key={ed.id || idx}
              draggable
              onDragStart={() => setDragEduIdx(idx)}
              onDragOver={(e) => {
                e.preventDefault();
                setDragOverEduIdx(idx);
              }}
              onDragLeave={() => setDragOverEduIdx(null)}
              onDrop={(e) => {
                e.preventDefault();
                if (dragEduIdx !== null) moveEducation(dragEduIdx, idx);
                setDragEduIdx(null);
                setDragOverEduIdx(null);
              }}
              onDragEnd={() => {
                setDragEduIdx(null);
                setDragOverEduIdx(null);
              }}
              className={`grid grid-cols-1 md:grid-cols-12 gap-2 p-2.5 rounded bg-[var(--surface-muted)] text-xs items-center transition-all cursor-grab active:cursor-grabbing ${
                dragOverEduIdx === idx ? "ring-2 ring-teal-500 bg-teal-500/10" : ""
              } ${dragEduIdx === idx ? "opacity-60" : ""}`}
            >
              <div className="md:col-span-1 flex items-center gap-1 text-[var(--fg-muted)]">
                <GripVertical className="w-4 h-4 shrink-0" />
                <button type="button" onClick={() => moveEducation(idx, idx - 1)} disabled={idx === 0} className="hover:text-[var(--fg)] disabled:opacity-30" title="Move Up">
                  <ArrowUp className="w-3 h-3" />
                </button>
                <button type="button" onClick={() => moveEducation(idx, idx + 1)} disabled={idx === education.length - 1} className="hover:text-[var(--fg)] disabled:opacity-30" title="Move Down">
                  <ArrowDown className="w-3 h-3" />
                </button>
              </div>
              <input className="input-field md:col-span-3" placeholder="University / School" value={ed.institution || ""} onChange={(e) => { const n = [...education]; n[idx] = { ...ed, institution: e.target.value }; setEducation(n); }} />
              <input className="input-field md:col-span-2" placeholder="Degree (MSc, BSc)" value={ed.degree || ""} onChange={(e) => { const n = [...education]; n[idx] = { ...ed, degree: e.target.value }; setEducation(n); }} />
              <input className="input-field md:col-span-3" placeholder="Programme / Field of Study" value={ed.field_of_study || ""} onChange={(e) => { const n = [...education]; n[idx] = { ...ed, field_of_study: e.target.value }; setEducation(n); }} />
              <input className="input-field md:col-span-1" placeholder="Start" value={ed.start_date || ""} onChange={(e) => { const n = [...education]; n[idx] = { ...ed, start_date: e.target.value }; setEducation(n); }} />
              <input className="input-field md:col-span-1" placeholder="End" value={ed.end_date || ""} onChange={(e) => { const n = [...education]; n[idx] = { ...ed, end_date: e.target.value }; setEducation(n); }} />
              <button type="button" onClick={() => setEducation(education.filter((_, i) => i !== idx))} className="text-rose-500 flex justify-center" title="Remove">
                <Trash2 className="w-4 h-4" />
              </button>
            </div>
          ))}
        </div>

        {/* Editable Work Experience Section */}
        <div className="space-y-2 pt-2 border-t border-[var(--border)]">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-xs uppercase tracking-wide text-[var(--fg-muted)]">Work Experience ({experience.length})</h3>
            <button
              type="button"
              onClick={() => setExperience([...experience, { job_title: "", employer: "", location: "", start_date: "", end_date: "", responsibilitiesText: "" }])}
              className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"
            >
              <Plus className="w-3 h-3" /> Add Experience
            </button>
          </div>
          {experience.map((ex, idx) => (
            <div key={idx} className="space-y-2 p-3 rounded bg-[var(--surface-muted)] text-xs">
              <div className="grid grid-cols-1 md:grid-cols-12 gap-2 items-center">
                <input className="input-field md:col-span-4" placeholder="Job Title" value={ex.job_title || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, job_title: e.target.value }; setExperience(n); }} />
                <input className="input-field md:col-span-3" placeholder="Employer" value={ex.employer || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, employer: e.target.value }; setExperience(n); }} />
                <input className="input-field md:col-span-2" placeholder="Location" value={ex.location || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, location: e.target.value }; setExperience(n); }} />
                <input className="input-field md:col-span-1" placeholder="Start" value={ex.start_date || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, start_date: e.target.value }; setExperience(n); }} />
                <input className="input-field md:col-span-1" placeholder="End" value={ex.end_date || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, end_date: e.target.value }; setExperience(n); }} />
                <button type="button" onClick={() => setExperience(experience.filter((_, i) => i !== idx))} className="text-rose-500 flex justify-center" title="Remove">
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
              <textarea className="input-field min-h-[54px] text-xs" placeholder="Responsibilities & achievements (one per line)" value={ex.responsibilitiesText || ""} onChange={(e) => { const n = [...experience]; n[idx] = { ...ex, responsibilitiesText: e.target.value }; setExperience(n); }} />
            </div>
          ))}
        </div>

        {/* Editable Certifications Section */}
        <div className="space-y-2 pt-2 border-t border-[var(--border)]">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-xs uppercase tracking-wide text-[var(--fg-muted)]">Certifications ({certifications.length})</h3>
            <button
              type="button"
              onClick={() => setCertifications([...certifications, { name: "", issuer: "", issue_date: "" }])}
              className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"
            >
              <Plus className="w-3 h-3" /> Add Certificate
            </button>
          </div>
          {certifications.map((c, idx) => (
            <div key={idx} className="grid grid-cols-1 md:grid-cols-12 gap-2 p-2 rounded bg-[var(--surface-muted)] text-xs items-center">
              <input className="input-field md:col-span-6" placeholder="Certificate Name" value={c.name || ""} onChange={(e) => { const n = [...certifications]; n[idx] = { ...c, name: e.target.value }; setCertifications(n); }} />
              <input className="input-field md:col-span-3" placeholder="Issuer" value={c.issuer || ""} onChange={(e) => { const n = [...certifications]; n[idx] = { ...c, issuer: e.target.value }; setCertifications(n); }} />
              <input className="input-field md:col-span-2" placeholder="Year" value={c.issue_date || ""} onChange={(e) => { const n = [...certifications]; n[idx] = { ...c, issue_date: e.target.value }; setCertifications(n); }} />
              <button type="button" onClick={() => setCertifications(certifications.filter((_, i) => i !== idx))} className="text-rose-500 flex justify-center" title="Remove">
                <Trash2 className="w-4 h-4" />
              </button>
            </div>
          ))}
        </div>

        {/* Optional Toggleable CV Sections: Projects, Leadership, Volunteering, Publications, Awards */}
        <div className="space-y-3 pt-3 border-t border-[var(--border)]">
          <div>
            <h3 className="font-semibold text-xs uppercase tracking-wide text-[var(--fg-muted)]">
              Optional CV Sections (Enable only the sections you want included on generated CVs)
            </h3>
          </div>
          {CUSTOM_SECTION_META.map((sec) => {
            const grp = customSections[sec.key];
            return (
              <div key={sec.key} className="rounded-lg border border-[var(--border)] p-3 space-y-2.5 bg-[var(--surface)]">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <label className="flex items-center gap-2 text-xs font-semibold cursor-pointer">
                    <input
                      type="checkbox"
                      checked={grp.enabled}
                      onChange={(e) =>
                        setCustomSections({
                          ...customSections,
                          [sec.key]: { ...grp, enabled: e.target.checked },
                        })
                      }
                      className="accent-teal-500 w-4 h-4"
                    />
                    <span>{sec.label} ({grp.items.length})</span>
                    <span className={`badge text-[10px] ${grp.enabled ? "bg-teal-500/15 text-teal-600" : "bg-slate-500/10 text-[var(--fg-muted)]"}`}>
                      {grp.enabled ? "Enabled on CV" : "Disabled"}
                    </span>
                  </label>
                  <button
                    type="button"
                    onClick={() =>
                      setCustomSections({
                        ...customSections,
                        [sec.key]: {
                          enabled: true,
                          items: [...grp.items, { title: "", role: "", organization: "", location: "", period: "", url: "", highlightsText: "" }],
                        },
                      })
                    }
                    className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"
                  >
                    <Plus className="w-3 h-3" /> {sec.addLabel}
                  </button>
                </div>
                {grp.items.length > 0 && (
                  <div className="space-y-2">
                    {grp.items.map((it, idx) => (
                      <div key={idx} className="space-y-2 p-2.5 rounded bg-[var(--surface-muted)] text-xs">
                        <div className="grid grid-cols-1 md:grid-cols-12 gap-2 items-center">
                          <input
                            className="input-field md:col-span-3"
                            placeholder={sec.titlePh}
                            value={it.title || ""}
                            onChange={(e) => {
                              const items = [...grp.items];
                              items[idx] = { ...it, title: e.target.value };
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                          />
                          <input
                            className="input-field md:col-span-2"
                            placeholder={sec.rolePh}
                            value={it.role || ""}
                            onChange={(e) => {
                              const items = [...grp.items];
                              items[idx] = { ...it, role: e.target.value };
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                          />
                          <input
                            className="input-field md:col-span-3"
                            placeholder={sec.orgPh}
                            value={it.organization || ""}
                            onChange={(e) => {
                              const items = [...grp.items];
                              items[idx] = { ...it, organization: e.target.value };
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                          />
                          <input
                            className="input-field md:col-span-1"
                            placeholder="Period"
                            value={it.period || ""}
                            onChange={(e) => {
                              const items = [...grp.items];
                              items[idx] = { ...it, period: e.target.value };
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                          />
                          <input
                            className="input-field md:col-span-2"
                            placeholder="URL / Link (optional)"
                            value={it.url || ""}
                            onChange={(e) => {
                              const items = [...grp.items];
                              items[idx] = { ...it, url: e.target.value };
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                          />
                          <button
                            type="button"
                            onClick={() => {
                              const items = grp.items.filter((_, i) => i !== idx);
                              setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                            }}
                            className="text-rose-500 flex justify-center"
                            title="Remove"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                        <textarea
                          className="input-field min-h-[48px] text-xs"
                          placeholder="Key outcomes, deliverables, or highlights (one per line)"
                          value={it.highlightsText || ""}
                          onChange={(e) => {
                            const items = [...grp.items];
                            items[idx] = { ...it, highlightsText: e.target.value };
                            setCustomSections({ ...customSections, [sec.key]: { ...grp, items } });
                          }}
                        />
                      </div>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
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
