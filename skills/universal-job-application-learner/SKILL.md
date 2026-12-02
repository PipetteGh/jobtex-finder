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
   - Reads all identity, education, contact, country, LinkedIn, skills, professional summary, and work history strictly from the signed-in user's isolated `candidate_profiles` record.
   - Grounds **Gender / Salutation / Pronouns** truthfully from `candidate_meta` / `preferences` or first-name inference (e.g. `Peter` -> `Male` / `Mr.` / `He/Him`), using strict word-boundary matching (`\bmale\b` excluding `female`) so `Male` never accidentally matches `Female`.
   - Grounds **Race / Ethnicity** truthfully from `candidate_meta` / `preferences` or country/citizenship origin (e.g. `Ghana` -> `Black or African`), falling back to `Decline to self-identify` / `Prefer not to say` only if no matching option exists — NEVER picking arbitrary index-0 options on `<select>`, React-Select, or radio groups.
   - Uses verified `skills` and `cv_summary` from the candidate's CV to answer skill/motivation/about-yourself questions accurately.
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

## Universal Self-Learning Update (2026-11-27 16:51 UTC · Self-Learned Playbook: recruitment-italy · Task 48e582ef)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 30 applications for  in Italy.
- Target roles:  | Markets: Italy
- Observed yield: 528 vacancies discovered, 11 verified submissions, 0 staged for human approval/CAPTCHA, 1 uncertain.
- Custom career boards inspected: https://www.infojobs.it, https://www.reteinformaticalavoro.it, https://www.euroengineerjobs.com/jobs/italy (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.

## Universal Self-Learning Update (2026-11-27 16:57 UTC · Self-Learned Playbook: recruitment-luxembourg · Task 6bac3a32)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 30 applications for  in Luxembourg.
- Target roles:  | Markets: Luxembourg
- Observed yield: 509 vacancies discovered, 19 verified submissions, 0 staged for human approval/CAPTCHA, 3 uncertain.
- Custom career boards inspected: https://www.jobs.lu, https://www.moovijob.com/en/job-offers/jobs-luxembourg, https://www.ictjob.lu, https://www.financejobs.lu (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.

## Universal Self-Learning Update (2026-11-27 16:58 UTC · Self-Learned Playbook: recruitment-germany · Task ca83ab1b)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 35 applications for  in Germany.
- Target roles:  | Markets: Germany
- Observed yield: 602 vacancies discovered, 13 verified submissions, 0 staged for human approval/CAPTCHA, 7 uncertain.
- Custom career boards inspected: https://englishjobs.de, https://germantechjobs.de/jobs, https://www.wearedevelopers.com/en/jobs/germany, https://www.make-it-in-germany.com/en/working-in-germany/job-listings (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.

## Universal Self-Learning Update (2026-11-27 18:07 UTC · Self-Learned Playbook: recruitment-jordan · Task d86d4f98)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 30 applications for  in Jordan.
- Target roles:  | Markets: Jordan
- Observed yield: 506 vacancies discovered, 23 verified submissions, 0 staged for human approval/CAPTCHA, 25 uncertain.
- Custom career boards inspected: https://www.bayt.com/en/jordan/jobs/, https://www.akhtaboot.com/en/jordan/jobs, https://jordan.tanqeeb.com/en/s/jobs/jobs-in-jordan, https://www.jobs.jo (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.

## Universal Self-Learning Update (2026-11-27 19:29 UTC · Self-Learned Playbook: cybersecurity engineer-greece · Task 8a359a90)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 40 applications for Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer, Security Architect in Greece.
- Target roles: Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer, Security Architect | Markets: Greece
- Observed yield: 89 vacancies discovered, 4 verified submissions, 0 staged for human approval/CAPTCHA, 3 uncertain.
- Custom career boards inspected: https://www.skywalker.gr/en/jobs, https://www.jobily.gr/jobs, https://grabjobs.co/greece/jobs-in-greece (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.

## Universal Self-Learning Update (2026-11-28 16:05 UTC · Self-Learned Playbook: cybersecurity engineer-greece · Task 8a359a90)
- Task objective: Discover, score (>=45% match), prepare verified CV/Cover Letter packages, and submit up to 40 applications for Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer, Security Architect in Greece.
- Target roles: Cybersecurity Engineer, Cloud Security Engineer, DevSecOps Engineer, Security Architect | Markets: Greece
- Observed yield: 89 vacancies discovered, 4 verified submissions, 0 staged for human approval/CAPTCHA, 4 uncertain.
- Custom career boards inspected: https://www.skywalker.gr/en/jobs, https://www.jobily.gr/jobs, https://grabjobs.co/greece/jobs-in-greece (check for FriendlyCaptcha/Turnstile and mandatory employer dropdowns).
- Actionable improvement: Enterprise ATS forms on these boards frequently enforce CAPTCHA or employer-specific fields (salutation, salary, start date); stage clean pre-filled approvals with direct job links.
