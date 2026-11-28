---
name: gmail-application-followup
description: Autonomous Gmail post-application follow-up worker that monitors the user's connected Gmail inbox (TLS 1.2+ IMAP) AND authenticated ATS candidate dashboards (such as JOIN.com) for incomplete applications or verification magic links, then opens and completes every pending step automatically via Playwright/Camoufox without human intervention.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "2.0.0"
  category: gmail-followup
  sources: "skills.sh, github.com/lukeramsden/gmail-imap-agent-skill, github.com/Forward-Future/loopy"
---

# Gmail Post-Application Follow-Up & Continuation Form Automator

## Problem Solved
Employers and European/global ATS platforms (JOIN.com, Personio, Softgarden, Recruitee, Workday, Teamtailor, Greenhouse) frequently email `"Reminder: Complete your application"` or `"Sign in and continue your application"` magic links after initial interest or form entry. On platforms like **JOIN.com**, individual reminder tokens expire after 1 hour (`/auth/candidates/invalid-login-token`), and forms use multi-step React/Chakra UI wizards (`CV -> Salary Expectation -> Start Availability -> Screening Questions -> Review -> Confirm & Apply`).

## Autonomous Execution Protocol (Loopy Bounded Cycle)
1. **Connected Gmail Prerequisite**: Activates automatically whenever the user has connected Gmail + Vault-encrypted Google App Password in `/settings`.
2. **Deep TLS IMAP Scan (`FetchApplicationFollowUpLinks` & `FetchLatestJoinMagicLink`)**:
   - Polls `imap.gmail.com:993` over TLS 1.2+ using non-destructive `BODY.PEEK` across recent messages (7-day window, up to 160 messages per scan).
   - Extracts action links AND detects fresh/expired magic links cleanly.
3. **Persistent JOIN.com Session & Dashboard Recovery (`completePendingJoinApplications`)**:
   - Persists authenticated `storageState` in `data/browser-profiles/join_storage_state.json`.
   - If the saved JOIN session is expired when handling JOIN reminders or inline `/apply/authentication` pages, requests a fresh magic link for the user's email, retrieves the `verify-login-link` automatically via Gmail IMAP, navigates to it to establish a live session, and saves `storageState`.
   - Reads `https://join.com/talent/applications` (`GetTalentApplications` GraphQL) to find EVERY `status: "INCOMPLETE"` online application even when individual email tokens already expired.
   - Walks every step truthfully (`CV`, monthly EUR `salaryExpectationAmount`, `[role="radio"]` availability & skill/language questions via real Playwright clicks, checkboxes, textareas) up to `Bestätigen & bewerben` / `Confirm & apply`, verifies submission confirmation, and records proof in PostgreSQL (`applications` + `application_evidence`).
4. **Honest Outcome Deduplication**:
   - **ONLY** marks a Gmail follow-up key as processed when the browser confirms `submitted`, `confirmed`, `already_submitted`, or cleanly `captcha_skipped` — NEVER marks transient network errors or expired-token failures as completed.
   - Continues strictly obeying SSRF, candidate-fact truthfulness, and zero-CAPTCHA-bypass guardrails.
