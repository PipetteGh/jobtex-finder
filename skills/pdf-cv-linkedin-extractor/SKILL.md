---
name: pdf-cv-linkedin-extractor
description: High-accuracy layout-aware PDF, CV, and LinkedIn Save-to-PDF extraction using pdfplumber (2-column LinkedIn sidebar separation), pypdf, Poppler pdftotext, and row-grouped Go PDF fallback — distilled from anthropics/skills pdf methodology so every uploaded CV or LinkedIn PDF accurately populates Full Name, Headline, Contact, Summary, Skills, Work Experience, Education, and Certifications.
version: 1.0.0
author: Jobtex-Finder Document Intelligence (incorporating anthropics/skills pdf methodology)
tags:
  - pdf
  - cv-extraction
  - linkedin-pdf
  - pdfplumber
  - pypdf
  - document-parsing
---

# High-Accuracy PDF, CV & LinkedIn PDF Extraction (`pdf-cv-linkedin-extractor`)

Based on Anthropic's official `anthropics/skills` PDF processing methodology (`ANTHROPIC_PDF_REFERENCE.md`) and tailored specifically for **multi-column resumes** and **LinkedIn "Save to PDF" exports**.

## Multi-Tier Extraction Pipeline (`backend/internal/candidate/extractor.go`)

1. **Tier 1 — Column-Aware Python `pdfplumber` / `pypdf` Extractor (Primary):**
   - Automatically detects **LinkedIn "Save to PDF" 2-column layouts** (left sidebar `< 34%` width: `Contact`, `Top Skills`, `Languages`, `Certifications`, `Honors-Awards`; right main column `>= 34%` width: `Full Name`, `Headline`, `Location`, `Summary`, `Experience`, `Education`).
   - Extracts each column cleanly in reading order so sidebar text never collides with Work Experience or Education lines.
   - Falls back smoothly to `pypdf.PdfReader` when `pdfplumber` is not installed.
2. **Tier 2 — Poppler `pdftotext -layout -enc UTF-8`:**
   - Used when Poppler is available and Python extraction is unavailable.
3. **Tier 3 — Row-Grouped Pure-Go `ledongthuc/pdf` (`GetTextByRow()`):**
   - Reconstructs line breaks and word spacing by Y/X coordinates instead of `GetPlainText(nil)` (which glues words/lines together).
4. **Tier 4 — Structured Candidate Parsing (`ParseCandidateText` + LLM Enrichment):**
   - Extracts `full_name`, `headline`, `email`, `telephone`, `city`, `country`, `linkedin_url`, `professional_summary`, `skills`, `experience`, `education`, and `certifications` with strict zero-fabrication provenance.

## LinkedIn Data Sources Supported
- **Official LinkedIn PDF Export** (`LinkedIn Profile -> More -> Save to PDF`) — recommended & 100% accurate.
- **Official LinkedIn Data Export JSON / ZIP** (`Settings & Privacy -> Get a copy of your data`).
- **Any CV / Resume PDF or DOCX** (single-column, 2-column, Canva, Word, LaTeX, Europass).
- **LinkedIn Profile URL** — validated and linked cleanly without bypassing LinkedIn's `HTTP 999 / authwall` access control.
