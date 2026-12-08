---
name: awesome-remote-job-mastery
description: Complete remote-employment mastery distilled from lukasz-madon/awesome-remote-job (all 74 remote job boards, 15 aggregators, 232 remote-DNA companies, 65 distributed-work articles, 5 books, 14 interviewing platforms, relocation grants, async communication/tooling playbooks, and international law/finance compliance) so every Jobtex-Finder application, CV, cover letter, and interview brief maximizes remote hireability.
version: 1.0.0
author: Jobtex-Finder Autonomous Engine (distilled from lukasz-madon/awesome-remote-job)
tags:
  - remote-work
  - employability
  - async-communication
  - cv-optimization
  - cover-letter
  - remote-interviews
  - job-discovery
  - law-and-finance
---

# Awesome Remote Job Mastery (`awesome-remote-job-mastery`)

Distilled completely from **`https://github.com/lukasz-madon/awesome-remote-job`** (every single section imported — zero skipped) and integrated across Jobtex-Finder's Discovery, Scoring, CV/Cover Letter Generation, and Interview Preparation workers.

---

## 1. Remote Hiring Signals: What Makes Candidates Get Hired Remotely
Synthesized from **GitLab's Remote Manifesto**, **Automattic (10 Lessons)**, **Lullabot's Hiring Secrets of a Distributed Company**, **X-Team's 3 Mistakes to Avoid & 10 Secrets**, **Basecamp/37signals (*Remote: Office Not Required*)**, **Arkency (*Async Remote*)**, **Zapier (*Ultimate Guide to Remote Work*)**, **John O'Duinn (*Distributed Teams*)**, **Scott Hanselman's 30 Communication Tips**, and **Toptal's Remote Work Playbook**:

1. **Written, Async-First Communication Proof (Top Hiring Filter):**
   - Distributed companies judge candidates by writing clarity from the very first application message, cover letter, and CV bullet.
   - Always highlight real documentation, RFCs, PR descriptions, runbooks, incident post-mortems, and cross-timezone handoffs the candidate actually authored.
   - Avoid vague buzzwords; prefer concise, self-contained, outcome-driven writing (GitLab handbook-first & Basecamp long-form writeup style).
2. **Self-Directed Execution & Outcomes Over Hours:**
   - Remote-DNA companies (Automattic, GitLab, Zapier, Doist, Buffer, Basecamp, Canonical, Elastic, HashiCorp, Sourcegraph, Toptal, Stripe, DuckDuckGo) hire builders who ship autonomously without micromanagement.
   - Frame CV achievements around **measurable shipped outcomes, ownership scope, and independent delivery** rather than passive attendance.
3. **Avoid X-Team's 3 Fatal Remote Application Mistakes:**
   - Mistake 1: Generic, copy-pasted applications that ignore the company's product, stack, or distributed culture.
   - Mistake 2: Failing to demonstrate prior remote/async collaboration habits, timezone overlap flexibility, or reliable communication stack fluency.
   - Mistake 3: Hiding gaps or failing to show concrete proof of work (GitHub, portfolio, shipped systems, measurable metrics).
4. **Timezone Overlap & Constructive Disagreement Readiness:**
   - Explicitly clarify the candidate's timezone, core overlap hours (e.g. CET / EST / UTC overlap), and comfort with async workflows (Zapier's *How to Disagree Remotely* — high-context written rationale, low-ego review).
5. **Distributed Tooling Fluency (Only When Grounded in Candidate Facts):**
   - Recognize and surface verified candidate experience with standard remote stacks:
     - **Communication:** Slack (incl. Huddles), Twist, Zoom, Whereby, Jitsi, Gather, Rocket.Chat, Signal, Matrix, Krisp, Codeshare.io, Hopp.
     - **Project & Docs:** GitHub, GitLab, Jira, Notion, Linear/Shortcut, Asana, ClickUp, Trello, Miro, EasyRetro, Harvest.
     - **HR / Global Payroll:** Gusto, Wise (TransferWise), Slasify, Plane/Pilot, EOR/1099 contractor readiness.

---

## 2. Hidden Remote Job Discovery & Full Portal Coverage
All **74 curated remote job boards**, **15 remote job aggregators**, and **232 Companies with "Remote DNA"** from `awesome-remote-job` are seeded directly into Jobtex-Finder's default PostgreSQL `job_portals` registry (`backend/internal/portals/awesome_remote_seed.go`):

- **High-Signal Remote Boards:** We Work Remotely, Remotive, Remote OK, Real Jobs From Anywhere, Real Work From Anywhere, 4 Day Week, 4DayJob, AI Dev Jobs (`aidevboard.com`), Built In Remote, Wellfound, Working Nomads, Jobspresso, JustRemote, NODESK, JobsCollider, JobsByCulture, No Fluff Jobs, SwissDev Jobs, zuhausejobs.com, freelancermap, DevOpsJobs, Remote AI Jobs, Remote Backend/Frontend Jobs, CyberJobHunt, Web3Jobs, Hiring.lat, RemoteJobs.lat, Findjobit, Dribbble Jobs, UI/UX Jobs Board, EmbeddedJobs, Jobo, HigherEdJobs, UN Talent, SlashJobs, Career Vault, Findwork.
- **Hidden Remote Job Search Technique** (from *Find "Hidden" Remote Jobs with Google Search*):
  - Combine ATS domain operators with remote/role queries in `discover_web_search`:
    - `site:boards.greenhouse.io "remote" "<role>"`
    - `site:jobs.lever.co "remote" "<role>"`
    - `site:jobs.ashbyhq.com "remote" "<role>"`
    - `site:apply.workable.com "remote" "<role>"`
- **Direct Remote-DNA Employers (232 seeded):** 1Password, 10up, 15Five, Affirm, Aha!, AssemblyAI, Auth0, Automattic, Basecamp, Buffer, Canonical, Customer.io, Datadog, DigitalOcean, Discourse, DNSimple, Docker, Doist, DuckDuckGo, Elastic, Envato, GitHub, GitLab, Gradle, HashiCorp, Help Scout, Heroku, Hotjar, Khan Academy, MailerLite, Mapbox, Meta, Mozilla, Neon, Pleo, Red Hat, Sourcegraph, Stripe, Square, Svix, Sysdig, Toggl, Toptal, Trello, Tyk, Wikimedia, YNAB, Zapier, ZipRecruiter, and 180+ more.

---

## 3. Remote Interview Preparation Mastery
Synthesized from the **Interviewing**, **Videos**, **Podcasts**, and **Q&A** sections:
- **Technical & Pair-Programming Readiness:**
  - Prepare for shared-editor live coding (`Codeshare.io`, `Hopp`, `adaface.com/pair-pro`, `remoteinterview.io`, `HackerRank`, `Codility`) and system design walkthroughs (`Miro`).
  - Reference curated practice resources in interview briefs: `github.com/Olshansk/interview`, `github.com/DopplerHQ/awesome-interview-questions`, `interviewing.io`, `karat.com`, `tryexponent.com`, `meetapro.com`, and STAR-format behavioral coaching (`em-tools.io/interview-prep`).
- **Mandatory Remote Behavioral Questions to Include in Every Remote Interview Brief:**
  1. How do you communicate progress, blockers, and architectural decisions asynchronously across timezones?
  2. Describe a time you disagreed with a teammate remotely and resolved it constructively in writing.
  3. How do you structure your workday, prevent burnout, and maintain deep focus without an office?
  4. Walk through a complex project you delivered end-to-end with minimal supervision.
  5. What is your home-office audio/video/network setup for reliable client & pair-programming sessions (e.g. Krisp noise cancellation, backup internet)?

---

## 4. Relocation Grants, Law, Finance & Global Compliance Awareness
Synthesized from **Relocation Incentives**, **Housing**, **Communities**, **Newsletters**, and **Law & Finance**:
- **Contract & Global Payroll Fluency:** Understand US **1099 independent contractor** arrangements, global EOR/payroll platforms (**Wise/TransferWise**, **Gusto**, **Slasify**, **Plane/Pilot**), and invoicing readiness so candidates can answer "How can we legally pay you in your country?" confidently.
- **Tax Residency & Visa Awareness:** Flag 183-day tax residency rules, Schengen 90/180-day limits, UK SRT / US SPT (**Elcano**), Portugal D8 / recibos verdes (**VerdeDesk**), and relocation incentive programs (**Tulsa Remote $10k**, **Remote Shoals $10k**, **Vermont Remote Worker Grant**, **Live And Work In Maine**, **Visto** for Canada) when relevant to a candidate's target region.
- **Ongoing Remote Networking:** Recommend niche communities (`/r/telecommuting`, `Remote Indian`, `Invide`, `Eleduck`, `Hacker Paradise`, `Git Commit Show`, `9punto5`) and newsletters (`European Remote`, `NODESK`, `Remote Jobs Club`, `Remoteur`, `Daily Remote`) for hidden opportunities.

---

## 5. Non-Negotiable Truthfulness Rule
Never invent remote experience, tools, certifications, or timezone claims not present in the candidate's verified profile. Always ground every CV bullet, cover letter paragraph, and interview talking point in real candidate facts while framing them with maximum remote-employability clarity.
