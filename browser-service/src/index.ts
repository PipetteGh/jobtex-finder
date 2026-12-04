import path from "node:path";
import express from "express";
import { BrowserEngine } from "./browserEngine.js";
import { createMockEmployerRouter } from "./mockEmployer.js";

const PORT = Number(process.env.BROWSER_PORT || 9388);
const BIND = process.env.BROWSER_BIND_ADDR || "127.0.0.1";
const DATA_DIR = path.resolve(process.env.JOBTEX_DATA_DIR || "../data");
const HEADLESS = process.env.BROWSER_HEADLESS !== "false";
const SERVICE_TOKEN = process.env.JOBTEX_BROWSER_SERVICE_TOKEN || "";

const app = express();
app.use(express.json({ limit: "2mb" }));

const engine = new BrowserEngine({ dataDir: DATA_DIR, headless: HEADLESS });

app.get("/health", (_req, res) => {
  res.json({ status: "ok", service: "jobtex-browser-service", headless: HEADLESS, port: PORT });
});

// Mount Local Mock Employer Career & Multi-Step Application Portal for genuine safe E2E browser testing
app.use(
  "/mock-employer",
  createMockEmployerRouter(() => `http://${BIND === "0.0.0.0" ? "127.0.0.1" : BIND}:${PORT}`)
);

// Token guard on automation API routes when configured
app.use("/api/browser", (req, res, next) => {
  if (SERVICE_TOKEN && req.header("X-Jobtex-Browser-Token") !== SERVICE_TOKEN) {
    return res.status(401).json({ ok: false, error: "unauthorized browser service request" });
  }
  next();
});

app.post("/api/browser/discover", async (req, res) => {
  try {
    const { url, keywords = [], limit = 15 } = req.body || {};
    if (!url) return res.status(400).json({ ok: false, error: "url is required" });
    const out = await engine.discoverVacancies(String(url), Array.isArray(keywords) ? keywords : [], Number(limit) || 15);
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/analyze-form", async (req, res) => {
  try {
    const { url, session_id } = req.body || {};
    if (!url) return res.status(400).json({ ok: false, error: "url is required" });
    const out = await engine.analyzeForm(String(url), session_id ? String(session_id) : undefined);
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/screen-intel", async (req, res) => {
  try {
    const { url, session_id } = req.body || {};
    if (!url) return res.status(400).json({ ok: false, error: "url is required" });
    const out = await engine.analyzeScreen(String(url), session_id ? String(session_id) : undefined);
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/apply", async (req, res) => {
  try {
    const body = req.body || {};
    if (!body.url) return res.status(400).json({ ok: false, error: "url is required" });
    const out = await engine.fillOrSubmitApplication({
      url: String(body.url),
      session_id: body.session_id ? String(body.session_id) : undefined,
      fields: body.fields || {},
      cv_file_path: body.cv_file_path ? String(body.cv_file_path) : undefined,
      cover_letter_path: body.cover_letter_path ? String(body.cover_letter_path) : undefined,
      submit: Boolean(body.submit),
      confirm_legal: Boolean(body.confirm_legal),
      strategy: body.strategy ? String(body.strategy) as "direct" | "deep_hunt" | "field_repair" | "dom_guided" : "direct",
      engine: body.engine === "camoufox" || body.engine === "chromium" ? body.engine : undefined,
      dom_actions: body.dom_actions && typeof body.dom_actions === "object" ? body.dom_actions : undefined,
    });
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/submit-otp", async (req, res) => {
  try {
    const { otp_session_id, code } = req.body || {};
    if (!otp_session_id || !code) return res.status(400).json({ ok: false, error: "otp_session_id and code are required" });
    const out = await engine.submitOtpCode(String(otp_session_id), String(code));
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/sessions/start", async (req, res) => {
  try {
    const { session_id, portal_name = "Portal", url } = req.body || {};
    if (!session_id || !url) return res.status(400).json({ ok: false, error: "session_id and url required" });
    const out = await engine.startInteractiveSession(String(session_id), String(portal_name), String(url));
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

app.post("/api/browser/sessions/capture", async (req, res) => {
  try {
    const { session_id } = req.body || {};
    if (!session_id) return res.status(400).json({ ok: false, error: "session_id required" });
    const out = await engine.captureSession(String(session_id));
    res.json(out);
  } catch (err) {
    res.status(400).json({ ok: false, error: err instanceof Error ? err.message : String(err) });
  }
});

const server = app.listen(PORT, BIND, () => {
  console.log(`[browser-service] Playwright automation engine listening on http://${BIND}:${PORT} (headless=${HEADLESS})`);
});

const shutdown = async () => {
  await engine.closeAll();
  server.close(() => process.exit(0));
};
process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
