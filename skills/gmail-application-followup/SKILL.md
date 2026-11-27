---
name: gmail-application-followup
description: Autonomous Gmail post-application follow-up worker that monitors the user's connected Gmail inbox (TLS 1.2+ IMAP) for employer emails requiring the candidate to click a confirmation/continuation link or fill out a follow-up "Complete Your Application" form, then opens and completes them automatically via Playwright without human intervention.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: gmail-followup
  sources: "skills.sh, github.com/lukeramsden/gmail-imap-agent-skill"
---

# Gmail Post-Application Follow-Up & Continuation Form Automator

## Problem Solved
Many employers and European/global ATS platforms (Personio, Softgarden, Recruitee, Workday, Teamtailor, Greenhouse questionnaires, custom career portals) send a follow-up email right after initial submission asking the candidate to:
- Click a confirmation/verification link (`"Confirm your application"`, `"Verify your email to finalize"`)
- Complete a secondary form or screening questionnaire (`"Complete your application"`, `"Continue your application"`, `"Additional questions required"`, `"Bewerbung abschließen"`,`"Complete Application"`,  `"Sollicitatie afronden"`)

Without automation, candidates have to manually open their inbox and finish those forms one by one.

## Autonomous Execution Protocol
1. **Connected Gmail Prerequisite**: Activates automatically whenever the user has connected their Gmail + Vault-encrypted Google App Password in `/settings` (`gmail_otp_enabled = true`).
2. **Periodic & On-Demand TLS IMAP Scan (`FetchApplicationFollowUpLinks`)**:
   - Polls `imap.gmail.com:993` over TLS 1.2+ every 3 minutes (and on demand via `POST /api/settings/gmail/process-followups`) using non-destructive `BODY.PEEK`.
   - Identifies employer follow-up emails from the last 48 hours whose subject or body requests action (`complete your application`, `continue your application`, `finish your application`, `confirm your application`, `additional questions`, `complete your profile`, `verify your application`, `bewerbung abschließen`, `sollicitatie voltooien`).
   - Strictly **excludes** rejection emails, newsletters, personal banking/Stripe/Google emails, and pure confirmation receipts with no action required.
3. **High-Precision Action URL Extraction**:
   - Decodes quoted-printable (`=3D`, soft line breaks), Base64, and HTML entities cleanly.
   - Scores `<a href="...">` anchors and plain URLs, selecting the primary ATS/application continuation link while strictly rejecting `unsubscribe`, `privacy`, `terms`, social media links, tracking pixels, and payment checkouts (`checkout.stripe.com`, `paypal.com`).
4. **Idempotent Deduplication**:
   - Persists every processed `Message-ID` / action URL hash in PostgreSQL (`gmail_processed_followups`) so no email link is ever processed twice.
5. **Position-Matched Form Completion & Audit**:
   - Matches each follow-up email back to the exact `applications` row (by employer name, subject, and sender) and loads the **exact position-tailored CV (`CV_<FirstName>_<LastName>.pdf`), tailored Cover Letter (`Cover_Letter_<FirstName>_<LastName>.pdf` + text), and verified candidate profile fields** that were used to apply for that specific position.
   - Opens the follow-up URL through SSRF-guarded `browser-service` (`FillOrSubmitApplication` with `deep_hunt`, automatically escalating to a `field_repair` second pass if additional required questions appear), submits cleanly under the user's approval policy, records proof in `application_evidence`, and marks the matched application `submitted` once confirmed.
   - Still enforces all safety boundaries: never enters payment checkouts and never bypasses interactive CAPTCHAs.
