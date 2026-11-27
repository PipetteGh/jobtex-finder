---
name: uncertain-submission-recovery
description: Self-learning recovery playbook that diagnoses submission_uncertain ATS forms, handles React-Select comboboxes, visually-hidden privacy checkboxes, truthful screening questions, and retries failed forms automatically.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: self-learning
---

# Self-Learning Uncertain Submission Recovery Playbook

## Purpose
Minimize `submission_uncertain` outcomes by inspecting live post-submit DOM validation errors, learning exact field/combobox/checkbox patterns per ATS domain, and retrying with targeted repairs instead of abandoning forms.

## Recovery & Learning Loop
1. **React-Select & ARIA Combobox Selection**: When an input has `role="combobox"` or `aria-autocomplete="list"` (e.g., Greenhouse `Country*`, `Location (City)*`, and custom screening dropdowns), click → type filter → wait for `[role="option"]` → click the matching option so React state commits the value.
2. **Visually-Hidden Styled Checkboxes**: Detect privacy/GDPR/acknowledgement checkboxes (`Acknowledge/Confirm`, `Candidate Privacy Policy`) even when styled with `opacity: 0`, and check them via `<label>` click or `{ force: true }` when operator legal consent is authorized.
3. **Truthful Screening Responses**: Answer relocation, work-authorization/visa, language fluency, and years-of-experience dropdowns strictly from verified candidate facts without ever fabricating qualifications.
4. **Adaptive Post-Submit Self-Learning Repair Pass**: If Submit does not produce confirmation and required/invalid fields remain visible, extract those exact missing field labels via `learnFromSubmissionErrors()`, persist reusable error-to-fix rules into `data/learned_form_mappings.json` (and `skills/learned-ats-form-mappings/SKILL.md`), apply targeted repairs (ISO dates, numeric annual salary, verified education/citizenship/employer/title, fluent languages, async Location city fallback, truthful negative declarations), and retry submission automatically.
5. **Respect Anti-Bot, OTP & Auth Walls**: Never bypass CAPTCHA, FriendlyCaptcha, hCaptcha, Turnstile, Email OTPs, or login walls; capture exact diagnostics, serialize Greenhouse Email OTPs 1-at-a-time, and pause cleanly for human completion.
