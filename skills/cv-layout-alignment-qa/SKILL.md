---
name: cv-layout-alignment-qa
description: Validates that generated PDF and DOCX CVs and cover letters have clean typography, proper section alignment, accurate universities/programmes/certificates, and zero OCR garbage or markdown artifacts before any job application is submitted.
---

# CV & Cover Letter Layout Alignment QA

## Purpose
Ensure every generated CV (`.pdf` and `.docx`) and cover letter (`.pdf` and `.docx`) is cleanly arranged, readable, ATS-friendly, and 100% accurate before being attached to an application.

## Mandatory Pre-Apply Checks
1. **File Integrity**: Both PDF and DOCX outputs must exist on disk and exceed 1 KB.
2. **Header & Contact Alignment**: Full name, headline, email, phone, location, and LinkedIn URL must be cleanly formatted with no clipped text or placeholder tokens.
3. **Education Accuracy**: Every university/school entry must have a verified institution name, degree, programme/field of study, and date range — never split across broken lines or containing empty `(-)` markers.
4. **Certifications Hygiene**: Only relevant, complete professional licenses and certificates may appear; strip standalone years, publisher-only fragments, or empty parentheses `()`.
5. **Experience & Typography**: Job titles, employers, locations, and date ranges must never overlap horizontally; section headings must not orphan at the bottom of a page.
6. **Cover Letter Cleanliness**: Strip any raw markdown (`**`, `###`, code fences) so business correspondence renders cleanly in both PDF and Word.
7. **Gate Enforcement**: If any check fails, hold the application out of `ready_for_review` and surface the QA notes.
