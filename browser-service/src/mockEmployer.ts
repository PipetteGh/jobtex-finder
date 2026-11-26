import crypto from "node:crypto";
import express, { Router } from "express";
import multer from "multer";

export interface MockJob {
  id: string;
  external_id: string;
  title: string;
  employer_name: string;
  location: string;
  country: string;
  work_mode: string;
  employment_type: string;
  salary_min: number;
  salary_max: number;
  salary_currency: string;
  visa_sponsorship: boolean;
  relocation_support: boolean;
  description: string;
  required_skills: string[];
  preferred_skills: string[];
  languages_required: string[];
}

export interface SubmittedRecord {
  reference: string;
  job_id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  country: string;
  linkedin: string;
  cv_filename: string;
  cv_bytes: number;
  cover_letter_filename: string;
  cover_letter_bytes: number;
  work_auth_confirmed: boolean;
  submitted_at: string;
}

const mockJobs: MockJob[] = [
  {
    id: "sec-munich-01",
    external_id: "MOCK-SEC-01",
    title: "Senior Cloud Security Engineer (AWS / Zero Trust)",
    employer_name: "AlpineSec GmbH",
    location: "Munich, Germany",
    country: "Germany",
    work_mode: "hybrid",
    employment_type: "full-time",
    salary_min: 85000,
    salary_max: 112000,
    salary_currency: "EUR",
    visa_sponsorship: true,
    relocation_support: true,
    description:
      "AlpineSec GmbH is hiring a Senior Cloud Security Engineer in Munich, Germany. You will architect AWS cloud security controls, Zero Trust networking, Kubernetes hardening, WAF and DDoS defenses, and SIEM detection engineering. Visa sponsorship and relocation support provided. English working language.",
    required_skills: ["AWS", "Kubernetes", "Zero Trust", "SIEM", "WAF", "Linux", "Python"],
    preferred_skills: ["Terraform", "CISSP", "ISO 27001"],
    languages_required: ["English"],
  },
  {
    id: "devsecops-berlin-02",
    external_id: "MOCK-SEC-02",
    title: "DevSecOps & Application Security Engineer",
    employer_name: "CyberShield Berlin AG",
    location: "Berlin, Germany",
    country: "Germany",
    work_mode: "remote",
    employment_type: "full-time",
    salary_min: 78000,
    salary_max: 102000,
    salary_currency: "EUR",
    visa_sponsorship: true,
    relocation_support: true,
    description:
      "Join CyberShield Berlin AG remotely across Germany or Austria. Build automated DevSecOps CI/CD pipelines, container security scanning, vulnerability management, and SIEM/SOAR telemetry. Visa sponsorship and English-speaking team.",
    required_skills: ["DevSecOps", "Kubernetes", "Docker", "CI/CD", "Vulnerability Management", "Python", "SIEM"],
    preferred_skills: ["Go", "Terraform", "AWS"],
    languages_required: ["English"],
  },
  {
    id: "soc-vienna-03",
    external_id: "MOCK-SEC-03",
    title: "Cybersecurity Architect & Incident Response Lead",
    employer_name: "DanubeTrust Systems GmbH",
    location: "Vienna, Austria",
    country: "Austria",
    work_mode: "hybrid",
    employment_type: "full-time",
    salary_min: 82000,
    salary_max: 108000,
    salary_currency: "EUR",
    visa_sponsorship: true,
    relocation_support: false,
    description:
      "Design enterprise Security Architecture, Zero Trust IAM, Network Security, SIEM correlation, and Incident Response playbooks in Vienna, Austria. International English-speaking engineering group.",
    required_skills: ["Security Architecture", "Zero Trust", "Network Security", "SIEM", "Incident Response"],
    preferred_skills: ["CISSP", "NIS2", "ISO 27001"],
    languages_required: ["English", "German"],
  },
];

const submissions: SubmittedRecord[] = [];

export function createMockEmployerRouter(baseURLProvider: () => string): Router {
  const router = Router();
  const upload = multer({ storage: multer.memoryStorage(), limits: { fileSize: 15 * 1024 * 1024 } });

  // JSON job discovery API
  router.get("/api/jobs", (req, res) => {
    const q = String(req.query.q || "").toLowerCase();
    const base = baseURLProvider();
    const filtered = mockJobs
      .filter((j) => {
        if (!q) return true;
        const hay = `${j.title} ${j.employer_name} ${j.location} ${j.description} ${j.required_skills.join(" ")}`.toLowerCase();
        return q.split(/\s+/).some((tok) => tok.length >= 3 && hay.includes(tok));
      })
      .map((j) => ({
        ...j,
        application_url: `${base}/mock-employer/apply/${j.id}`,
        source_url: `${base}/mock-employer/jobs/${j.id}`,
        source_portal: "Local Mock Employer Test Portal",
      }));
    res.json({ jobs: filtered });
  });

  // Inspection endpoint for automated test verification
  router.get("/api/submissions", (_req, res) => {
    res.json({ submissions });
  });

  router.post("/api/reset", (_req, res) => {
    submissions.length = 0;
    res.json({ ok: true });
  });

  // HTML Career Board Search Page
  router.get("/", (req, res) => {
    const q = String(req.query.q || "").toLowerCase();
    const base = baseURLProvider();
    const list = mockJobs.filter((j) => !q || `${j.title} ${j.description} ${j.location}`.toLowerCase().includes(q));
    const cards = list
      .map(
        (j) => `
      <article class="job-card" data-job-id="${j.id}">
        <h2><a href="${base}/mock-employer/jobs/${j.id}">${j.title}</a></h2>
        <div class="employer">${j.employer_name}</div>
        <div class="location">${j.location} · ${j.work_mode}</div>
        <p>${j.description}</p>
        <a class="apply-link" href="${base}/mock-employer/apply/${j.id}">Apply Now</a>
      </article>`
      )
      .join("\n");

    res.type("html").send(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>EuroCyber Careers — Local Mock Employer Portal</title></head>
<body>
  <h1>EuroCyber Careers — Open Cybersecurity Vacancies</h1>
  <form method="GET" action="/mock-employer">
    <input type="search" name="q" placeholder="Search cybersecurity jobs..." value="${q.replace(/"/g, "&quot;")}" />
    <button type="submit">Search Jobs</button>
  </form>
  <section id="job-listings">${cards}</section>
</body></html>`);
  });

  // Individual Job Detail Page with Schema.org JSON-LD JobPosting
  router.get("/jobs/:id", (req, res) => {
    const job = mockJobs.find((j) => j.id === req.params.id);
    if (!job) return res.status(404).send("Vacancy not found");
    const base = baseURLProvider();
    const ld = {
      "@context": "https://schema.org",
      "@type": "JobPosting",
      title: job.title,
      description: job.description,
      hiringOrganization: { "@type": "Organization", name: job.employer_name },
      jobLocation: { "@type": "Place", address: { addressLocality: job.location, addressCountry: job.country } },
      url: `${base}/mock-employer/apply/${job.id}`,
    };
    res.type("html").send(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>${job.title} — ${job.employer_name}</title>
<script type="application/ld+json">${JSON.stringify(ld)}</script></head>
<body>
  <h1>${job.title}</h1>
  <h2>${job.employer_name} · ${job.location}</h2>
  <p>${job.description}</p>
  <a id="apply-btn" href="${base}/mock-employer/apply/${job.id}">Apply for this position</a>
</body></html>`);
  });

  // Representative 2-Step Application Form (Personal Info + File Uploads -> Step 2 Legal Declarations -> Submit)
  router.get("/apply/:id", (req, res) => {
    const job = mockJobs.find((j) => j.id === req.params.id);
    if (!job) return res.status(404).send("Vacancy not found");
    res.type("html").send(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Apply: ${job.title} at ${job.employer_name}</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 720px; margin: 2rem auto; padding: 0 1rem; }
  .step { border: 1px solid #ddd; padding: 1.5rem; border-radius: 8px; margin-bottom: 1rem; }
  .hidden { display: none; }
  label { display: block; margin-top: 0.75rem; font-weight: 600; }
  input[type="text"], input[type="email"], input[type="tel"], input[type="url"], select { width: 100%; padding: 0.5rem; margin-top: 0.25rem; }
  .error { color: #b91c1c; font-weight: 600; margin-top: 0.5rem; }
  button { margin-top: 1rem; padding: 0.6rem 1.2rem; cursor: pointer; }
</style></head>
<body>
  <h1>Apply for ${job.title}</h1>
  <p><strong>${job.employer_name}</strong> — ${job.location}</p>
  <form id="application-form" method="POST" action="/mock-employer/apply/${job.id}" enctype="multipart/form-data">
    <div id="step-1" class="step">
      <h2>Step 1 of 2: Candidate Information & Documents</h2>
      <label for="first_name">First Name *</label>
      <input id="first_name" name="first_name" type="text" required />

      <label for="last_name">Last Name *</label>
      <input id="last_name" name="last_name" type="text" required />

      <label for="email">Email Address *</label>
      <input id="email" name="email" type="email" required />

      <label for="phone">Telephone</label>
      <input id="phone" name="phone" type="tel" />

      <label for="country">Country *</label>
      <select id="country" name="country" required>
        <option value="">Select Country</option>
        <option value="Germany">Germany</option>
        <option value="Austria">Austria</option>
        <option value="Switzerland">Switzerland</option>
        <option value="Netherlands">Netherlands</option>
        <option value="United Kingdom">United Kingdom</option>
        <option value="Ghana">Ghana</option>
        <option value="Other / International">Other / International</option>
      </select>

      <label for="linkedin">LinkedIn Profile URL</label>
      <input id="linkedin" name="linkedin" type="url" />

      <label for="notice_period">Notice Period</label>
      <input id="notice_period" name="notice_period" type="text" />

      <label for="cv">Upload Resume / CV (PDF/DOCX) *</label>
      <input id="cv" name="cv" type="file" accept=".pdf,.docx,.doc" required />

      <label for="cover_letter">Upload Cover Letter (PDF/DOCX)</label>
      <input id="cover_letter" name="cover_letter" type="file" accept=".pdf,.docx" />

      <div id="step1-error" class="error"></div>
      <button type="button" id="next-step-btn" onclick="goStep2()">Next Step</button>
    </div>

    <div id="step-2" class="step hidden">
      <h2>Step 2 of 2: Declarations & Final Submission</h2>
      <label>
        <input type="checkbox" id="work_auth_declaration" name="work_auth_declaration" value="yes" required />
        I confirm that my work authorization and candidate information are accurate and truthful.
      </label>
      <label>
        <input type="checkbox" id="privacy_consent" name="privacy_consent" value="yes" required />
        I consent to recruitment data processing under GDPR.
      </label>
      <button type="submit" id="submit-application-btn">Submit Application</button>
    </div>
  </form>
  <script>
    function goStep2() {
      const fn = document.getElementById('first_name').value.trim();
      const em = document.getElementById('email').value.trim();
      const cv = document.getElementById('cv').files.length;
      if (!fn || !em || !cv) {
        document.getElementById('step1-error').textContent = 'Please complete First Name, Email, and upload your CV.';
        return;
      }
      document.getElementById('step1-error').textContent = '';
      document.getElementById('step-1').classList.add('hidden');
      document.getElementById('step-2').classList.remove('hidden');
    }
  </script>
</body></html>`);
  });

  // CAPTCHA Challenge Test Page (Verifies Browser Worker pauses cleanly and NEVER bypasses CAPTCHA!)
  router.get("/apply-captcha/:id", (req, res) => {
    res.type("html").send(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Human Verification Required</title></head>
<body>
  <h1>Verify you are human</h1>
  <div class="g-recaptcha" data-sitekey="mock-test-key">reCAPTCHA security check required before continuing.</div>
  <form><input name="email" type="email" /><button type="submit">Continue</button></form>
</body></html>`);
  });

  // Real POST submission handler verifying files, fields, duplicate check & issuing confirmation reference
  router.post(
    "/apply/:id",
    upload.fields([
      { name: "cv", maxCount: 1 },
      { name: "cover_letter", maxCount: 1 },
    ]),
    (req, res) => {
      const job = mockJobs.find((j) => j.id === req.params.id);
      if (!job) return res.status(404).send("Vacancy not found");

      const body = req.body as Record<string, string>;
      const files = (req.files || {}) as Record<string, Express.Multer.File[]>;
      const cvFile = files.cv?.[0];
      const clFile = files.cover_letter?.[0];

      if (!body.first_name || !body.email || !cvFile) {
        return res.status(400).type("html").send(`<html><body><h1>Validation Error</h1><p>Missing required fields or CV file.</p></body></html>`);
      }

      // Enforce duplicate prevention on employer side too
      const dup = submissions.find((s) => s.job_id === job.id && s.email.toLowerCase() === body.email.toLowerCase());
      if (dup) {
        return res.status(409).type("html").send(`<html><body><h1>Duplicate Application Detected</h1><p>An application for ${job.title} from ${body.email} was already received (Reference: ${dup.reference}).</p></body></html>`);
      }

      const ref = `APP-2026-${crypto.randomBytes(3).toString("hex").toUpperCase()}`;
      const rec: SubmittedRecord = {
        reference: ref,
        job_id: job.id,
        first_name: body.first_name,
        last_name: body.last_name || "",
        email: body.email,
        phone: body.phone || "",
        country: body.country || "",
        linkedin: body.linkedin || "",
        cv_filename: cvFile.originalname,
        cv_bytes: cvFile.size,
        cover_letter_filename: clFile?.originalname || "",
        cover_letter_bytes: clFile?.size || 0,
        work_auth_confirmed: body.work_auth_declaration === "yes",
        submitted_at: new Date().toISOString(),
      };
      submissions.push(rec);

      res.status(200).type("html").send(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Application Confirmed — ${ref}</title></head>
<body>
  <main id="confirmation">
    <h1>Application Successfully Submitted</h1>
    <p>Thank you for applying to <strong>${job.title}</strong> at <strong>${job.employer_name}</strong>.</p>
    <p>Application Reference: <strong id="reference-number">${ref}</strong></p>
    <p>Received CV: ${cvFile.originalname} (${cvFile.size} bytes)</p>
    ${clFile ? `<p>Received Cover Letter: ${clFile.originalname} (${clFile.size} bytes)</p>` : ""}
  </main>
</body></html>`);
    }
  );

  return router;
}
