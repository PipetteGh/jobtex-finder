---
name: universal-form-learner
description: Generalized self-learning form intelligence skill capable of inspecting, learning, filling, uploading documents to, and submitting ANY web application form (Greenhouse, Lever, SmartRecruiters, Workday, Ashby, Softgarden, Personio, Arbeitnow, Recruitee, and custom employer career portals).
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: universal-automation
---

# Universal Self-Learning Form Filler & Applicator

## Architecture (Generalized Across All Web Forms)
Instead of hardcoding brittle per-site scripts or fragmenting knowledge across narrow role skills, `universal-form-learner` uses a **6-phase adaptive control loop** that works on any web form and continuously improves its persistent knowledge store (`data/learned_form_mappings.json`):

1. **Multi-Hop Entry Discovery (Query-String-Safe)**:
   - Follows up to 6 ATS entry hops across `<a>` links, `<button>` triggers, and canonical `URL.pathname` fast-paths (`arbeitnow.* -> /apply`, `remoteok.com -> /l/:id`, `recruitee.com -> /c/new`, `lever.co -> /apply`, `ashbyhq.com -> /application`, `workable.com -> /apply/`) while strictly excluding blog/guide/policy links and third-party `"Apply with Indeed/LinkedIn/Xing"` traps.
   - Re-checks visible interactive anti-bot gates (reCAPTCHA v2, hCaptcha, Cloudflare Turnstile, FriendlyCaptcha, login-to-apply modals like `Giriş Yap & Başvur`) after every hop and after Submit/Repair, pausing cleanly without bypassing.
2. **Self-Correcting Domain & Error-to-Skill Memory**:
   - Loads previously learned `(domain, selector, label, field_key)` rules AND `error_fix_rules` (both per-domain and global `"*"`) from `data/learned_form_mappings.json`, automatically syncing `skills/learned-ats-form-mappings/SKILL.md`.
   - Whenever any submission hits missing required fields or validation errors, `learnFromSubmissionErrors()` extracts the missing labels, persists reusable truthful fix strategies, and immediately re-runs fill+submit in the same session.
3. **Accessibility-First Semantic Control Classification** *(aligned with `skills.sh` Playwright best practices)*:
   - Resolves human intent for every form control using accessible names (`<label for>`, ancestor `<label>`, `aria-label`, field wrapper `<label>`, `placeholder`, `name`, `id`).
   - Distinguishes screening questions (`willing_to_relocate`, `visa_sponsorship`, `currently_in_job_location`, `language_question`, `years_experience_question`) from contact/identity fields (`first_name`, `last_name`, `full_name`, `email`, `phone`, `country`, `city`, `linkedin`, `github`, `portfolio`, `current_employer`, `cover_letter`, `source`).
4. **Universal Widget Handling**:
   - **Native `<select>`**: matches label, value, or safe international fallback.
   - **React-Select & ARIA Combobox (`role="combobox"`, `aria-autocomplete="list"`)**: clicks input → types filter → waits for `[role="option"]` → if 0 options match (e.g. phrasing like `"I am willing to relocate"` vs `"Yes"`), clears the filter so all options open and semantically picks the truthful matching option!
   - **Documents & Uploads**: handles both visible and visually-hidden `<input type="file">` controls behind custom Attach buttons, plus `"Enter manually"` cover-letter textareas.
   - **Styled & ARIA Checkboxes**: checks authorized legal/privacy/GDPR boxes via Playwright, `[role="checkbox"][aria-checked="false"]`, and direct DOM `.click()` while skipping marketing/newsletter opt-ins.
5. **Priority-Ordered Multi-Step & Submit Resolution**:
   - Advances multi-step wizards (`Next Step`, `Continue`, `Weiter`) up to 4 pages, re-running the universal filler on every step.
   - Selects the real bottom-of-form Submit control (`#submit-application-btn`, `form button[type="submit"]`, `Submit application`, `Bewerbung absenden`) in strict priority order so top-of-page `"Apply"` jump buttons are never mistaken for Submit!
6. **Post-Submit Self-Healing Repair Pass & Audit Verification**:
   - If confirmation is not detected and `:invalid` fields or `[role="alert"]` errors remain, runs a targeted repair pass, persists newly discovered selectors/blockers, and retries Submit once.
   - Marks `submitted` **ONLY** with verified confirmation text or reference number; otherwise logs exact missing required fields and validation errors.
