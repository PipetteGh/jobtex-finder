---
name: greenhouse-otp-coordinator
description: Manages Greenhouse Job Board discovery, React-Select/privacy form completion, strictly serialized 1-at-a-time Email OTP queueing, and automatic TLS IMAP Gmail OTP extraction (inspired by lukeramsden/gmail-imap-agent-skill on skills.sh/GitHub) to eliminate manual human-in-the-loop bottlenecks.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "2.1.0"
  category: greenhouse-otp
  sources: "skills.sh, github.com/lukeramsden/gmail-imap-agent-skill"
---

# Greenhouse Integration & Autonomous Gmail TLS IMAP OTP Coordinator

## Greenhouse API & ATS Behavior
1. **Public Job Board API**: Greenhouse boards expose structured JSON listings at `https://boards-api.greenhouse.io/v1/boards/{board_token}/jobs?content=true` (used by Cloudflare, Datadog, Adyen, Pleo, Trustpilot, Contentful, N26, Wise, Monzo, Stripe, GitLab, Coinbase, etc.).
2. **Application Form Controls**:
   - Contact & Identity inputs (`#first_name`, `#last_name`, `#preferred_name`, `#email`, `#phone`, `#country`).
   - React-Select / ARIA comboboxes (`role="combobox"`) for `Country*`, `Location (City)*`, and custom screening questions (`question_*`).
   - Hidden `<input type="file">` for Resume/CV (named dynamically as `CV_<FirstName>_<LastName>.pdf`) plus `"Enter manually"` Cover Letter textarea (and `Cover_Letter_<FirstName>_<LastName>.pdf`).
   - Styled privacy policy acknowledgement checkbox (`Acknowledge/Confirm`) and bottom-of-page `Submit application` button (distinct from the top-of-page `Apply` jump button).
3. **Human Email Security Code (6-8 Character OTP)**:
   - After valid submission, Greenhouse (and select Ashby/Workable boards) displays `"A verification code was sent to <email>. To submit your application, enter the 8-character code to confirm you're a human."` with 8 single-character input boxes (`input[id*="security-input"]` / `input[maxlength="1"]`).
   - Confirmation pages frequently use Unicode curly apostrophes (`We’ve received your application`) and `"Track your application"` — always normalize smart quotes (`[\u2018\u2019]` → `'`) before verifying submission receipts!

## Autonomous Gmail TLS IMAP Auto-OTP Protocol (Zero Manual Friction!)
Adopted from open-source `gmail-imap-agent-skill` patterns (`imap.gmail.com:993` over TLS 1.2+ with Google 16-character App Passwords encrypted at rest with AES-256-GCM in Jobtex Vault):
1. **Opt-In Configuration (`/settings`)**: Each user connects their Gmail address + Google App Password in `/settings` (auto-activates when saved, tested live via `POST /api/settings/gmail/test`, never logged or returned in plaintext).
2. **Serialized Locking & Stale-Lock Auto-Expiry**:
   - Acquires `otpInFlight` + `gmailOTPMu` and tracks consumed OTP codes (`usedOTPCodes`) so no code is ever reused across two concurrent applications.
   - Auto-expires stale `email_otp` locks older than 15 minutes or left over from before a server restart so queues never deadlock.
3. **Employer-Scored IMAP Polling (`FetchLatestApplicationOTP`)**:
   - Polls `imap.gmail.com:993` (`BODY.PEEK`) for up to 35 seconds using the pre-submit trigger timestamp (`otpSearchSince`).
   - Strictly scores emails by ATS sender (`greenhouse`, `ashby`, `workable`, `lever`, `careers`, `recruiting`) and `employerHint` while **excluding** non-job personal OTP senders (Stripe Link, Google 2FA, PayPal, banking).
   - Extracts 8-character Greenhouse security codes or 6-digit numeric OTPs and submits into the kept-alive Playwright session, handing the normalized confirmation page to the independent Auditor to mark `submitted`!
4. **Ironclad Payment / Checkout Guardrail**: Immediately aborts before filling or clicking Submit on any payment/paywall checkout page (`checkout.stripe.com`, `paypal.com`, `paddle.com`, `"Card number"`, `"Total due"`, `"1-Month Plan"`) so paid job boards never trigger payment flows or Link OTPs.
5. **Security Boundary**: Gmail Auto-OTP ONLY reads job application verification emails from the user's own authorized mailbox; interactive CAPTCHAs (reCAPTCHA / Turnstile / hCaptcha) and login walls ALWAYS pause cleanly for human assistance.
