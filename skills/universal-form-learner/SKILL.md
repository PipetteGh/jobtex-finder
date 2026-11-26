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

1. **Multi-Hop Entry Discovery**:
   - Follows up to 2 ATS entry hops across both `<a>` links and `<button>` triggers (`Apply`, `I'm interested`, `Ich bin interessiert`, `Jetzt bewerben`, Lever `/apply`) while excluding blog/guide/policy links.
   - Re-checks anti-bot gates (reCAPTCHA v2, hCaptcha, Cloudflare Turnstile, FriendlyCaptcha / `Anti-Roboter-Verifizierung`, login walls) after every hop and pauses cleanly without bypassing.
2. **Self-Correcting Domain Memory**:
   - Loads previously learned `(domain, selector, label, field_key)` rules from `data/learned_form_mappings.json` and validates each rule against the latest semantic classifier so stale mappings self-heal automatically.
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
