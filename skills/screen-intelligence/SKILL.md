---
name: screen-intelligence
description: Visual and structural Screen Intelligence for browser agents. Combines viewport screenshots, element bounding-box geometry, visible headings, active modals/overlays, step indicators, select options, radio groups, and alert errors to plan actions and independently verify outcomes.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: browser-intelligence
---

# Screen Intelligence

## Capabilities
1. **Rich Screen State Capture (`/api/browser/screen-intel` & `extractDomSnapshot`)**:
   - Captures viewport screenshot (`fullPage: false`) plus structured visual/DOM context:
     - `headings`: top visible `h1`/`h2`/`h3` text to identify the exact page stage (job description, step 2 of 4, review, confirmation).
     - `modals`: visible `[role="dialog"]` / modal banners (cookie consents, login prompts, confirmation dialogs, error toasts).
     - `step_indicator`: detected multi-step wizard progress (`Step 2 of 4`, `aria-current="step"`).
     - `clickables` & `inputs`: visible controls with bounding-box coordinates (`rect: {x, y, w, h}`), `<select>` `options`, and grouped `radios`.
     - `errors`: visible validation alerts and field errors.
     - `visible_text_summary`: compact visible body text for grounded planning and verification.
2. **Planning & Verification**:
   - Feeds Screen Intelligence directly into the multi-step ARTEX LLM replanner alongside verified candidate CV facts so the planner sees what is actually on screen.
   - Feeds post-submit screen state into the independent Verification Auditor (`verifyAndAuditSubmission`) to confirm genuine employer receipts, reference IDs, or confirmation redirects—and cleanly detect CAPTCHA/Security-check gates without bypassing them.
