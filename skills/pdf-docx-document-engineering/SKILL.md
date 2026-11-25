---
name: pdf-docx-document-engineering
description: ATS-compliant single-column PDF and editable OOXML DOCX generation guidelines ensuring clean text extraction, Unicode handling, and zero visual layout corruption.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: document-generation
  roles: cv_intelligence,cover_letter
---

# ATS PDF & OOXML DOCX Document Engineering Playbook

## Formatting & Compatibility Invariants
1. **Single-Column ATS Readability**: Avoid multi-column tables, text boxes, or embedded raster images for core CV text so Greenhouse, Workday, Lever, Personio, and SAP SuccessFactors parsers extract 100% of skills and dates cleanly.
2. **Dual Artifact Parity**: Generate both `.pdf` (for immediate upload) and `.docx` (for operator fine-tuning) for every Master CV, Tailored CV, and Cover Letter under `data/documents/`.
3. **Typography & Margins**: Use clean standard fonts, clear section headings (`Professional Summary`, `Core Skills`, `Experience`, `Education`, `Certifications`, `Languages`), consistent spacing, and automatic page breaks.
4. **European / DACH Conventions**: Support DIN 5008 business-letter structure for German *Anschreiben* (sender block, recipient block, date, bold subject line, formal *Sehr geehrte Damen und Herren* salutation, *Mit freundlichen Grüßen*).
5. **Integrity Check**: Verify non-zero file size and valid PDF (`%PDF-`) / ZIP OOXML (`PK`) headers before recording the artifact in `cv_versions` or `application_documents`.
