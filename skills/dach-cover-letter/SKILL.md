---
name: dach-cover-letter
description: Employer-specific English and German (Anschreiben) cover letter synthesis tailored to DACH and European cybersecurity, cloud, and engineering vacancies.
license: MIT
metadata:
  author: jobtex-finder
  version: "1.0.0"
  category: document-generation
---

# DACH & European Cover Letter Playbook

## Localization Rules
- **Language Detection**: Draft in formal German (*Anschreiben*, Sie-Form, DIN 5008 structure) when a DACH vacancy description is written exclusively in German; otherwise draft in crisp international business English.
- **Evidence Grounding**: Connect 2–3 verified achievements from the candidate's approved experience directly to the vacancy's mandatory requirements and employer domain.
- **No Boilerplate Fluff**: Avoid generic filler openings; reference the exact position title, company name, key stack matches (e.g., AWS, Kubernetes, Zero Trust, SIEM), availability/notice period, and work authorization status accurately.
- **Dual Output**: Render both ATS-friendly PDF and editable OOXML DOCX stored under `application_documents` and linked to the target `application_id`.
