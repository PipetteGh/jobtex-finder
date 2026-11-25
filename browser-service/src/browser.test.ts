import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { after, before, describe, it } from "node:test";
import express from "express";
import type { Server } from "node:http";
import { BrowserEngine } from "./browserEngine.js";
import { validateBrowserURL } from "./egressGuard.js";
import { createMockEmployerRouter } from "./mockEmployer.js";

describe("Playwright Browser Automation Engine (Section 26)", () => {
  let server: Server;
  let baseURL: string;
  let tmpDir: string;
  let engine: BrowserEngine;
  let sampleCV: string;
  let sampleCL: string;

  before(async () => {
    tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "jobtex-browser-test-"));
    sampleCV = path.join(tmpDir, "alex_weber_cv.pdf");
    sampleCL = path.join(tmpDir, "alex_weber_cl.pdf");
    fs.writeFileSync(sampleCV, "%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n");
    fs.writeFileSync(sampleCL, "%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n");

    const app = express();
    app.use("/mock-employer", createMockEmployerRouter(() => baseURL));
    await new Promise<void>((resolve) => {
      server = app.listen(9388, "127.0.0.1", () => {
        baseURL = "http://127.0.0.1:9388";
        resolve();
      });
    });
    engine = new BrowserEngine({ dataDir: tmpDir, headless: true });
  });

  after(async () => {
    await engine.closeAll();
    await new Promise<void>((resolve) => server.close(() => resolve()));
  });

  it("1. Enforces SSRF egress guard on cloud metadata & unapproved private networks", async () => {
    await assert.rejects(() => validateBrowserURL("http://169.254.169.254/latest/meta-data/"), /blocked/i);
    await assert.rejects(() => validateBrowserURL("http://10.0.0.5/internal"), /blocked/i);
    await assert.rejects(() => validateBrowserURL("file:///etc/passwd"), /blocked/i);
  });

  it("2. Discovers and extracts vacancies from a real HTML job board via Playwright", async () => {
    const res = await engine.discoverVacancies(`${baseURL}/mock-employer`, ["Cloud Security"], 10);
    assert.equal(res.ok, true);
    assert.ok(res.jobs.length >= 1, "expected at least 1 vacancy extracted");
    assert.ok(fs.existsSync(res.screenshot_path), "expected discovery screenshot");
  });

  it("3. Analyzes multi-step form, file inputs, dropdowns, and legal declarations", async () => {
    const res = await engine.analyzeForm(`${baseURL}/mock-employer/apply/sec-munich-01`);
    assert.equal(res.ok, true);
    assert.equal(res.form_found, true);
    assert.equal(res.has_legal_declarations, true);
    assert.equal(res.is_multi_step, true);
    assert.equal(res.has_captcha_or_mfa, false);
  });

  it("4. Detects CAPTCHA challenge and pauses cleanly without bypassing", async () => {
    const res = await engine.fillOrSubmitApplication({
      url: `${baseURL}/mock-employer/apply-captcha/sec-munich-01`,
      fields: { email: "alex@example.de" },
      submit: true,
      confirm_legal: true,
    });
    assert.equal(res.challenge_detected, true);
    assert.equal(res.submitted, false);
  });

  it("5. Fills multi-step form, uploads CV & Cover Letter, and pauses for approval before legal submit", async () => {
    const staged = await engine.fillOrSubmitApplication({
      url: `${baseURL}/mock-employer/apply/sec-munich-01`,
      fields: {
        first_name: "Alex",
        last_name: "Weber",
        email: "alex.weber@example.de",
        phone: "+49 30 12345678",
        country: "Germany",
        linkedin: "https://www.linkedin.com/in/alex-cybersec/",
        notice_period: "1 month",
      },
      cv_file_path: sampleCV,
      cover_letter_path: sampleCL,
      submit: false,
      confirm_legal: false,
    });
    assert.equal(staged.ok, true);
    assert.equal(staged.submitted, false);
    assert.equal(staged.legal_consent_required, true);
    assert.equal(staged.steps_completed, 2);
    assert.ok(staged.filled_fields.includes("cv_upload"));
    assert.ok(staged.filled_fields.includes("cover_letter_upload"));
    assert.ok(fs.existsSync(staged.screenshot_path));
  });

  it("6. Submits authorized application, captures confirmation reference & prevents duplicates", async () => {
    const submitted = await engine.fillOrSubmitApplication({
      url: `${baseURL}/mock-employer/apply/sec-munich-01`,
      fields: {
        first_name: "Alex",
        last_name: "Weber",
        email: "alex.weber@example.de",
        phone: "+49 30 12345678",
        country: "Germany",
        linkedin: "https://www.linkedin.com/in/alex-cybersec/",
      },
      cv_file_path: sampleCV,
      cover_letter_path: sampleCL,
      submit: true,
      confirm_legal: true,
    });
    assert.equal(submitted.ok, true);
    assert.equal(submitted.submitted, true);
    assert.equal(submitted.confirmed, true);
    assert.match(submitted.reference_number || "", /^APP-2026-/);
    assert.ok(fs.existsSync(submitted.screenshot_path));

    // Re-submitting to same vacancy with same email must be rejected as duplicate!
    const dup = await engine.fillOrSubmitApplication({
      url: `${baseURL}/mock-employer/apply/sec-munich-01`,
      fields: {
        first_name: "Alex",
        last_name: "Weber",
        email: "alex.weber@example.de",
        country: "Germany",
      },
      cv_file_path: sampleCV,
      submit: true,
      confirm_legal: true,
    });
    assert.equal(dup.confirmed, false);
  });

  it("7. Persists interactive browser session and captures storage state", async () => {
    const started = await engine.startInteractiveSession("sess-test-01", "MockPortal", `${baseURL}/mock-employer`);
    assert.equal(started.ok, true);
    const captured = await engine.captureSession("sess-test-01");
    assert.equal(captured.ok, true);
    assert.ok(captured.storage_state_json.includes("cookies"));
    assert.ok(fs.existsSync(captured.screenshot_path));
  });
});
