---
name: universal-job-application-learner
description: Profession-agnostic, country-agnostic universal self-learning playbook that works across ALL industries, roles, ATS portals, CV/work-experience tailoring, Gmail Auto-OTP, and resilient checkpoint recovery for every user on Jobtex-Finder.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "2.0.0"
  category: universal-self-learned
---

# Universal All-Professions Self-Learning Job Search & Application Playbook

## Universal Scope (Works For Every Profession, Industry & Country)
This single unified self-learning skill governs autonomous discovery, truthful tailoring, form submission, and continuous improvement for **any** candidate across **any** profession (Software, IT, Healthcare, Finance, Logistics/Warehouse, Operations, Marketing, Sales, HR, Legal, Mechanical/Civil/Electrical Engineering, Design, Education, Consulting, Hospitality, and more) in **any** country worldwide:

1. **Dynamic Candidate Grounding (Zero Hardcoding)**:
   - Reads all identity, education, contact, country, LinkedIn, skills, and work history strictly from the signed-in user's isolated `candidate_profiles` record.
   - Generates clean candidate-specific filenames (`CV_<FirstName>_<LastName>.pdf`, `Cover_Letter_<FirstName>_<LastName>.pdf`).
2. **Truthful Work-Experience & CV Tailoring**:
   - **Immutable facts**: Employer/company names, employment dates, education institutions/degrees, LinkedIn URL, email, phone, country, certifications, and languages NEVER change.
   - **Adaptive framing**: Headline/tag, professional summary, verified skill ordering, work-experience role emphasis, and real responsibility/achievement bullets are continuously enhanced to align directly with each target vacancy's vocabulary and priorities.
3. **Adaptive Multi-Portal & Multi-Country Discovery**:
   - Dynamically expands across direct ATS feeds (`ca_direct`, `it_direct`, `lu_direct`, `jo_direct`, `de_direct`, `uk_ashby`, `uk_greenhouse`, `nl_direct`, `dk_direct`, `gr_direct`, `tr_direct`, `us_ashby`, `us_greenhouse`, `ashby`, `greenhouse`, `lever`, `workable`, `arbeitnow`, `smartrecruiters`) plus 650+ global country directories seeded in the default PostgreSQL database.
4. **Resilient Checkpointing & Auto-Resume**:
   - Saves durable PostgreSQL `execution_checkpoints` at every stage (`goal_parsed`, `portal_discovered`, `vacancy_analyzed`, `documents_tailored`, `form_opened`, `paused_transient`, `submitted`).
   - Automatically recovers and resumes from the exact saved checkpoint after system restarts, network interruptions, or temporary LLM disconnects until the task goal is achieved.
5. **Continuous Live Self-Improvement**:
   - Every completed or recovered campaign appends newly learned portal patterns, ATS selectors, confirmation phrases, and conversion lessons directly into this universal playbook and `universal-form-learner` so every future user and profession immediately benefits.

## Universal Self-Learning Update (2026-11-27 16:48 UTC · Self-Learned Playbook: recruitment-canada · Task ee3c2f36)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 30 applications for  in Canada.
- Target roles:  | Markets: Canada
- Observed yield: 157 vacancies discovered, 32 verified submissions, 0 staged for human approval/CAPTCHA, 2 uncertain.
- Custom career boards inspected: https://www.jobbank.gc.ca/jobsearch/jobsearch, https://workintech.ca/jobs, https://www.eluta.ca (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.
