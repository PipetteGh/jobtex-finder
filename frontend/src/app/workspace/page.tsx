"use client";

import React, { useEffect, useState } from "react";
import { Download, FileText, FolderOpen, RefreshCw, Search } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { apiFetch, downloadDocumentURL, formatDateTime } from "@/lib/api";

export default function WorkspacePage() {
  const [files, setFiles] = useState<any[]>([]);
  const [dataDir, setDataDir] = useState("");
  const [search, setSearch] = useState("");
  const [cat, setCat] = useState("");

  const load = async () => {
    const res = await apiFetch<{ files: any[]; data_dir: string }>("/api/workspace/files").catch(() => ({ files: [], data_dir: "" }));
    setFiles(res.files || []);
    setDataDir(res.data_dir || "");
  };

  useEffect(() => {
    load();
  }, []);

  const categories = Array.from(new Set(files.map((f) => f.category)));
  const filtered = files.filter((f) => {
    if (cat && f.category !== cat) return false;
    if (!search.trim()) return true;
    return String(f.name || "").toLowerCase().includes(search.toLowerCase()) || String(f.relative || "").toLowerCase().includes(search.toLowerCase());
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight flex items-center gap-2">
            <FolderOpen className="w-5 h-5" /> Workspace Artifact Explorer
          </h1>
          <p className="text-sm text-muted-foreground">
            Confined browser over generated PDF/DOCX CVs, cover letters, uploaded candidate exports, Playwright screenshots, and encrypted backups.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={load}>
          <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Refresh
        </Button>
      </div>

      <div className="card p-4 space-y-4">
        <div className="flex flex-wrap items-center gap-2.5">
          <div className="relative flex-1 min-w-[220px]">
            <Search className="w-4 h-4 absolute left-3 top-2.5 text-muted-foreground" />
            <Input className="pl-9 h-9 text-xs" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search artifact filename…" />
          </div>
          <select className="input-field !w-60 text-xs" value={cat} onChange={(e) => setCat(e.target.value)}>
            <option value="">All Categories ({files.length})</option>
            {categories.map((c) => (
              <option key={c} value={c}>{c}</option>
            ))}
          </select>
          {dataDir && <span className="text-[11px] font-mono text-muted-foreground truncate max-w-xs">{dataDir}</span>}
        </div>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Artifact</TableHead>
              <TableHead>Category</TableHead>
              <TableHead>Size</TableHead>
              <TableHead>Modified</TableHead>
              <TableHead className="text-right">Action</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {filtered.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center text-muted-foreground py-8 text-xs">
                  No workspace artifacts generated yet.
                </TableCell>
              </TableRow>
            ) : (
              filtered.map((f) => (
                <TableRow key={f.path}>
                  <TableCell className="font-mono text-xs flex items-center gap-2">
                    <FileText className="w-3.5 h-3.5 text-muted-foreground shrink-0" />
                    <span className="truncate max-w-md">{f.relative}</span>
                  </TableCell>
                  <TableCell><Badge variant="secondary" className="text-[10px]">{f.category}</Badge></TableCell>
                  <TableCell className="text-xs font-mono">{(Number(f.size_bytes || 0) / 1024).toFixed(1)} KB</TableCell>
                  <TableCell className="text-xs text-muted-foreground">{formatDateTime(f.modified_at)}</TableCell>
                  <TableCell className="text-right">
                    <a href={downloadDocumentURL(f.path)} className="btn-secondary !py-1 !px-2.5 text-xs inline-flex items-center gap-1">
                      <Download className="w-3 h-3" /> Download
                    </a>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
