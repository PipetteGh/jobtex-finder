---
name: voltagent-browser-application-suite
description: Curated agent-skill suite adapted from VoltAgent/awesome-agent-skills (webapp-testing, serpapi-web-search, crawl-markdown, pdf, voltagent-best-practices) to maximize verified job application submission success across any website.
license: MIT
metadata:
  author: jobtex-voltagent-suite
  version: "1.0.0"
  source: https://github.com/VoltAgent/awesome-agent-skills
  category: browser-automation
---

# VoltAgent-Inspired Autonomous Application Skill Suite

Combines proven engineering patterns from [VoltAgent/awesome-agent-skills](https://github.com/VoltAgent/awesome-agent-skills) into Jobtex-Finder's multi-agent pipeline:

1. **Structured Web Search & Fallback (`serpapi-web-search` pattern)**:
   - Use multi-angle site-scoped queries (`discover_web_search`) to find direct ATS application URLs and new country-specific career portals on the open web.
   - When an aggregator listing fails or lacks an embedded form, pivot via `ats_web_search_fallback` to locate the employer's direct ATS form.
2. **Playwright Webapp Inspection & Verification (`anthropics/webapp-testing` pattern)**:
   - Inspect live DOM snapshots including `clickables`, `inputs`, `<select>` `options`, `radios`, `errors`, and `iframes` across both Light DOM and open Shadow DOM.
   - Verify post-submit state independently (confirmation text, reference ID, URL redirect, or HTTP 2xx POST) before marking `submitted`.
3. **Clean DOM & Content Extraction (`crawlbase/crawl-markdown` pattern)**:
   - Block heavy media, fonts, analytics/tracking scripts, and non-CAPTCHA images for 2x-4x faster page loads while preserving full form interactivity.
4. **Candidate-Grounded Form & PDF Fidelity (`anthropics/pdf` pattern)**:
   - Attach clean, ATS-readable PDFs (`CV_<FirstName>_<LastName>.pdf`, `Cover_Letter_<FirstName>_<LastName>.pdf`) only after verifying the role is submittable.
   - Ground every form field (`gender`, `salutation`, `pronouns`, `ethnicity`, `citizenship`, `country`, `skills`, `current_title`, `years_of_experience`) strictly in the candidate's verified profile and CV.
5. **Bounded Self-Improvement Loop (`voltagent-best-practices` + `loopy` pattern)**:
   - Observe → Choose → Act → Verify → Record across up to 3 LLM-guided DOM replanning steps (`dom_guided`, `deep_hunt`, `field_repair`, `stealth_camoufox`, `ats_web_search_fallback`), persisting learned selectors and error-fix rules for future runs.
