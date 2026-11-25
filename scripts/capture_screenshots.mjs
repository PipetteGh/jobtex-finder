import fs from "node:fs";
import path from "node:path";
import { chromium } from "../browser-service/node_modules/playwright-core/index.mjs";

const BASE = process.env.JOBTEX_BASE_URL || "http://127.0.0.1:9387";
const OUT_DIR = path.resolve("screenshots");
fs.mkdirSync(OUT_DIR, { recursive: true });

function findChrome() {
  for (const c of [
    "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
    "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe",
    "/usr/bin/chromium",
    "/usr/bin/google-chrome",
  ]) {
    if (fs.existsSync(c)) return c;
  }
  return undefined;
}

async function run() {
  const email = process.env.JOBTEX_DEMO_EMAIL || "admin@jobtex.local";
  const password = process.env.JOBTEX_DEMO_PASSWORD || "AdminPass!2026";
  const token = process.env.JOBTEX_DEMO_TOKEN || "";

  const browser = await chromium.launch({ headless: true, executablePath: findChrome() });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const page = await ctx.newPage();

  if (token) {
    await page.goto(`${BASE}/login`, { waitUntil: "networkidle" });
    await page.evaluate((t) => window.localStorage.setItem("jobtex_token", t), token);
  } else {
    await page.goto(`${BASE}/login`, { waitUntil: "networkidle" });
    await page.fill('input[type="email"]', email);
    await page.fill('input[type="password"]', password);
    await page.click('button[type="submit"]');
    await page.waitForURL(`${BASE}/`, { timeout: 15000 });
  }

  const views = [
    { path: "/", file: "overview.png" },
    { path: "/chat", file: "chat.png" },
    { path: "/agents", file: "agents-studio.png" },
    { path: "/tasks", file: "tasks.png" },
    { path: "/candidate", file: "candidate-linkedin.png" },
    { path: "/jobs", file: "jobs.png" },
    { path: "/applications", file: "applications.png" },
    { path: "/graph", file: "graph-explorer.png" },
    { path: "/portals", file: "portals.png" },
    { path: "/providers", file: "providers.png" },
    { path: "/llm-records", file: "llm-records.png" },
    { path: "/skills", file: "skills-mcp.png" },
    { path: "/tools", file: "tools.png" },
    { path: "/guardrails", file: "guardrails.png" },
    { path: "/executions", file: "executions.png" },
    { path: "/activity", file: "live-activity.png" },
    { path: "/settings", file: "settings.png" },
  ];

  for (const v of views) {
    await page.goto(`${BASE}${v.path}`, { waitUntil: "networkidle" });
    await page.waitForTimeout(1100);
    if (v.path === "/tasks") {
      // Select the first task card so Planner Todo, Adaptive Approaches, Per-Intent Steering, and /btw render
      const card = page.locator('div.card.cursor-pointer').first();
      if ((await card.count()) > 0) {
        await card.click();
        await page.waitForTimeout(900);
      }
    }
    await page.screenshot({ path: path.join(OUT_DIR, v.file), fullPage: false });
    console.log(`[screenshot] captured screenshots/${v.file}`);
  }

  await browser.close();
}

run().catch((err) => {
  console.error(err);
  process.exit(1);
});
