---
name: greenhouse-otp-coordinator
description: Manages Greenhouse Job Board discovery, React-Select/privacy form completion, strictly serialized 1-at-a-time Email OTP queueing, and automatic TLS IMAP Gmail OTP extraction (inspired by lukeramsden/gmail-imap-agent-skill on skills.sh/GitHub) to eliminate manual human-in-the-loop bottlenecks.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "2.0.0"
  category: greenhouse-otp
  sources: "skills.sh, github.com/lukeramsden/gmail-imap-agent-skill"
---

# Greenhouse Integration & Autonomous Gmail TLS IMAP OTP Coordinator

## Greenhouse API & ATS Behavior
1. **Public Job Board API**: Greenhouse boards expose structured JSON listings at `https://boards-api.greenhouse.io/v1/boards/{board_token}/jobs?content=true` (used by Cloudflare, Datadog, Stripe, GitLab, Coinbase, etc.).
2. **Application Form Controls**:
   - Contact & Identity inputs (`#first_name`, `#last_name`, `#preferred_name`, `#email`, `#phone`, `#country`).
   - React-Select / ARIA comboboxes (`role="combobox"`) for `Country*`, `Location (City)*`, and custom screening questions (`question_*`).
   - Hidden `<input type="file">` for Resume/CV (named dynamically as `CV_<FirstName>_<LastName>.pdf`) plus `"Enter manually"` Cover Letter textarea (and `Cover_Letter_<FirstName>_<LastName>.pdf`).
   - Styled privacy policy acknowledgement checkbox (`Acknowledge/Confirm`) and bottom-of-page `Submit application` button (distinct from the top-of-page `Apply` jump button).
3. **Human Email Security Code (6-8 Character OTP)**:
   - After valid submission, Greenhouse (and select Ashby/Workable boards) displays `"A verification code was sent to <email>. To submit your application, enter the 8-character code to confirm you're a human."` with 8 single-character input boxes (`input[id*="security-input"]` / `input[maxlength="1"]`).

## Autonomous Gmail TLS IMAP Auto-OTP Protocol (Zero Manual Friction!)
Adopted from open-source `gmail-imap-agent-skill` patterns (`imap.gmail.com:993` over TLS 1.2+ with Google 16-character App Passwords encrypted at rest with AES-256-GCM in Jobtex Vault):
1. **Opt-In Configuration (`/settings`)**: Each user can connect their own Gmail address + Google App Password in `/settings` (tested live via `POST /api/settings/gmail/test`, never logged or returned in plaintext).
2. **Strictly Serialized Single-Slot Lock**: Before submitting any Greenhouse / OTP-gated application, Jobtex acquires `otpInFlight` so only ONE OTP email is ever triggered at a time (preventing code collisions).
3. **Automatic IMAP Polling (`FetchLatestApplicationOTP`)**:
   - The moment Playwright detects `otp_required`, the worker polls `imap.gmail.com:993` (`BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE)]` + `BODY.PEEK[TEXT]`) for up to 35 seconds.
   - Decodes quoted-printable, Base64, and HTML bodies cleanly; filters by arrival timestamp (`>= triggeredAt - 2m`) and employer/ATS sender match.
   - Extracts 8-character alphanumeric Greenhouse codes (e.g. `8xK4mN2p`) or 6-digit numeric OTPs via context-anchored & standalone-line regexes while rejecting plain English noise words.
   - Immediately calls `SubmitOTP` into the kept-alive Playwright session and hands the confirmation page to the independent Auditor to mark `submitted` with receipt proof!
4. **Graceful Human Fallback**: If Gmail Auto-OTP is disabled or no verification email arrives within 35 seconds, Jobtex seamlessly pins the kept-alive session (15-minute TTL) to `/approvals` for manual one-click entry and auto-advances the queue on verification.
5. **Security Boundary**: Gmail Auto-OTP ONLY reads email verification codes from the user's own authorized mailbox; interactive CAPTCHAs (reCAPTCHA / Turnstile / hCaptcha) and login walls ALWAYS pause cleanly for human assistance.
