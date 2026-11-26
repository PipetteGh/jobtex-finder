---
name: linkedin-cv-deep-extraction
description: Deeply extracts education (universities, degrees, programmes), work experience (roles, employers, dates, responsibilities), certifications, and skills from LinkedIn profiles or uploaded CVs, supporting operator review and editing before generating final executive CVs.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: candidate-intelligence
  roles: cv_intelligence,linkedin_intelligence,qa_worker
---

# LinkedIn & CV Deep Extraction Playbook

Use this skill whenever ingesting a LinkedIn profile/export or an uploaded CV (PDF, DOCX, DOC, TXT) so all structured fields are accurate, complete, and editable before final CV/cover-letter generation.

## Extraction Accuracy Rules
1. **Education Integrity**: Preserve full university/institution names, degree titles (`MSc`, `BSc`, `Diploma`), exact programmes/fields of study, honors/GPA, and date spans. Never split a single degree line across multiple bogus entries.
2. **Work Experience Precision**: Group job title, employer, location, start/end dates, and bullet responsibilities together. Preserve measurable achievements without inventing metrics.
3. **Certification Hygiene**: Extract complete certification names, issuing organizations, and years. Discard standalone year tokens, page headers, or irrelevant/redundant entries.
4. **Human-in-the-Loop Editability**: Persist extracted records cleanly so the candidate can inspect, edit, add, or remove any education, experience, certification, or skill entry on `/candidate` and save before generating final PDF/DOCX CVs.
5. **Pre-Apply Alignment Check**: Always pair with `cv-layout-alignment-qa` so the final generated CV meets executive formatting standards.
