"use client";

import React, { useEffect, useState } from "react";
import { Download, FileText, Plus, Save } from "lucide-react";
import { apiFetch, downloadDocumentURL, formatDateTime } from "@/lib/api";

export default function DocumentsPage() {
  const [data, setData] = useState<any>({ cv_versions: [], application_documents: [], uploaded_documents: [] });
  const [employer, setEmployer] = useState("AlpineSec GmbH");
  const [jobTitle, setJobTitle] = useState("Cloud Security Engineer");
  const [description, setDescription] = useState("AWS Zero Trust Kubernetes SIEM WAF security engineering role.");
  const [language, setLanguage] = useState("en");
  const [style, setStyle] = useState("formal");
  const [editing, setEditing] = useState<any>(null);
  const [editBody, setEditBody] = useState("");
  const [msg, setMsg] = useState("");

  const load = async () => {
    const res = await apiFetch("/api/documents").catch(() => ({ cv_versions: [], application_documents: [], uploaded_documents: [] }));
    setData(res);
  };

  useEffect(() => {
    load();
  }, []);

  const generateLetter = async (e: React.FormEvent) => {
    e.preventDefault();
    setMsg("");
    try {
      await apiFetch("/api/documents/cover-letter", {
        method: "POST",
        body: JSON.stringify({ employer, job_title: jobTitle, description, language, style }),
      });
      setMsg("Generated personalized cover letter (PDF & DOCX).");
      await load();
    } catch (err: any) {
      setMsg(`Error: ${err.message}`);
    }
  };

  const saveEdit = async (asTemplate: boolean) => {
    if (!editing) return;
    await apiFetch(`/api/documents/${editing.id}`, {
      method: "PUT",
      body: JSON.stringify({ content_text: editBody, is_template: asTemplate }),
    });
    setMsg("Cover letter updated and PDF/DOCX regenerated.");
    setEditing(null);
    await load();
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Documents: CVs & Cover Letters</h1>
        <p className="text-sm text-[var(--fg-muted)]">
          Generate, preview, edit, template, and download truthful PDF and DOCX application materials.
        </p>
      </div>

      {msg && <div className="card p-3 text-sm bg-teal-500/10 border-teal-500/30">{msg}</div>}

      <form onSubmit={generateLetter} className="card p-4 space-y-3">
        <h2 className="font-semibold text-sm flex items-center gap-1.5"><Plus className="w-4 h-4 text-teal-500" /> Generate Position-Specific Cover Letter</h2>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-3 text-xs">
          <input className="input-field" value={employer} onChange={(e) => setEmployer(e.target.value)} placeholder="Employer" required />
          <input className="input-field" value={jobTitle} onChange={(e) => setJobTitle(e.target.value)} placeholder="Position Title" required />
          <select className="input-field" value={language} onChange={(e) => setLanguage(e.target.value)}>
            <option value="en">English</option>
            <option value="de">German (Deutsch)</option>
          </select>
          <select className="input-field" value={style} onChange={(e) => setStyle(e.target.value)}>
            <option value="formal">Formal & Concise</option>
            <option value="detailed">Detailed Technical</option>
          </select>
        </div>
        <textarea className="input-field text-xs min-h-[60px]" value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Paste target job responsibilities & requirements…" />
        <button type="submit" className="btn-primary text-xs">Generate Personalized Cover Letter</button>
      </form>

      {editing && (
        <div className="card p-4 border-teal-500 space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-sm">Editing: {editing.title}</h3>
            <button onClick={() => setEditing(null)} className="btn-secondary text-xs">Close</button>
          </div>
          <textarea className="input-field min-h-[200px] font-mono text-xs" value={editBody} onChange={(e) => setEditBody(e.target.value)} />
          <div className="flex gap-2">
            <button onClick={() => saveEdit(false)} className="btn-primary text-xs flex items-center gap-1"><Save className="w-3.5 h-3.5" /> Save & Rebuild PDF/DOCX</button>
            <button onClick={() => saveEdit(true)} className="btn-secondary text-xs">Save as Reusable Template</button>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">CV Versions ({data.cv_versions?.length || 0})</h2>
          <div className="space-y-2">
            {(data.cv_versions || []).map((cv: any) => (
              <div key={cv.id} className="p-3 rounded-lg bg-[var(--surface-muted)] flex items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold flex items-center gap-1.5"><FileText className="w-3.5 h-3.5 text-teal-500" /> {cv.version_name}</div>
                  <div className="text-[11px] text-[var(--fg-muted)]">{cv.role_focus} · {cv.language?.toUpperCase()} · {formatDateTime(cv.created_at)}</div>
                </div>
                <div className="flex gap-1.5">
                  {cv.pdf_path && <a href={downloadDocumentURL(cv.pdf_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"><Download className="w-3 h-3" /> PDF</a>}
                  {cv.docx_path && <a href={downloadDocumentURL(cv.docx_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"><Download className="w-3 h-3" /> DOCX</a>}
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="card p-4 space-y-3">
          <h2 className="font-semibold text-sm">Cover Letters & Supporting Docs ({data.application_documents?.length || 0})</h2>
          <div className="space-y-2">
            {(data.application_documents || []).map((d: any) => (
              <div key={d.id} className="p-3 rounded-lg bg-[var(--surface-muted)] space-y-1.5 text-xs">
                <div className="flex items-center justify-between gap-2">
                  <div className="font-semibold">{d.title} {d.is_template && <span className="badge bg-teal-500/15 text-teal-400 ml-1">Template</span>}</div>
                  <div className="flex gap-1.5">
                    <button onClick={() => { setEditing(d); setEditBody(d.content_text || ""); }} className="btn-secondary !px-2 !py-1 text-[11px]">Edit</button>
                    {d.pdf_path && <a href={downloadDocumentURL(d.pdf_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"><Download className="w-3 h-3" /> PDF</a>}
                    {d.docx_path && <a href={downloadDocumentURL(d.docx_path)} className="btn-secondary !px-2 !py-1 text-[11px] flex items-center gap-1"><Download className="w-3 h-3" /> DOCX</a>}
                  </div>
                </div>
                <div className="text-[11px] text-[var(--fg-muted)] line-clamp-2">{d.content_text}</div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
