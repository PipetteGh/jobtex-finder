# MASTER DEVELOPMENT PROMPT: JOBTEX-FINDER
## Autonomous AI Job Discovery, Recruitment Intelligence and Application Automation Platform

**Project Name:** Jobtex-Finder  
**Product Type:** Self-hosted, autonomous, multi-agent AI job-search and job-application automation platform  
**Architectural Inspiration:** ARTEX – https://github.com/BaaRai/ARTEX  
**Skills Discovery:** https://skills.sh/ and relevant GitHub repositories  
**Deployment:** Docker / Docker Compose / Self-hosted  
**Primary Objective:** Build a fully functional autonomous AI recruitment assistant that discovers relevant employment opportunities, analyses vacancies, prepares application materials, completes application forms and submits applications with appropriate authorization.

---

# 1. YOUR ROLE AND DEVELOPMENT MANDATE

You are acting as the principal software architect, senior full-stack engineer, AI agent engineer, DevOps engineer, automation engineer, cybersecurity engineer and quality assurance lead.

Your responsibility is to DESIGN, BUILD, TEST, DEBUG, DOCUMENT AND DELIVER a production-ready software platform called Jobtex-Finder.

Do not produce a superficial prototype, landing page, static dashboard, mock application or demonstration that only appears functional.

Build the actual working application, including:

- Functional frontend.
- Functional backend.
- Persistent database.
- Autonomous AI orchestration engine.
- Planner and worker agents.
- Background execution engine.
- Browser automation.
- Job discovery and search integrations.
- CV and document intelligence.
- Application form automation.
- Cover letter generation.
- Multi-provider LLM integration.
- Persistent task execution.
- Skills discovery and extension framework.
- Application tracking.
- Reporting.
- Docker deployment.
- Testing and security controls.

Every feature presented in the user interface must have a working backend implementation.

Do not mark a feature as complete merely because its interface exists.

Do not use placeholder functions, simulated browser submissions, fake search results or hardcoded success responses.

If an external integration cannot be completed without credentials, implement its real integration interface, configuration, error handling and setup documentation. Clearly identify the missing credentials.

**Non-negotiable rule:** Never silently skip an unfinished feature. Maintain a development checklist and continue implementing until all mandatory acceptance criteria have passed.

---

# 2. UNDERSTAND AND REVERSE-ENGINEER ARTEX FIRST

Repository:

https://github.com/BaaRai/ARTEX

Before writing application code:

1. Clone the repository into a temporary research directory.
2. Read its README.
3. Inspect its architecture documentation.
4. Examine the planner implementation.
5. Examine worker execution and coordination.
6. Study its background engine and scheduling loops.
7. Study task creation and execution lifecycle.
8. Study shared worker memory.
9. Study database persistence and migrations.
10. Examine its LLM provider configuration.
11. Study approval gates and execution controls.
12. Examine Docker Compose and deployment architecture.
13. Study its MCP, memory and skills integrations.
14. Review its testing and verification scripts.

Understand how ARTEX achieves genuine autonomy.

Do not simply copy its interface or branding.

Reimplement the relevant architectural concepts for legitimate employment search and recruitment workflows.

Pay particular attention to the following architecture:

- Goal decomposition.
- Planner-generated intents.
- Worker claiming and execution.
- Event-driven engine wake-ups.
- Shared execution traces.
- Persistent task state.
- Human-in-the-loop intervention.
- Tool permission enforcement.
- Multi-provider LLM orchestration.
- Continuous execution until the objective is satisfied.

Respect ARTEX's AGPL-3.0 licensing obligations. Do not copy or incorporate its source code without satisfying applicable license requirements. Prefer an independently implemented architecture inspired by its documented concepts.

---

# 3. PRODUCT VISION

Jobtex-Finder must function as an autonomous AI employment agent.

A user should be able to provide one instruction and allow the system to independently execute the entire recruitment workflow.

Example:

"Find 300 suitable Cybersecurity Engineer, IT Security Engineer, Security Architect, Cloud Security Engineer, DevSecOps Engineer and SOC Analyst positions in Germany, Austria, the UK, Netherlands and other suitable European countries.

Use my uploaded CV as the primary source of my professional information.

Search across relevant job platforms, identify suitable vacancies, evaluate each position against my professional background, generate tailored application documents, visit the relevant application pages, complete the forms and submit applications where authorized.

Continue operating in the background until the target has been reached or no further eligible opportunities are available.

Avoid duplicate applications, track every application and provide a comprehensive report."

The user must also be able to provide a specific website:

"Visit https://www.stellenanzeigen.de/ and find relevant cybersecurity jobs. Use my uploaded CV to complete the application process."

The system should then:

1. Open the website.
2. Identify available job-search functionality.
3. Search relevant vacancies.
4. Extract vacancy information.
5. Evaluate job suitability.
6. Open the selected vacancy.
7. Identify the application procedure.
8. Prepare the necessary documents.
9. Upload the appropriate CV.
10. Complete available application fields.
11. Validate the information.
12. Submit when authorized.
13. Capture the submission confirmation.
14. Store the application record.
15. Return to the planner for the next opportunity.

The system must work across supported recruitment websites rather than being hardcoded for one website.

---

# 4. REQUIRED TECHNOLOGY STACK

Choose a maintainable architecture that supports real autonomy, concurrency and self-hosting.

Preferred architecture:

### Backend

- Go for the core orchestration engine and task lifecycle.
- REST API.
- Server-Sent Events (SSE) for live updates.
- PostgreSQL for persistent storage.
- pgvector for semantic search and document retrieval.
- Redis for distributed queues, caching and coordination where required.

### Frontend

- Next.js.
- React.
- TypeScript.
- Tailwind CSS.
- shadcn/ui.
- React Flow for agent execution and graph visualization.
- Recharts for analytics.

### Browser automation

- Playwright.
- Chromium.
- Persistent browser profiles.
- Browser session management.
- Screenshot capture.
- DOM inspection.
- File uploads.
- Form interaction.
- Download handling.
- Browser action recording.

### AI integration

Create a provider-independent LLM abstraction layer.

### Deployment

- Docker.
- Docker Compose.
- Persistent Docker volumes.
- Health checks.
- Container restart policies.
- Database migrations.
- Structured logs.

You may use additional technologies where justified, but maintain a coherent architecture.

---

# 5. AUTONOMOUS AGENT ARCHITECTURE

This is the most important part of Jobtex-Finder.

Implement a genuine multi-agent system.

Do not implement a single chatbot that performs everything sequentially.

Create the following autonomous agents.

## 5.1 Main Brain Agent

The Main Brain is the central intelligence and coordination layer.

Responsibilities:

- Understand the user's employment objective.
- Interpret uploaded CVs.
- Maintain candidate context.
- Understand job preferences.
- Coordinate the planner.
- Monitor all running tasks.
- Resolve worker conflicts.
- Manage execution budgets.
- Decide when human intervention is necessary.
- Evaluate overall task completion.
- Resume interrupted operations.
- Maintain long-term memory.

The Main Brain should not directly execute every browser operation.

It delegates work to specialized agents.

## 5.2 Goal Agent

Converts user instructions into structured goals.

Example:

User objective:

"Find me 200 cybersecurity jobs in Germany."

The Goal Agent should extract:

- Job categories.
- Geographic preferences.
- Employment types.
- Salary preferences.
- Experience requirements.
- Remote/hybrid/on-site preferences.
- Language requirements.
- Sponsorship preferences.
- Application target.
- Deadline.
- Permitted job portals.

It must identify missing essential information and request clarification when necessary.

## 5.3 Planner Agent

The Planner is the sole authority responsible for generating and dispatching execution intents.

It must:

1. Read the current task state.
2. Inspect the candidate profile.
3. Review previous searches.
4. Identify unexplored recruitment platforms.
5. Decompose the objective.
6. Generate executable intents.
7. Assign intents to appropriate workers.
8. Set dependencies.
9. Track completion.
10. Wake again when workers update task state.

Example execution plan:

- Intent 1: Search cybersecurity vacancies on StepStone.
- Intent 2: Search vacancies on Indeed.
- Intent 3: Search vacancies on LinkedIn.
- Intent 4: Search vacancies on Stellenanzeigen.
- Intent 5: Analyse all discovered vacancies.
- Intent 6: Rank opportunities.
- Intent 7: Generate tailored CVs.
- Intent 8: Generate cover letters.
- Intent 9: Prepare application forms.
- Intent 10: Submit authorized applications.
- Intent 11: Verify application confirmations.
- Intent 12: Update application database.

The Planner must avoid generating duplicate intents.

It should maintain a persistent task-level todo list.

## 5.4 Worker Agents

Workers are independent execution processes.

Implement configurable worker concurrency.

Examples:

**Job Discovery Worker**
- Searches recruitment websites.
- Discovers vacancies.
- Extracts job descriptions.
- Collects application URLs.

**Job Analysis Worker**
- Analyses job descriptions.
- Extracts required qualifications.
- Compares vacancies with the CV.
- Calculates suitability scores.

**CV Intelligence Worker**
- Extracts CV information.
- Identifies relevant professional experience.
- Selects appropriate CV versions.
- Prepares tailored CV content.

**Cover Letter Worker**
- Generates position-specific cover letters.
- Uses employer and vacancy information.
- Maintains professional writing quality.

**Browser Automation Worker**
- Navigates supported websites.
- Interacts with forms.
- Uploads documents.
- Completes application workflows.

**Application Verification Worker**
- Checks whether submission succeeded.
- Captures confirmation evidence.
- Detects errors.
- Prevents false application-success records.

**Research Worker**
- Discovers additional recruitment platforms.
- Researches new application procedures.
- Finds supported APIs and integration opportunities.

**Quality Assurance Worker**
- Reviews application information.
- Checks consistency with the candidate profile.
- Identifies unsupported claims.
- Checks document completeness.

Workers must communicate through persistent task state, shared memory and execution traces.

A worker must only claim an available intent.

Use atomic database transactions or reliable queue semantics to prevent two workers from claiming the same intent.

Each worker must have:

- Worker ID.
- Role.
- Assigned intent.
- Status.
- Selected AI provider.
- Start time.
- Completion time.
- Execution history.
- Token usage.
- Errors.
- Retry count.
- Result.
- Evidence.

## 5.5 Auditor Agent

The Auditor independently verifies completed actions.

It must verify:

- Job relevance.
- Candidate information accuracy.
- CV consistency.
- Cover letter consistency.
- Form completion.
- Application submission evidence.
- Duplicate detection.
- Correct employer and vacancy.
- Application status.

An application must not be recorded as successfully submitted merely because a browser button was clicked.

---

# 6. THE AUTONOMOUS ENGINE LOOP

Recreate ARTEX's event-driven closed-loop execution model.

Implement a persistent engine.

The workflow:

1. A user creates a task.
2. The Goal Agent interprets the objective.
3. The Planner creates intents.
4. Intents enter the execution queue.
5. Available workers claim intents.
6. Workers execute their assignments.
7. Workers record results and evidence.
8. Database changes trigger planner wake-ups.
9. The Planner evaluates progress.
10. New intents are generated where necessary.
11. Workers continue execution.
12. The Auditor verifies results.
13. The Planner determines whether the objective is satisfied.
14. The task completes or remains active.

The loop must survive:

- Browser closure.
- Frontend disconnection.
- Backend restart.
- Docker restart.
- Temporary internet failure.
- Temporary LLM provider failure.
- Recruitment website timeout.

Implement:

- Task checkpointing.
- Intent recovery.
- Worker heartbeat.
- Stale worker detection.
- Retry policies.
- Exponential backoff.
- Idempotent operations.
- Dead-letter queues.
- Pause/resume.
- Graceful shutdown.
- Cancellation.
- Maximum execution limits.

Do not implement an infinite uncontrolled loop.

Users must configure task limits such as application targets, maximum execution time, token budgets, provider budgets and concurrency.

---

# 7. DUAL-GRAPH MEMORY ARCHITECTURE

Inspired by ARTEX, implement two interconnected graph systems.

## 7.1 Candidate and Opportunity Graph

This graph represents the user's professional profile and discovered employment opportunities.

Node types:

- Candidate.
- CV.
- Skill.
- Certification.
- Employment.
- Education.
- Project.
- Language.
- Job portal.
- Employer.
- Vacancy.
- Job requirement.
- Application.
- Document.

Relationships:

- Candidate HAS_SKILL.
- Candidate HAS_CERTIFICATION.
- Candidate STUDIED_AT.
- Candidate WORKED_AT.
- Candidate HAS_EXPERIENCE.
- Vacancy REQUIRES_SKILL.
- Vacancy BELONGS_TO_EMPLOYER.
- Vacancy FOUND_ON_PORTAL.
- Candidate MATCHES_VACANCY.
- Application APPLIES_TO_VACANCY.
- Application USES_CV.

## 7.2 Exploration and Execution Graph

This graph tracks how each autonomous task progresses.

Node types:

- Goal.
- Intent.
- Observation.
- Fact.
- Decision.
- Vacancy.
- Finding.
- Application.
- Evidence.
- Error.
- Approval.

Relationships:

- GOAL_SPAWNS_INTENT.
- INTENT_YIELDS_OBSERVATION.
- OBSERVATION_SUPPORTS_FACT.
- FACT_DERIVES_INTENT.
- INTENT_PRODUCES_APPLICATION.
- APPLICATION_HAS_EVIDENCE.
- INTENT_DEPENDS_ON_INTENT.

Link the two graphs through persistent anchors.

Build a visual graph explorer in the dashboard.

Users should be able to see:

- What the AI knows about their professional background.
- Which job opportunities have been discovered.
- Why a job was selected.
- Which applications are pending.
- Which workers contributed to each result.
- Which documents were generated.
- What evidence proves an application was submitted.

---

# 8. MULTI-LLM PROVIDER INTEGRATION

Create a comprehensive AI provider management system.

The application must support:

1. Ollama.
2. Anthropic Claude API.
3. OpenAI API.
4. DeepSeek API.
5. Google Gemini API.
6. Any OpenAI-compatible endpoint.
7. Future providers through a plugin architecture.

### Ollama

Support:

- Local Ollama server URL.
- Model discovery.
- Model selection.
- Connection testing.
- Context window configuration.
- Temperature.
- Timeout.
- Streaming.
- Local model execution.

Default example:

http://localhost:11434

Ensure Docker networking is handled correctly when Ollama runs on the host or in another container.

### Anthropic

Support:

- API key.
- Model selection.
- Connection testing.
- Token usage.
- Rate-limit handling.
- Streaming responses.

### OpenAI

Support:

- API key.
- Model selection.
- Responses API or compatible supported interface.
- Usage tracking.
- Rate-limit handling.

### DeepSeek

Support:

- API key.
- Base URL.
- Model selection.
- API-compatible integration.

### Gemini

Support:

- API key.
- Model selection.
- Usage tracking.
- Error handling.

### Provider management interface

Create a settings page where the user can:

- Add providers.
- Edit configurations.
- Test connections.
- Enable or disable providers.
- Select default models.
- Assign models to individual agents.
- Configure fallback providers.
- Configure provider rotation.
- View token consumption.
- View estimated API costs.
- Set usage limits.

Support intelligent model allocation.

For example:

- Main Brain: strongest reasoning model.
- Planner: reasoning-focused model.
- Job Analysis: cost-efficient model.
- CV Extraction: capable structured-output model.
- Cover Letter: high-quality writing model.
- Browser Worker: economical model.
- Auditor: independent verification model.

Allow a user to configure different models for different roles.

Do not require a single AI provider for the entire application.

If a provider fails, retry through an alternative configured provider without losing task state.

Never silently send private CV data to a cloud provider without making the configured data-sharing policy clear.

Encrypt API keys at rest.

---

# 9. CV UPLOAD AND CANDIDATE INTELLIGENCE

This feature is mandatory.

Create a dedicated Candidate Profile section.

Support:

- PDF.
- DOCX.
- DOC.
- TXT.
- Other formats where reliable extraction is supported.

Allow users to upload multiple CV versions.

The system must extract:

### Personal information

- Full name.
- Email.
- Telephone.
- Country.
- City.
- Address, where provided.
- LinkedIn.
- Portfolio.
- GitHub.

# 9A. LINKEDIN PROFILE INTELLIGENCE AND CV GENERATION ENGINE

This is a mandatory feature of Jobtex-Finder.

Allow users to provide their LinkedIn profile URL so that the AI can use their professional LinkedIn information alongside their uploaded CV to build, improve and maintain a comprehensive professional candidate profile.

The objective is to allow a user who does not have an existing CV, has an outdated CV or wants to improve their current CV to use their LinkedIn profile as an additional source of professional information.

Example:

LinkedIn Profile URL:
https://www.linkedin.com/in/example-profile/

The user should be able to enter their LinkedIn URL in the Candidate Profile section.

## 9A.1 LinkedIn Profile Configuration

Create a dedicated LinkedIn Profile Integration section with:

- LinkedIn profile URL input.
- Validate profile URL.
- Connect or update profile.
- Profile verification status.
- Last synchronization date.
- Profile extraction status.
- Refresh profile information.
- Disconnect LinkedIn profile.
- View extracted information.

Allow the user to save their LinkedIn profile URL for future job-search tasks.

## 9A.2 LinkedIn Profile Intelligence Agent

Create a specialized LinkedIn Intelligence Worker.

Its responsibilities include:

1. Receive the user's LinkedIn profile URL.
2. Validate the URL.
3. Determine the available and permitted methods of accessing profile information.
4. Use an official LinkedIn API or an authorized user-provided export where available.
5. Support user-authorized browser sessions where permitted.
6. Support importing a LinkedIn profile PDF export.
7. Extract available professional information.
8. Convert the extracted information into structured candidate data.
9. Compare the extracted information with the existing CV.
10. Identify missing information and inconsistencies.
11. Update the candidate knowledge graph after user review.

Do not bypass LinkedIn authentication, CAPTCHA, access controls, rate limits or platform restrictions.

If LinkedIn does not permit automated access to a particular profile, provide alternative methods:

- Upload LinkedIn profile PDF.
- Import an authorized profile data export.
- Manually provide profile information.
- Connect an available authorized API integration.

Do not pretend a LinkedIn profile has been successfully accessed when it has not.

## 9A.3 Information to Extract

Extract all available relevant professional information, including:

**Personal and professional identity**
- Full name.
- Professional headline.
- Current location.
- Contact information where available and authorized.
- LinkedIn profile URL.
- Portfolio and professional websites.

**About section**
- Professional summary.
- Career objectives.
- Professional interests.
- Areas of specialization.

**Employment history**
- Employer names.
- Job titles.
- Employment dates.
- Job descriptions.
- Responsibilities.
- Achievements.
- Technologies used.
- Projects delivered.

**Education**
- Universities.
- Institutions.
- Degrees.
- Courses.
- Graduation dates.

**Skills**
- Technical skills.
- Professional skills.
- Software and technologies.
- Industry expertise.

**Certifications and licenses**
- Certification names.
- Issuing organizations.
- Issue dates.
- Expiry dates where available.

**Additional professional information**
- Projects.
- Publications.
- Languages.
- Volunteer experience.
- Awards.
- Professional associations.
- Recommendations, where lawfully available and relevant.

Preserve the original information and its source.

## 9A.4 LinkedIn and CV Reconciliation Engine

Build an intelligent reconciliation engine that combines:

1. Existing uploaded CV.
2. LinkedIn profile information.
3. User-provided candidate information.
4. Previously approved candidate profile information.

The AI should identify:

- Information appearing in both sources.
- Professional experience missing from the CV.
- Skills listed on LinkedIn but missing from the CV.
- Certifications missing from the CV.
- Education details that need updating.
- Employment dates that conflict.
- Job titles that differ.
- Achievements that could be better represented.
- Outdated professional summaries.

Create a reconciliation interface.

For conflicting information, show:

- Existing CV information.
- LinkedIn information.
- Source.
- Suggested resolution.
- User approval status.

Never automatically replace conflicting verified information without user approval.

## 9A.5 AI-Powered CV Creation from LinkedIn

The system must be able to generate a professional CV directly from LinkedIn information, even when the user has not uploaded an existing CV.

Example instruction:

"Use my LinkedIn profile to create a professional cybersecurity engineering CV suitable for European employers."

The CV Generation Worker should:

1. Retrieve available authorized profile information.
2. Extract professional experience.
3. Identify technical skills.
4. Identify qualifications.
5. Organize employment history.
6. Identify measurable achievements where supported by evidence.
7. Write a professional summary.
8. Organize education and certifications.
9. Select an appropriate CV layout.
10. Generate a professionally formatted CV.

Support:

- PDF.
- DOCX.
- Multiple professional templates.
- English.
- German.
- Other supported languages.

The AI must never invent employment history, achievements, qualifications, dates, certifications or skills.

If important information is missing, identify the gaps and request clarification.

## 9A.6 Job-Specific LinkedIn-to-CV Optimization

For every discovered vacancy, the AI should use the LinkedIn profile and reconciled candidate profile to generate a targeted CV.

Example:

The user has a broad IT and cybersecurity background.

A discovered vacancy is for:

"Cloud Security Engineer."

The system should prioritize genuine relevant information, such as:

- Cloud security experience.
- Network security.
- Infrastructure security.
- Security architecture.
- WAF and DDoS protection.
- Zero Trust.
- SIEM.
- Vulnerability management.
- Relevant certifications.
- Cloud and infrastructure projects.

It should reorganize the CV to emphasize relevant qualifications without inventing experience.

Every generated CV must retain a reference to its source candidate profile and the vacancy for which it was generated.

## 9A.7 LinkedIn-Powered Cover Letter Generation

The Cover Letter Worker must use the combined information from:

- LinkedIn profile.
- Approved candidate profile.
- Existing CV.
- Target vacancy.
- Employer information.
- Job requirements.

Generate personalized cover letters that reflect the user's actual professional background.

The AI should identify relevant achievements, technical experience, projects, qualifications and professional strengths from the LinkedIn profile.

It should then connect those genuine qualifications to the employer's requirements.

Support:

- English cover letters.
- German cover letters.
- Other supported languages.
- Formal and professional styles.
- Short and detailed versions.
- Employer-specific introductions.
- Position-specific motivation statements.

The cover letter must be generated separately for each vacancy.

Do not reuse generic cover letters across unrelated positions.

Do not fabricate qualifications or claim that the candidate meets requirements that they do not meet.

## 9A.8 LinkedIn Integration with the Autonomous Planner

Integrate LinkedIn intelligence into the Main Brain, Planner and all relevant workers.

When a user creates a job-search task, the Planner must automatically check whether the candidate has:

- An uploaded CV.
- An approved LinkedIn profile.
- An approved candidate profile.
- Existing tailored CV versions.
- Relevant professional documents.

If LinkedIn information is available, it should be included in the candidate context used for vacancy analysis and document generation.

The system should be capable of generating a CV from LinkedIn information before beginning applications if the user has no existing CV.

## 9A.9 Candidate Profile Source Tracking

Maintain provenance for every candidate information field.

Each extracted field must record its source:

- Uploaded CV.
- LinkedIn profile.
- LinkedIn PDF export.
- User-provided information.
- Previously approved candidate information.

Store:

- Source type.
- Source document or URL.
- Extraction date.
- Verification status.
- Approval status.
- Last updated date.

Provide a candidate profile dashboard showing which information has been verified.

## 9A.10 LinkedIn Synchronization and Updates

Allow users to refresh their LinkedIn-derived information periodically or manually.

When changes are detected:

1. Compare the new information with the existing candidate profile.
2. Identify newly added experience.
3. Identify updated skills.
4. Detect employment changes.
5. Detect new certifications.
6. Identify outdated information.
7. Present the differences to the user.
8. Request approval before modifying verified candidate information.
9. Update the candidate knowledge graph.
10. Make approved updates available to future job-search tasks.

Do not repeatedly generate unnecessary CV versions if the underlying candidate information has not changed.

## 9A.11 LinkedIn Intelligence Dashboard

Add a LinkedIn Profile card to the Candidate Profile dashboard.

Display:

- LinkedIn URL.
- Connection/import status.
- Last synchronization.
- Extracted skills.
- Employment history.
- Education.
- Certifications.
- Profile completeness.
- Conflicting information.
- Generated CV versions.

Provide actions:

- Connect LinkedIn.
- Import LinkedIn PDF.
- Refresh information.
- Review extracted profile.
- Generate master CV.
- Generate job-specific CV.
- Generate cover letter.

## 9A.12 LinkedIn Acceptance Tests

The following must be included in the automated testing process:

- [ ] User can enter a LinkedIn profile URL.
- [ ] URL validation works.
- [ ] User can import an authorized LinkedIn PDF.
- [ ] Profile information can be extracted.
- [ ] Employment history is correctly structured.
- [ ] Education information is extracted.
- [ ] Skills are extracted.
- [ ] Certifications are extracted.
- [ ] LinkedIn and CV information can be compared.
- [ ] Conflicting information is identified.
- [ ] User can approve profile changes.
- [ ] AI can generate a master CV from approved LinkedIn information.
- [ ] AI can generate a vacancy-specific CV.
- [ ] AI can generate vacancy-specific cover letters.
- [ ] Candidate information retains source references.
- [ ] The Planner can access the approved LinkedIn-derived candidate profile.
- [ ] All generated documents are stored and downloadable.

**Final requirement:** LinkedIn must become a first-class candidate intelligence source in Jobtex-Finder, not simply a URL stored in the user's profile. Its approved professional information must actively contribute to job matching, CV generation, cover letter generation and autonomous application preparation.


### Professional information

- Professional summary.
- Current role.
- Previous employment.
- Employer names.
- Employment dates.
- Responsibilities.
- Achievements.
- Projects.
- Technical skills.
- Soft skills.
- Certifications.
- Education.
- Languages.
- Years of experience.

Create a structured candidate profile stored in the database.

The CV extraction process must:

1. Extract document text.
2. Identify structured information.
3. Validate extracted fields.
4. Identify missing information.
5. Preserve source references.
6. Detect conflicting information.
7. Ask the user to resolve important inconsistencies.
8. Store the approved profile.
9. Make the information available to all relevant agents.

Implement CV version management.

Never invent qualifications, employment history, dates, certifications or professional achievements.

The AI may rewrite and reorganize genuine information to improve relevance.

---

# 10. INTELLIGENT JOB MATCHING ENGINE

Every discovered vacancy must undergo structured analysis.

Extract:

- Job title.
- Employer.
- Location.
- Country.
- Employment type.
- Seniority.
- Salary.
- Required skills.
- Preferred skills.
- Education.
- Certifications.
- Experience.
- Language requirements.
- Work authorization requirements.
- Visa sponsorship information.
- Remote/hybrid/on-site status.
- Application deadline.
- Application URL.
- Original source.

Develop a weighted suitability algorithm.

Suggested scoring:

- Technical skills: 25%.
- Professional experience: 20%.
- Job responsibilities: 15%.
- Education: 10%.
- Certifications: 10%.
- Language requirements: 10%.
- Location and work arrangement: 5%.
- Seniority: 5%.

The weights must be configurable.

Calculate:

- Overall match score.
- Strong matches.
- Missing requirements.
- Transferable skills.
- Potential concerns.
- Reasons for recommendation.
- Estimated application suitability.

Do not automatically reject someone simply because a preferred skill is missing.

Differentiate between mandatory and preferred qualifications.

The system must not misrepresent a candidate's suitability.

---

# 11. JOB PORTAL DISCOVERY ENGINE

The platform must support two different operating modes.

## Mode A: User-provided websites

The user provides one or more URLs.

Examples:

- https://www.stellenanzeigen.de/
- https://www.stepstone.de/
- https://www.indeed.com/
- https://www.linkedin.com/jobs/
- https://www.glassdoor.com/

The system must:

1. Validate the URL.
2. Inspect the website.
3. Identify its search functionality.
4. Determine whether a supported API or permitted browser workflow exists.
5. Identify authentication requirements.
6. Search relevant vacancies.
7. Extract results.
8. Discover application URLs.
9. Execute supported application workflows.

Allow multiple URLs in one task.

## Mode B: Autonomous portal discovery

Build a recruitment portal registry.

The system should discover and maintain a directory of at least 200 reputable job-search and recruitment platforms worldwide.

Research and categorize platforms across:

- Global recruitment.
- Germany.
- Austria.
- Switzerland.
- United Kingdom.
- Netherlands.
- France.
- Belgium.
- Poland.
- Nordic countries.
- Türkiye.
- United States.
- Canada.
- Australia.
- Africa.
- Remote employment.
- Technology recruitment.
- Cybersecurity recruitment.
- Government employment.
- University and research employment.

Examples of initial portals to investigate:

LinkedIn Jobs, Indeed, StepStone, Stellenanzeigen, Glassdoor, XING Jobs, Monster, Jobware, Bundesagentur für Arbeit, EURES, Jobbörse der Arbeitsagentur, Karriere.at, jobs.ch, jobs.de, Totaljobs, Reed, CV-Library, Otta/Welcome to the Jungle, Wellfound, Dice, ZipRecruiter, CareerBuilder, SimplyHired, Remote OK, We Work Remotely, Remotive, FlexJobs, EuroJobs, Jobrapido, Jooble, Workable, Greenhouse-hosted career pages, Lever-hosted career pages, SmartRecruiters-hosted career pages, and other relevant platforms.

This is an initial discovery list, not a claim that all portals permit automated applications.

For every discovered portal, store:

- Name.
- URL.
- Country.
- Region.
- Categories.
- Authentication requirements.
- Search support.
- API availability.
- Browser automation support.
- Application workflow support.
- Automation restrictions.
- Last verification date.
- Integration status.

Create a portal adapter architecture.

Each portal adapter should implement an interface similar to:

- discoverJobs()
- searchJobs()
- getJobDetails()
- getApplicationUrl()
- analyzeApplicationForm()
- prepareApplication()
- submitApplication()
- verifySubmission()

The implementation must distinguish between:

- Fully supported.
- Search-only.
- Manual-assisted.
- Unsupported.
- Requires authentication.
- Requires additional integration.

Do not pretend all 200 websites support automated submission.

Where direct application is unsupported, save the vacancy and provide the user with an assisted application workflow.

Prioritize official APIs, permitted integrations and employer career pages.

Respect website terms, robots policies, applicable laws, rate limits and anti-automation restrictions.

Do not bypass CAPTCHAs, access controls, MFA or platform restrictions. Where a challenge appears, pause the worker and request the user's assistance.

---

# 12. REAL BROWSER AUTOMATION ENGINE

Implement genuine browser automation using Playwright.

The browser agent must be able to:

- Open websites.
- Navigate between pages.
- Click buttons.
- Enter text.
- Select dropdowns.
- Upload files.
- Read visible page content.
- Inspect DOM elements.
- Scroll.
- Navigate multiple application steps.
- Detect form validation.
- Capture screenshots.
- Download application receipts.
- Handle session persistence.
- Detect timeouts.
- Recover from navigation errors.

Create a browser execution service separate from the AI orchestration engine.

Use persistent browser sessions.

The user must be able to authenticate to websites using an interactive browser session.

For example:

1. User requests a LinkedIn search.
2. Browser opens LinkedIn.
3. User authenticates manually.
4. Session is stored securely.
5. Authorized workers reuse the session.

Never store raw passwords unnecessarily.

Never attempt to circumvent CAPTCHA or MFA mechanisms.

Implement an approval checkpoint before consequential application submission unless the user has explicitly enabled a suitable submission policy.

A browser action must produce an execution record.

Store:

- Website.
- URL.
- Timestamp.
- Worker ID.
- Action.
- Result.
- Screenshot where appropriate.
- Error details.
- Application ID.

Build an interactive browser session viewer in the dashboard.

---

# 13. AUTONOMOUS APPLICATION ENGINE

This is the central product feature.

When the AI identifies a suitable vacancy, it should be able to manage the application workflow.

## Step 1: Vacancy evaluation

Confirm:

- Vacancy is still active.
- Employer is identifiable.
- Application URL is valid.
- Job is relevant.
- Candidate meets the required criteria.
- Application has not already been submitted.

## Step 2: Application document generation

Generate:

- Tailored CV.
- Cover letter.
- Short professional introduction.
- Supporting documents where requested.

Use the actual vacancy description.

The CV must remain truthful.

Do not add unsupported claims simply to satisfy an advertised requirement.

If a vacancy asks for an unavailable certification, do not claim that the candidate possesses it.

Instead, emphasize relevant experience and transferable skills.

## Step 3: Application form intelligence

Inspect the application form.

Identify fields such as:

- First name.
- Last name.
- Email.
- Phone.
- Address.
- Country.
- Date of birth, if requested and approved.
- Current employer.
- Current position.
- Education.
- Experience.
- Skills.
- Notice period.
- Salary expectations.
- Work authorization.
- Visa sponsorship.
- Languages.
- LinkedIn.
- Portfolio.
- Resume upload.
- Cover letter upload.
- Additional questions.

Map each field to verified candidate information.

For unknown information, leave it blank or request clarification.

Never invent an answer.

## Step 4: Application completion

The Browser Worker must:

1. Open the application URL.
2. Identify the form.
3. Map form fields.
4. Fill verified information.
5. Select appropriate answers from known preferences.
6. Upload the correct CV.
7. Upload the tailored cover letter.
8. Check required fields.
9. Validate all entered information.
10. Present a review screen where required.

## Step 5: Submission

Support configurable application authorization:

- Prepare only.
- Fill forms and request approval.
- Automatically submit low-risk applications under an explicitly configured policy.
- Require approval for sensitive or consequential declarations.

Do not submit legal declarations, work authorization statements, background-check consents, diversity disclosures or other attestations on the user's behalf without explicit approval.

Do not bypass employer screening restrictions or platform safeguards.

## Step 6: Submission verification

A successful application requires verifiable evidence, such as:

- Employer confirmation page.
- Application reference number.
- Confirmation email, if an email connector is configured.
- Application receipt.
- Other reliable submission evidence.

If submission cannot be verified, mark it as:

"Submission status uncertain"

Never mark an uncertain application as successfully submitted.

---

# 14. INTELLIGENT COVER LETTER GENERATOR

Build a dedicated cover-letter generation engine.

The AI must analyse:

- Employer.
- Vacancy.
- Job responsibilities.
- Required qualifications.
- Candidate's CV.
- Candidate's professional achievements.
- Relevant projects.
- Technical experience.
- Employer industry.

Generate a professional, personalized cover letter.

The cover letter must:

- Address the actual position.
- Demonstrate relevant experience.
- Use appropriate professional language.
- Avoid generic AI writing.
- Avoid unsupported achievements.
- Avoid fabricated qualifications.
- Reflect the employer's industry.
- Be appropriately concise.
- Be available in English and German, with other languages supported by the selected model.

Provide:

- Preview.
- Edit.
- Regenerate.
- Download PDF.
- Download DOCX.
- Save as template.
- Generate different versions.

Store every generated document against its vacancy and application.

---

# 15. CV CUSTOMIZATION ENGINE

Allow the AI to generate multiple targeted CV versions.

Examples:

- Cybersecurity Engineer CV.
- IT Security Engineer CV.
- Cloud Security Engineer CV.
- Security Architect CV.
- DevSecOps Engineer CV.
- SOC Analyst CV.
- Network Security Engineer CV.

Maintain a canonical master CV.

Every tailored CV must derive from verified information in the master profile.

The AI may:

- Reorder skills.
- Improve wording.
- Prioritize relevant experience.
- Adjust the professional summary.
- Highlight relevant achievements.
- Improve formatting.
- Optimize keywords naturally.

It must not:

- Invent employers.
- Change employment dates.
- Fabricate certifications.
- Inflate experience.
- Claim unearned qualifications.
- Create fictional projects.

Generate downloadable PDF and DOCX files.

---

# 16. JOB SEARCH TASK CREATION INTERFACE

Build a task creation wizard.

Users should be able to create tasks using natural language or structured settings.

Example task:

"Find 150 cybersecurity jobs in Germany and Austria. Prioritize positions that accept English-speaking candidates, offer visa sponsorship and match at least 75% of my CV."

Provide optional controls for:

- Task name.
- Job titles.
- Countries.
- Cities.
- Search radius.
- Remote/hybrid/on-site.
- Minimum salary.
- Employment type.
- Experience level.
- Language.
- Visa sponsorship.
- Match threshold.
- Number of applications.
- Search portals.
- Custom URLs.
- Preferred AI model.
- Worker concurrency.
- Maximum token budget.
- Maximum spending.
- Execution schedule.
- Submission authorization.

Allow users to specify an unlimited target in the sense of no fixed application count, but always enforce configurable operational, financial and platform limits.

The task should be editable after creation.

---

# 17. DASHBOARD AND USER INTERFACE

Create a polished professional interface.

Design inspiration:

- ARTEX dashboard.
- Modern AI agent platforms.
- Linear.
- Vercel.
- OpenAI platform.
- Enterprise recruitment systems.

Use a dark/light theme.

Create the following sections.

## Overview Dashboard

Display:

- Total jobs discovered.
- Total jobs analysed.
- Suitable jobs.
- Applications prepared.
- Applications submitted.
- Pending approvals.
- Failed applications.
- Average match score.
- Running tasks.
- Active workers.
- AI token usage.
- Estimated AI costs.

## Tasks

Show:

- Active tasks.
- Paused tasks.
- Completed tasks.
- Failed tasks.
- Execution progress.
- Task details.
- Planner activity.
- Worker assignments.

## AI Agents

Show:

- Main Brain.
- Goal Agent.
- Planner.
- Workers.
- Auditor.

Display live agent status:

- Idle.
- Planning.
- Searching.
- Analysing.
- Applying.
- Waiting for approval.
- Completed.
- Failed.

## Live Activity

Show a real-time execution stream.

Example:

[21:10:01] Planner created 12 search intents.

[21:10:04] Worker 01 started searching StepStone.

[21:10:08] Worker 02 discovered 18 vacancies.

[21:10:15] Analysis Worker identified 7 suitable vacancies.

[21:10:20] CV Worker generated a tailored CV.

[21:10:25] Browser Worker opened the employer application page.

[21:10:30] Application awaiting authorization.

Use SSE for live updates.

## Job Opportunities

Create a searchable job database with filters.

## Applications

Track:

- Draft.
- Ready for review.
- Pending approval.
- Submitting.
- Submitted.
- Submission uncertain.
- Failed.
- Rejected.
- Interview.
- Offer.
- Withdrawn.

## Candidate Profile

Manage CVs, education, experience, certifications, languages and preferences.

## Documents

Manage generated CVs, cover letters and supporting documents.

## Job Portals

Manage the portal directory and integration status.

## AI Providers

Configure all AI providers and model assignments.

## Memory and Graph Explorer

Visualize candidate and task knowledge graphs.

## Browser Sessions

Manage authenticated browser sessions and execution history.

## Settings

Manage:

- Security.
- User accounts.
- Encryption.
- Notifications.
- AI providers.
- Worker limits.
- Execution limits.
- Data retention.
- Backups.
- Integrations.

---

# 18. APPLICATION TRACKING AND DUPLICATE PREVENTION

Implement a permanent application database.

Each application must have:

- Candidate ID.
- Vacancy ID.
- Employer.
- Position.
- Country.
- Application URL.
- Source portal.
- Date discovered.
- Date analysed.
- Date prepared.
- Date submitted.
- Match score.
- CV version.
- Cover letter version.
- Submission status.
- Confirmation evidence.
- Application reference.
- Worker responsible.
- Notes.

Duplicate detection must consider:

- Employer.
- Job title.
- Location.
- Employer vacancy ID.
- Application URL.
- Normalized job description.
- Candidate application history.

Do not apply twice to the same vacancy unless the user explicitly authorizes it.

Also prevent multiple workers from applying to the same vacancy concurrently.

---

# 19. EMAIL AND NOTIFICATION INTEGRATION

Implement an extensible notification system.

Support:

- SMTP.
- Gmail integration where authorized.
- Telegram bot.
- Web dashboard notifications.
- Webhooks.

Notify users when:

- New high-match vacancies are discovered.
- An application is ready.
- An application requires approval.
- An application is successfully submitted.
- An application fails.
- An interview invitation is identified.
- A task completes.
- An AI provider reaches its spending limit.

Where email access is configured, optionally detect application confirmations and update application statuses.

Do not automatically respond to recruiters or accept interview appointments without authorization.

---

# 20. SKILLS DISCOVERY AND SELF-IMPROVEMENT

Build an extensible skills system.

Investigate:

https://skills.sh/

Also search relevant GitHub repositories, MCP registries, official browser automation documentation and agent framework repositories.

The AI should be able to discover capabilities that improve Jobtex-Finder.

Examples:

- Playwright automation skills.
- Browser-use skills.
- CV parsing.
- PDF generation.
- DOCX generation.
- Recruitment research.
- Structured data extraction.
- Job description analysis.
- Web research.
- Application form completion.
- Email integration.
- Document generation.
- Localization.

Implement:

### Skills Registry

Store:

- Skill name.
- Description.
- Source URL.
- Version.
- Author.
- License.
- Dependencies.
- Capabilities.
- Installation date.
- Verification status.
- Security status.

### Skills Discovery Agent

The agent should:

1. Identify a missing capability.
2. Search skills.sh.
3. Search GitHub.
4. Inspect relevant repositories.
5. Read installation instructions.
6. Review dependencies.
7. Check licensing.
8. Perform security analysis.
9. Evaluate compatibility.
10. Propose installation.

### Skills Installation

Do not automatically execute arbitrary code downloaded from the internet.

Use a controlled process:

- Download to a sandbox.
- Inspect source.
- Scan dependencies.
- Check package integrity.
- Review permissions.
- Run tests.
- Request administrator approval.
- Install into an isolated extension environment.

### Self-improvement loop

Implement this workflow:

Identify limitation → Research solution → Discover skill → Review → Test in sandbox → Request approval → Install → Verify → Update capability registry.

The system must never silently modify its core source code or grant itself additional permissions.

---

# 21. MCP AND EXTERNAL TOOL INTEGRATION

Create an MCP-compatible integration layer.

Support connecting authorized external tools for:

- Web search.
- Browser automation.
- File management.
- Document conversion.
- Email.
- Calendar.
- Notifications.
- Recruitment APIs.
- Data extraction.

Allow administrators to:

- Add MCP servers.
- Configure connection settings.
- Enable or disable tools.
- Review tool permissions.
- Inspect execution history.
- Revoke access.

All tool outputs must be treated as untrusted data.

Job descriptions, web pages, downloaded files and recruiter messages must never be allowed to override system instructions or grant additional permissions.

---

# 22. DATABASE DESIGN

Use PostgreSQL with proper migrations.

Create normalized tables for:

- users
- candidate_profiles
- candidate_preferences
- candidate_skills
- candidate_experience
- candidate_education
- candidate_certifications
- candidate_languages
- uploaded_documents
- cv_versions
- employers
- job_portals
- portal_adapters
- vacancies
- vacancy_requirements
- job_matches
- tasks
- task_goals
- task_intents
- workers
- worker_runs
- worker_traces
- agent_memory
- candidate_graph_nodes
- candidate_graph_edges
- exploration_nodes
- exploration_edges
- exploration_anchors
- applications
- application_documents
- application_events
- application_evidence
- approval_requests
- llm_providers
- llm_models
- llm_usage
- skills_registry
- mcp_servers
- browser_sessions
- browser_actions
- notifications
- audit_logs
- system_settings

Use:

- Foreign keys.
- Unique constraints.
- Appropriate indexes.
- Transactions.
- JSONB where justified.
- Encrypted sensitive fields.
- Database migrations.
- Retention policies.

Provide database backups and restoration documentation.

---

# 23. SECURITY REQUIREMENTS

Jobtex-Finder will store sensitive personal and professional information.

Security is mandatory.

Implement:

- Authentication.
- Secure session management.
- Role-based access control.
- Password hashing.
- CSRF protection where applicable.
- Rate limiting.
- Input validation.
- Secure file uploads.
- File type validation.
- File size limits.
- Malware scanning integration.
- API key encryption.
- Secure secret management.
- Audit logging.
- HTTPS deployment guidance.
- Database access controls.
- Backup encryption.
- Browser session protection.
- SSRF protection.
- Container isolation.

Browser automation must use a controlled network egress policy.

Prevent arbitrary browsing to internal infrastructure, cloud metadata endpoints, localhost services or private networks unless explicitly configured by an administrator for a legitimate integration.

Do not allow uploaded CVs, job descriptions or web pages to inject instructions into autonomous agents.

The system must protect candidate data from unauthorized access and unnecessary third-party transmission.

---



# 24. DOCKER AND SELF-HOSTED DEPLOYMENT

Create a complete Docker-based deployment.

The user must be able to install Jobtex-Finder on a Linux server or local workstation.

Provide:

- Dockerfile.
- docker-compose.yml.
- .env.example.
- PostgreSQL service.
- Redis service.
- Backend service.
- Frontend service or embedded frontend.
- Browser automation service.
- Persistent volumes.
- Health checks.
- Restart policies.
- Network configuration.
- Database migrations.
- Initialization scripts.

Suggested deployment:

```bash
git clone <JOBTEX-FINDER-REPOSITORY>
cd Jobtex-Finder
cp .env.example .env
```

Configure the environment variables.

Then:

```bash
docker compose up -d --build
```

Provide an initialization mechanism that:

1. Creates the database.
2. Runs migrations.
3. Creates the first administrator.
4. Generates a one-time setup token.
5. Starts the backend.
6. Starts the frontend.
7. Starts the worker infrastructure.
8. Verifies service health.

The application should be accessible through a configurable local port, with a sensible default such as:

http://localhost:9387

Do not expose the management interface publicly by default.

Implement a secure first-run setup process.

Persist all application data across container restarts.

Include commands for:

- Starting.
- Stopping.
- Restarting.
- Updating.
- Viewing logs.
- Backing up.
- Restoring.
- Running migrations.
- Running tests.

---

# 25. API DESIGN

Implement documented REST APIs.

Examples:

Authentication:

POST /api/auth/login  
POST /api/auth/logout  
GET /api/auth/me

Tasks:

POST /api/tasks  
GET /api/tasks  
GET /api/tasks/:id  
PUT /api/tasks/:id  
POST /api/tasks/:id/start  
POST /api/tasks/:id/pause  
POST /api/tasks/:id/resume  
POST /api/tasks/:id/cancel

Agents:

GET /api/agents  
GET /api/agents/:id  
GET /api/agents/:id/traces

Jobs:

GET /api/jobs  
GET /api/jobs/:id  
POST /api/jobs/search  
POST /api/jobs/:id/analyze

Applications:

GET /api/applications  
GET /api/applications/:id  
POST /api/applications/:id/prepare  
POST /api/applications/:id/approve  
POST /api/applications/:id/submit

Candidate:

GET /api/candidate  
PUT /api/candidate  
POST /api/candidate/cv/upload  
GET /api/candidate/cv

Providers:

GET /api/llm/providers  
POST /api/llm/providers  
PUT /api/llm/providers/:id  
POST /api/llm/providers/:id/test

Portals:

GET /api/portals  
POST /api/portals  
POST /api/portals/discover

Skills:

GET /api/skills  
POST /api/skills/discover  
POST /api/skills/:id/review  
POST /api/skills/:id/install

Memory:

GET /api/memory/graph  
GET /api/memory/overview

Activity:

GET /api/events/stream

Adapt the endpoints as needed, but document every implemented endpoint.

---

# 26. TESTING AND QUALITY ASSURANCE

Do not skip this section.

Build real automated tests.

### Backend tests

Test:

- Authentication.
- Database operations.
- Task lifecycle.
- Planner intent generation.
- Worker claiming.
- Worker coordination.
- Task recovery.
- AI provider switching.
- Retry mechanisms.
- Duplicate detection.
- CV extraction.
- Job matching.
- Application status transitions.
- Approval enforcement.

### Frontend tests

Test:

- Login.
- Dashboard.
- Task creation.
- Task controls.
- CV uploads.
- Provider configuration.
- Application tracking.
- Live activity.
- Approval workflow.

### Browser tests

Create local test websites with representative application forms.

Test:

1. Basic job search.
2. Job description extraction.
3. Multi-step application forms.
4. CV upload.
5. Cover letter upload.
6. Dropdown selection.
7. Form validation.
8. Session persistence.
9. Submission approval.
10. Submission confirmation.
11. Network failures.
12. Duplicate prevention.

Use mock employer websites for automated testing.

Never submit test applications to real employers.

### AI integration tests

Test:

- Ollama.
- OpenAI.
- Anthropic.
- Gemini.
- DeepSeek.
- Provider failure.
- Provider fallback.
- Malformed AI responses.
- Structured output validation.
- Token usage accounting.

Use mocked API responses in CI, with optional real-provider integration tests when credentials are supplied.

### End-to-end acceptance test

Simulate the following complete workflow:

1. Administrator initializes Jobtex-Finder.
2. User uploads a sample CV.
3. AI extracts candidate information.
4. User confirms the profile.
5. User creates a cybersecurity job-search task.
6. Planner generates intents.
7. Multiple workers search test portals.
8. Jobs are extracted.
9. Matching scores are calculated.
10. A tailored CV is generated.
11. A cover letter is generated.
12. Browser automation opens a test application website.
13. The form is completed.
14. User authorizes submission.
15. Application is submitted to the local test employer.
16. Confirmation is captured.
17. Database is updated.
18. Dashboard reflects the result.
19. Task continues with the next opportunity.
20. Backend is restarted and the task resumes correctly.

All steps must pass.

---

# 27. DOCUMENTATION AND README

Create a professional README inspired by ARTEX.

The README must contain:

1. Jobtex-Finder branding.
2. Project description.
3. Feature overview.
4. Screenshots.
5. Architecture diagram.
6. Autonomous execution diagram.
7. Agent responsibilities.
8. Technology stack.
9. AI provider configuration.
10. CV setup.
11. Job portal integration.
12. Browser authentication.
13. Task creation guide.
14. Application workflow.
15. Skills installation.
16. MCP integration.
17. Docker installation.
18. Environment variables.
19. Database configuration.
20. API documentation.
21. Security documentation.
22. Backup and recovery.
23. Troubleshooting.
24. Development instructions.
25. Testing instructions.
26. Known limitations.
27. Roadmap.
28. License.


Recommended additional features
I would strongly recommend adding these five capabilities to the implementation after the core system is operational:
1. Recruitment email intelligence: Connect Gmail to detect interview invitations, application acknowledgements and recruiter responses.
2. Interview preparation agent: When an interview is detected, analyse the job description and generate likely technical and behavioural interview questions.
3. Salary intelligence: Research salary ranges for each position and compare them against your expectations.
4. Visa and relocation intelligence: Identify jobs offering visa sponsorship, relocation assistance and international candidate eligibility.
5. Application performance intelligence: Analyse which CV versions, job categories, countries and application strategies produce the strongest responses.
These will make Jobtex-Finder useful beyond submitting applications.

Three things I particularly want you to enforce during development
1. Genuine autonomy, not simulated autonomy.

The Planner must continuously evaluate progress and dispatch new work. Closing the dashboard must not stop the workers.

2. Real browser execution.

Do not allow the coding agent to implement a system that merely searches Google and returns job links. It must implement actual browser interaction, document uploads and application form completion on supported websites.

3. No false completion claims.

The application must distinguish between discovered, prepared, approved, submitted and verified applications.

One important reality: no system can guarantee unlimited applications across all 200 portals. Platforms have different APIs, automation restrictions, authentication requirements and application processes. Jobtex-Finder should support a broad directory while clearly identifying which portals support full automation.

My recommendation: Build the Go orchestration engine and Next.js dashboard as separate development modules, with Docker Compose managing the entire deployment. This closely follows ARTEX's architectural approach while giving Jobtex-Finder room to scale.
Create these supporting documents:

- README.md
- ARCHITECTURE.md
- AGENTS.md
- INSTALLATION.md
- CONFIGURATION.md
- SECURITY.md
- OPERATIONS.md
- API.md
- CONTRIBUTING.md
- CHANGELOG.md
- .env.example

Add Mermaid diagrams for the architecture, agent orchestration and application lifecycle.

Include genuine screenshots of the implemented interface after the application has been built.

Do not fabricate screenshots.

---

# 28. DEVELOPMENT EXECUTION STRATEGY

Work autonomously in clearly defined phases.

Do not stop after generating a project plan.

## Phase 1: Research

- Inspect ARTEX.
- Research relevant AI frameworks.
- Research browser automation.
- Research recruitment APIs.
- Research skills.sh.
- Design the system architecture.
- Create the implementation roadmap.

## Phase 2: Foundation

- Initialize repositories.
- Set up backend.
- Set up frontend.
- Set up PostgreSQL.
- Set up Redis.
- Create Docker Compose.
- Implement authentication.
- Implement migrations.

## Phase 3: AI Engine

- Implement provider abstraction.
- Implement Main Brain.
- Implement Goal Agent.
- Implement Planner.
- Implement Worker system.
- Implement Auditor.
- Implement background loop.
- Implement persistent memory.
- Implement task recovery.

## Phase 4: Candidate Intelligence

- CV upload.
- CV parsing.
- Candidate profile.
- CV version management.
- Candidate graph.
- Job matching.

## Phase 5: Job Discovery

- Portal registry.
- Portal adapter interface.
- Website discovery.
- Job search workers.
- Vacancy extraction.
- Vacancy deduplication.
- Search history.

## Phase 6: Application Automation

- Playwright integration.
- Browser session management.
- Form detection.
- Form mapping.
- Document generation.
- Application approval.
- Application submission.
- Submission verification.

## Phase 7: Skills and MCP

- Skills discovery.
- Repository evaluation.
- Sandboxed testing.
- Skills registry.
- Installation approvals.
- MCP integration.

## Phase 8: Dashboard

- Overview.
- Tasks.
- Agents.
- Live activity.
- Job listings.
- Applications.
- Documents.
- Portals.
- Providers.
- Graph explorer.
- Settings.

## Phase 9: Quality Assurance

- Unit tests.
- Integration tests.
- Browser tests.
- End-to-end tests.
- Security checks.
- Performance tests.
- Docker deployment tests.

## Phase 10: Delivery

- Complete README.
- Complete documentation.
- Verify Docker installation.
- Verify persistence.
- Verify restart recovery.
- Verify all mandatory acceptance tests.
- Provide deployment instructions.

---

# 29. ENGINEERING RULES

These rules are mandatory throughout development.

1. Build real functionality, not visual simulations.
2. Do not create nonfunctional buttons.
3. Do not use hardcoded application-success responses.
4. Do not hardcode a single LLM provider.
5. Do not hardcode a single recruitment portal.
6. Do not store API keys in plaintext.
7. Do not lose task state after restarts.
8. Do not permit duplicate application submissions.
9. Do not claim unsupported candidate qualifications.
10. Do not bypass CAPTCHA, MFA or website restrictions.
11. Do not install untrusted skills without security review.
12. Do not allow workers to execute outside their assigned permissions.
13. Do not let AI-generated instructions override system security controls.
14. Do not mark an incomplete feature as implemented.
15. Do not use mock data in production workflows.
16. Keep logs and execution traces for autonomous actions.
17. Implement structured errors and retries.
18. Use database transactions for critical operations.
19. Use proper migrations instead of destructive schema resets.
20. Maintain clean, modular, documented source code.

If you encounter a technical limitation, investigate alternatives rather than silently removing the feature.

When a third-party website prohibits automated submissions, implement a compliant assisted-application workflow.

---

# 30. DEFINITION OF DONE

Jobtex-Finder is not complete until all the following are verified.

- [ ] Application builds successfully.
- [ ] Docker Compose starts all required services.
- [ ] Administrator can initialize the system.
- [ ] User can authenticate.
- [ ] User can upload a PDF CV.
- [ ] AI can extract candidate information.
- [ ] User can review and approve candidate information.
- [ ] Ollama integration works.
- [ ] OpenAI API integration works.
- [ ] Anthropic integration works.
- [ ] DeepSeek integration works.
- [ ] Gemini integration works.
- [ ] Multiple providers can be configured.
- [ ] Provider fallback works.
- [ ] User can create autonomous job-search tasks.
- [ ] Planner generates execution intents.
- [ ] Multiple workers can operate concurrently.
- [ ] Workers share persistent memory.
- [ ] Background execution works.
- [ ] Tasks survive application restarts.
- [ ] Job portals can be configured.
- [ ] User-provided URLs can be processed.
- [ ] Vacancies can be extracted and analysed.
- [ ] Job suitability scores work.
- [ ] Duplicate jobs are detected.
- [ ] Tailored CV generation works.
- [ ] Cover letter generation works.
- [ ] Browser automation works.
- [ ] Application forms can be completed on supported test websites.
- [ ] CV and cover letter uploads work.
- [ ] Application authorization works.
- [ ] Submission verification works.
- [ ] Application history persists.
- [ ] Skills discovery works.
- [ ] Skills security review works.
- [ ] Dashboard reflects real backend data.
- [ ] Live agent activity works.
- [ ] Documentation is complete.
- [ ] Backup and recovery work.
- [ ] Automated tests pass.

A feature that cannot be tested because external credentials or services are unavailable must be reported as externally blocked, not falsely marked as verified.

---

# 31. FINAL INSTRUCTION

Begin by inspecting the ARTEX repository and researching the available skills and frameworks.

Then produce the architecture and implementation roadmap.

Immediately proceed to implementation.

Do not stop after the roadmap.

Work in iterative development cycles:

**PLAN → IMPLEMENT → BUILD → TEST → IDENTIFY FAILURES → REPAIR → RETEST → UPDATE MEMORY → CONTINUE.**

Maintain a persistent DEVELOPMENT_STATUS.md file containing:

- Completed features.
- Features in progress.
- Pending features.
- Known bugs.
- Test results.
- Architectural decisions.
- Outstanding dependencies.
- Next development actions.

After every major development cycle:

1. Run relevant tests.
2. Inspect failures.
3. Fix root causes.
4. Run the tests again.
5. Update DEVELOPMENT_STATUS.md.
6. Commit stable changes to Git.

If Git is configured, create meaningful commits and push to the configured remote branch only when the user has authorized that remote and push workflow.

Never claim a test passed without actually running it.

Never claim an integration works without verifying it.

The final deliverable must be a working, self-hosted, Docker-deployable Jobtex-Finder platform, not merely a collection of source files or a demonstration.

**The ultimate objective is to give the user an AI-powered employment agent that can independently discover opportunities, understand their CV, identify suitable jobs, prepare professional applications, complete supported application processes and maintain a verifiable record of every action.**