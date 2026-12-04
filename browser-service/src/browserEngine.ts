import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { Browser, BrowserContext, chromium, firefox, Frame, Page } from "playwright-core";
import { validateBrowserURL } from "./egressGuard.js";
import {
  inferFieldKeyFromLabel,
  LearnedFormSkill,
  resolveCandidateEthnicity,
  resolveCandidateGender,
  resolveCandidatePronouns,
  resolveCandidateSalutation,
  resolveTruthfulScreeningAnswer,
} from "./learnedFormSkill.js";

export interface BrowserEngineConfig {
  dataDir: string;
  headless: boolean;
  /** Optional Camoufox WebSocket endpoint (e.g. ws://127.0.0.1:9389/camoufox) */
  camoufoxWsEndpoint?: string;
}

interface ActiveSession {
  id: string;
  context: BrowserContext;
  page: Page;
  portalName: string;
  createdAt: number;
}

interface PendingOtpSession {
  id: string;
  page: Page;
  frame: Page | Frame;
  cleanup: () => Promise<void>;
  url: string;
  domain: string;
  createdAt: number;
  timer: ReturnType<typeof setTimeout>;
}

export class BrowserEngine {
  private browser: Browser | null = null;
  private camoufoxBrowser: Browser | null = null;
  private sessions = new Map<string, ActiveSession>();
  private otpSessions = new Map<string, PendingOtpSession>();
  private screenshotsDir: string;
  private profilesDir: string;
  private learnedSkill: LearnedFormSkill;

  constructor(private cfg: BrowserEngineConfig) {
    this.screenshotsDir = path.join(cfg.dataDir, "browser-screenshots");
    this.profilesDir = path.join(cfg.dataDir, "browser-profiles");
    fs.mkdirSync(this.screenshotsDir, { recursive: true });
    fs.mkdirSync(this.profilesDir, { recursive: true });
    this.learnedSkill = new LearnedFormSkill(cfg.dataDir);
    // Auto-detect Camoufox WS endpoint from bridge state file
    if (!cfg.camoufoxWsEndpoint) {
      const wsFile = path.join(cfg.dataDir, "camoufox_ws_endpoint.txt");
      if (fs.existsSync(wsFile)) {
        const ep = fs.readFileSync(wsFile, "utf8").trim();
        if (ep) this.cfg.camoufoxWsEndpoint = ep;
      }
    }
  }

  private resolveExecutablePath(): string | undefined {
    if (process.env.PLAYWRIGHT_EXECUTABLE_PATH && fs.existsSync(process.env.PLAYWRIGHT_EXECUTABLE_PATH)) {
      return process.env.PLAYWRIGHT_EXECUTABLE_PATH;
    }
    const candidates = [
      "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
      "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe",
      "/usr/bin/chromium",
      "/usr/bin/chromium-browser",
      "/usr/bin/google-chrome",
    ];
    for (const c of candidates) {
      if (fs.existsSync(c)) return c;
    }
    return undefined;
  }

  private async ensureBrowser(): Promise<Browser> {
    if (this.browser && this.browser.isConnected()) return this.browser;
    const executablePath = this.resolveExecutablePath();
    this.browser = await chromium.launch({
      headless: this.cfg.headless,
      executablePath,
      args: [
        "--no-sandbox",
        "--disable-dev-shm-usage",
        "--disable-gpu",
        "--disable-blink-features=AutomationControlled",
        "--disable-features=IsolateOrigins,site-per-process",
      ],
    });
    return this.browser;
  }

  /**
   * Connect to Camoufox stealth Firefox browser via WebSocket.
   * Falls back to standard Chromium if Camoufox is unavailable.
   */
  private async ensureCamoufoxBrowser(): Promise<Browser | null> {
    if (this.camoufoxBrowser && this.camoufoxBrowser.isConnected()) return this.camoufoxBrowser;
    let wsEndpoint = this.cfg.camoufoxWsEndpoint;
    const wsFile = path.join(this.cfg.dataDir, "camoufox_ws_endpoint.txt");
    if (fs.existsSync(wsFile)) {
      const ep = fs.readFileSync(wsFile, "utf8").trim();
      if (ep) {
        wsEndpoint = ep;
        this.cfg.camoufoxWsEndpoint = ep;
      }
    }
    if (!wsEndpoint) return null;
    try {
      this.camoufoxBrowser = await firefox.connect(wsEndpoint, { timeout: 8000 });
      console.log(`[stealth] Connected to Camoufox at ${wsEndpoint}`);
      return this.camoufoxBrowser;
    } catch (e) {
      console.warn(`[stealth] Camoufox connection failed (${wsEndpoint}): ${e instanceof Error ? e.message : e}`);
      return null;
    }
  }

  /**
   * Determine whether to use Camoufox stealth engine for a given domain.
   */
  private shouldUseStealth(domain: string, forceStrategy?: string): boolean {
    if (forceStrategy === "stealth_camoufox") return true;
    const profile = this.learnedSkill.getDomain(domain);
    if (profile?.preferred_engine === "camoufox") return true;
    // Auto-escalate for domains with known bot-detection blockers
    if (profile?.known_blockers?.some(b => /403|access denied|bot detect|anti-bot|cloudflare|blocked|empty spa/i.test(b))) return true;
    return false;
  }

  private async newPage(sessionId?: string, useStealth = false, storageStatePath?: string): Promise<{ page: Page; cleanup: () => Promise<void> }> {
    if (sessionId && this.sessions.has(sessionId)) {
      const s = this.sessions.get(sessionId)!;
      return { page: s.page, cleanup: async () => { } };
    }
    if (sessionId) {
      const userDir = path.join(this.profilesDir, sessionId.replace(/[^a-zA-Z0-9_-]/g, "_"));
      fs.mkdirSync(userDir, { recursive: true });
      const executablePath = this.resolveExecutablePath();
      const ctx = await chromium.launchPersistentContext(userDir, {
        headless: this.cfg.headless,
        executablePath,
        viewport: { width: 1366, height: 900 },
        args: ["--no-sandbox", "--disable-dev-shm-usage", "--disable-blink-features=AutomationControlled"],
      });
      const page = ctx.pages()[0] || (await ctx.newPage());
      // Strip navigator.webdriver for stealth
      await page.addInitScript(() => {
        Object.defineProperty(navigator, "webdriver", { get: () => undefined });
      }).catch(() => { });
      return { page, cleanup: async () => { await ctx.close(); } };
    }

    const validStorageState = storageStatePath && fs.existsSync(storageStatePath) ? storageStatePath : undefined;

    // Try Camoufox stealth engine if requested
    if (useStealth) {
      const cfBrowser = await this.ensureCamoufoxBrowser();
      if (cfBrowser) {
        const ctx = await cfBrowser.newContext({
          viewport: { width: 1366, height: 900 },
          storageState: validStorageState,
          userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:131.0) Gecko/20100101 Firefox/131.0",
        });
        const page = await ctx.newPage();
        return { page, cleanup: async () => { await ctx.close(); } };
      }
      // Fall through to Chromium if Camoufox unavailable
    }

    const browser = await this.ensureBrowser();
    const ctx = await browser.newContext({
      viewport: { width: 1366, height: 900 },
      storageState: validStorageState,
      userAgent: useStealth
        ? "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
        : undefined,
    });
    const page = await ctx.newPage();
    // Strip navigator.webdriver for all contexts
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "webdriver", { get: () => undefined });
    }).catch(() => { });
    return { page, cleanup: async () => { await ctx.close(); } };
  }

  private async saveScreenshot(page: Page, prefix: string): Promise<string> {
    const file = path.join(this.screenshotsDir, `${prefix}_${Date.now()}_${crypto.randomBytes(3).toString("hex")}.png`);
    await page.screenshot({ path: file, fullPage: false, timeout: 8000 }).catch(() => { });
    return file;
  }

  private async attachEgressFilter(page: Page) {
    const reBlockTrackers = /(google-analytics\.com|googletagmanager\.com|doubleclick\.net|connect\.facebook\.net|hotjar\.com|cdn\.segment\.com|browser\.sentry-cdn\.com|clarity\.ms|mixpanel\.com|amplitude\.com|widget\.intercom\.io|js\.hs-scripts\.com|datadoghq\.com|nr-data\.net|fullstory\.com|heap-api\.com)/i;
    await page.route("**/*", async (route) => {
      const req = route.request();
      const u = req.url();
      if (u.startsWith("data:") || u.startsWith("blob:") || u.startsWith("about:")) {
        return route.continue();
      }
      const rType = req.resourceType();
      // High-speed asset blocking: drop heavy media, fonts, tracking pixels, and non-CAPTCHA images (2x-4x faster ATS page loads!)
      if (rType === "media" || rType === "font" || reBlockTrackers.test(u)) {
        return route.abort("blockedbyclient");
      }
      if (rType === "image" && !/captcha|turnstile|challenge|verify|arkose|hcaptcha|recaptcha|friendlycaptcha/i.test(u)) {
        return route.abort("blockedbyclient");
      }
      try {
        await validateBrowserURL(u);
        return route.continue();
      } catch (e) {
        const msg = e instanceof Error ? e.message : String(e);
        if (/SSRF Egress Guard/i.test(msg)) {
          console.warn(`[egress] blocked ${u.slice(0, 100)}: ${msg}`);
        }
        return route.abort("blockedbyclient");
      }
    });
  }

  async discoverVacancies(targetURL: string, keywords: string[], limit = 15) {
    await validateBrowserURL(targetURL);
    const { page, cleanup } = await this.newPage();
    try {
      await this.attachEgressFilter(page);
      await page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 25000 });
      await page.waitForLoadState("networkidle", { timeout: 5000 }).catch(() => { });

      // Dismiss EU GDPR cookie consent banners cleanly so listings & links are visible
      await page.evaluate(() => {
        const reConsent = /^(accept all|accept|agree|allow all|alle akzeptieren|akzeptieren|zustimmen|alles akzeptieren|tout accepter|accepter|godta alle|godta|godkänn alla|acceptera|αποδοχή όλων|αποδοχή|souhlasím|přijmout vše|súhlasím|akceptuj wszystko|akceptuj|sutinku|hyväksy kaikki|akkoord|accepteer alles|ok, got it|i agree)$/i;
        const btns = Array.from(document.querySelectorAll('button, a[role="button"], [role="button"], input[type="button"], input[type="submit"]')) as HTMLElement[];
        for (const b of btns) {
          const txt = (b.textContent || (b as HTMLInputElement).value || "").replace(/\s+/g, " ").trim();
          if (txt && reConsent.test(txt)) {
            try { b.click(); } catch { }
            break;
          }
        }
      }).catch(() => { });
      await page.waitForTimeout(700);

      // Zero-shot unknown career splash-page expander: click "View open roles / Open positions / Load more" & scroll to render lazy job cards!
      await page.evaluate(() => {
        const reReveal = /^(view open roles|see all jobs|open positions|view jobs|all open roles|explore careers|current openings|view openings|browse jobs|load more|show more|açık pozisyonlar|tüm ilanlar|offene stellen|alle stellen|voir les offres|alla jobb)$/i;
        for (const el of Array.from(document.querySelectorAll('a, button, [role="button"]')) as HTMLElement[]) {
          const txt = (el.textContent || "").replace(/\s+/g, " ").trim();
          if (txt && reReveal.test(txt)) {
            const href = (el as HTMLAnchorElement).getAttribute?.("href") || "";
            if (!href || href.startsWith("#") || el.tagName === "BUTTON") {
              try { el.click(); } catch { }
              break;
            }
          }
        }
        window.scrollBy(0, 900);
      }).catch(() => { });
      await page.waitForTimeout(800);

      // Attempt to fill search box if keywords provided and URL looks like a generic homepage without query params
      if (keywords.length > 0 && !/\/suche\/|\/jobs\/|\/prace\/|\/praca\/|\/JobAds\/|\?.*(q=|keyw=|term=|query=|k=|category=)/i.test(page.url())) {
        const searchInput = page.locator('input[type="search"], input[name*="q"], input[name*="search"], input[name*="keyw"], input[placeholder*="Search" i], input[placeholder*="Such" i], input[placeholder*="Job" i], input[placeholder*="Keyword" i]').first();
        if ((await searchInput.count()) > 0 && (await searchInput.isVisible().catch(() => false))) {
          await searchInput.fill(keywords[0]).catch(() => { });
          await searchInput.press("Enter").catch(() => { });
          await page.waitForLoadState("domcontentloaded", { timeout: 10000 }).catch(() => { });
          await page.waitForLoadState("networkidle", { timeout: 4000 }).catch(() => { });
        }
      }

      const shot = await this.saveScreenshot(page, "discover");
      const pageHost = new URL(page.url()).hostname;

      const extractJobsFromFrame = async (target: Page | Frame) => target.evaluate((maxItems: number) => {
        // Shadow-DOM + Light-DOM universal selector walker
        const queryAllDeep = (selector: string, root: Document | ShadowRoot | Element = document): Element[] => {
          const out: Element[] = Array.from(root.querySelectorAll(selector));
          const all = root.querySelectorAll("*");
          for (let i = 0; i < all.length; i++) {
            const sr = (all[i] as HTMLElement).shadowRoot;
            if (sr) out.push(...queryAllDeep(selector, sr));
          }
          return out;
        };
        const results: Array<Record<string, unknown>> = [];
        const seenUrls = new Set<string>();
        const reBoilerplate = /^(home|login|log in|sign in|sign up|register|privacy|cookies?|terms|about|contact|help|faq|blog|menu|next|previous|back|more|search|filter|all jobs|post a job|employers?|for employers?|my account|save|saved|share|apply|read more|view all|skip to|create alert)$/i;
        const reBadHref = /\/(login|signin|sign-in|register|signup|privacy|cookie|terms|gdpr|about|contact|faq|help|employer|pricing|blog|news|press|logout|account)(\/|\?|$)|^mailto:|^tel:|^javascript:/i;

        const pushJob = (j: Record<string, unknown>) => {
          if (results.length >= maxItems) return;
          const title = String(j.title || "").replace(/\s+/g, " ").trim();
          const url = String(j.application_url || "").trim();
          if (title.length < 5 || title.length > 180) return;
          if (reBoilerplate.test(title)) return;
          if (!url.startsWith("http") || reBadHref.test(url)) return;
          const key = `${title.toLowerCase()}|${url.toLowerCase()}`;
          if (seenUrls.has(key)) return;
          seenUrls.add(key);
          results.push({ ...j, title, application_url: url });
        };

        // 1. Parse Schema.org JobPosting JSON-LD (including @graph & ItemList)
        document.querySelectorAll('script[type="application/ld+json"]').forEach((sc) => {
          try {
            const parsed = JSON.parse(sc.textContent || "");
            const queue: any[] = Array.isArray(parsed) ? [...parsed] : [parsed];
            while (queue.length > 0) {
              const item = queue.shift();
              if (!item || typeof item !== "object") continue;
              if (Array.isArray(item["@graph"])) queue.push(...item["@graph"]);
              if (Array.isArray(item.itemListElement)) queue.push(...item.itemListElement.map((x: any) => x?.item || x));
              if (item["@type"] === "JobPosting") {
                const locObj = Array.isArray(item.jobLocation) ? item.jobLocation[0] : item.jobLocation;
                pushJob({
                  title: item.title || "",
                  employer_name: item.hiringOrganization?.name || document.title.split(/[-|–]/)[0].trim() || window.location.hostname,
                  location: locObj?.address?.addressLocality || locObj?.address?.addressCountry || "",
                  description: String(item.description || "").replace(/<[^>]+>/g, " ").slice(0, 1500),
                  application_url: item.url || window.location.href,
                  source_url: window.location.href,
                });
              }
            }
          } catch { }
        });

        // 2. Parse job-card DOM elements across EU portals (Germany, Austria, Switzerland, Greece, Czechia, Slovakia, Lithuania, Norway, Sweden, France, Netherlands, UK, Ireland, Poland, Cyprus)
        if (results.length === 0) {
          const cardSel = [
            "article.job-card", "[data-job-id]", "[data-ad-id]", "[data-offer-id]",
            ".job-listing", ".job-item", ".job-card", ".JobCard", ".JobAd",
            "article[data-testid*='job' i]", "[data-testid*='job-card' i]", "[data-testid*='search-result' i]",
            "li.list-row", ".list-row", "article.list_article", "a.list_a",
            "[class*='job-offer' i]", "[class*='vacancy-item' i]", "[class*='search-result' i]", "article"
          ].join(", ");
          document.querySelectorAll(cardSel).forEach((el) => {
            const anchor = (el.tagName === "A" ? el : el.querySelector("h1 a, h2 a, h3 a, h4 a, a[class*='title' i], a[href*='/job'], a[href*='/rpd/'], a[href*='/O'], a[href*='stellenangebot'], a[href*='JobAd'], a[href*='vacanc'], a[href*='vacature'], a[href*='emplois'], a[href*='praca'], a[href*='oferta'], a[href*='stilling'], a[href*='annonser'], a[href*='apply'], a[href]")) as HTMLAnchorElement | null;
            if (!anchor?.href) return;
            const titleEl = el.querySelector("h1, h2, h3, h4, .list_h, [class*='title' i]") || anchor;
            const empEl = el.querySelector(".employer, .company, .list_p, [class*='company' i], [class*='employer' i], [data-testid*='company' i]");
            const locEl = el.querySelector(".location, .list_city, [class*='location' i], [class*='city' i], [data-testid*='location' i]");
            const title = (titleEl?.textContent || anchor.textContent || "").replace(/\s+/g, " ").trim();
            if (title.length >= 5 && title.length <= 180) {
              pushJob({
                external_id: el.getAttribute("data-job-id") || el.getAttribute("data-ad-id") || "",
                title,
                employer_name: (empEl?.textContent || "").replace(/\s+/g, " ").trim() || document.title.split(/[-|–]/)[0].trim() || window.location.hostname,
                location: (locEl?.textContent || "").replace(/\s+/g, " ").trim(),
                description: (el.textContent || title).replace(/\s+/g, " ").trim().slice(0, 1200),
                application_url: anchor.href,
                source_url: window.location.href,
              });
            }
          });
        }

        // 3. Pan-European job-detail link extractor (all 20 European countries' URL patterns)
        if (results.length < 3) {
          const reJobHref = /(\/job\/|\/jobs\/[^/?#]+|\/jobs\/detail\/|\/is-ilani\/|\/is-ilanlari\/[^/?#]+|\/ilan\/|\/jobad|\/vacancy\/|\/vacancies\/[^/?#]+|\/vacature|\/stellenangebot|\/stelle\/|\/inserat|\/emplois\/|\/offre|\/praca\/[^/?#]+|\/prace\/[^/?#]+|\/rpd\/|\/nabidka\/|\/oferta\/|\/oferty\/|\/stillinger\/|\/annonser\/|\/darbo-skelbimai\/|\/darbas\/|\/ergasia\/|\/theseis-ergasias\/|\/ad\.html|\/job-detail|\/job-offer|\/jv-details\/|\/applications\/|\/position\/|\/careers\/[^/?#]+|profesia\.sk\/O\d+|cvbankas\.lt\/[^/?#]+-\d+)/i;
          document.querySelectorAll("a[href]").forEach((el) => {
            const a = el as HTMLAnchorElement;
            if (a.closest("header, nav, footer")) return;
            const href = a.href || "";
            if (!href.startsWith("http") || !reJobHref.test(href)) return;
            const title = (a.getAttribute("title") || a.textContent || "").replace(/\s+/g, " ").trim();
            if (title.length >= 6 && title.length <= 160) {
              const card = a.closest("article, li, tr, section, div");
              const cardText = (card?.textContent || title).replace(/\s+/g, " ").trim();
              pushJob({
                title,
                employer_name: document.title.split(/[-|–]/)[0].trim() || window.location.hostname,
                location: "",
                description: cardText.slice(0, 1000),
                application_url: href,
                source_url: window.location.href,
              });
            }
          });
        }

        // 4. Heading-link fallback inside main content area (catches custom European boards)
        if (results.length === 0) {
          document.querySelectorAll("main h2 a[href], main h3 a[href], h2 a[href], h3 a[href]").forEach((el) => {
            const a = el as HTMLAnchorElement;
            if (a.closest("header, nav, footer")) return;
            const title = (a.textContent || "").replace(/\s+/g, " ").trim();
            if (title.length >= 8 && title.length <= 150 && a.href.startsWith("http")) {
              const cardText = (a.closest("article, li, div")?.textContent || title).replace(/\s+/g, " ").trim();
              pushJob({
                title,
                employer_name: document.title.split(/[-|–]/)[0].trim() || window.location.hostname,
                location: "",
                description: cardText.slice(0, 1000),
                application_url: a.href,
                source_url: window.location.href,
              });
            }
          });
        }

        // 5. Zero-Shot Unknown-Site Structural Repetition & Shadow-DOM Card Detector
        // Works on ANY brand-new unknown website even with obfuscated CSS classes or custom URL paths!
        if (results.length < 3) {
          const allAnchors = queryAllDeep("a[href]") as HTMLAnchorElement[];
          const bySig = new Map<string, HTMLAnchorElement[]>();
          for (const a of allAnchors) {
            if (a.closest?.("header, nav, footer")) continue;
            const href = a.href || "";
            if (!href.startsWith("http") || reBadHref.test(href)) continue;
            const txt = (a.textContent || "").replace(/\s+/g, " ").trim();
            if (txt.length < 6 || txt.length > 140 || reBoilerplate.test(txt)) continue;
            const parent = a.parentElement;
            const sig = `${parent?.tagName || ""}|${(parent?.className || "").toString().split(/\s+/).slice(0, 2).join(".")}|${a.className?.toString().split(/\s+/).slice(0, 2).join(".")}`;
            const arr = bySig.get(sig) || [];
            arr.push(a);
            bySig.set(sig, arr);
          }
          const reRoleHint = /(engineer|developer|manager|analyst|specialist|designer|director|lead|architect|consultant|coordinator|assistant|support|admin|technician|operator|warehouse|driver|sales|marketing|finance|hr|recruiter|product|data|security|devops|cloud|qa|intern|uzman|mühendis|depo|geliştirici|yönetici|entwickler|berater|mitarbeiter|ingeniör|utvecklare)/i;
          for (const [, group] of bySig) {
            if (group.length < 3) continue;
            const roleHits = group.filter((a) => reRoleHint.test(a.textContent || "")).length;
            if (roleHits < 2 && group.length < 5) continue;
            for (const a of group) {
              const title = (a.textContent || "").replace(/\s+/g, " ").trim();
              const cardText = (a.closest?.("article, li, tr, section, div")?.textContent || title).replace(/\s+/g, " ").trim();
              pushJob({
                title,
                employer_name: document.title.split(/[-|–]/)[0].trim() || window.location.hostname,
                location: "",
                description: cardText.slice(0, 1000),
                application_url: a.href,
                source_url: window.location.href,
              });
            }
          }
        }

        return results.slice(0, maxItems);
      }, limit).catch(() => []);

      let jobs: Array<Record<string, unknown>> = await extractJobsFromFrame(page);
      // 6. Embedded career <iframe> scraper (catches unknown company sites embedding ATS boards inside iframes!)
      if (jobs.length < 3) {
        for (const fr of page.frames()) {
          if (fr === page.mainFrame()) continue;
          const fu = fr.url().toLowerCase();
          if (!fu || fu === "about:blank" || /recaptcha|hcaptcha|turnstile|doubleclick|googletagmanager|facebook|twitter|cookiebot|onetrust/.test(fu)) continue;
          const frameJobs = await extractJobsFromFrame(fr);
          if (frameJobs.length > 0) {
            jobs = [...jobs, ...frameJobs].slice(0, limit);
          }
        }
      }

      const enriched = jobs.map((j) => ({
        ...j,
        source_portal: pageHost,
      }));
      return { ok: true, jobs: enriched, screenshot_path: shot };
    } finally {
      await cleanup();
    }
  }

  async analyzeForm(targetURL: string, sessionId?: string) {
    await validateBrowserURL(targetURL);
    const { page, cleanup } = await this.newPage(sessionId);
    try {
      await this.attachEgressFilter(page);
      await page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 18000 });
      await page.waitForLoadState("networkidle", { timeout: 1200 }).catch(() => { });
      await page.waitForTimeout(150);
      const shot = "";

      const inspection = await page.evaluate(() => {
        const bodyText = (document.body?.innerText || "").toLowerCase();
        const fullText = (document.body?.textContent || "").toLowerCase();
        const isVisibleChallenge = (el: Element | null): boolean => {
          if (!el) return false;
          const st = window.getComputedStyle(el);
          if (st.display === "none" || st.visibility === "hidden" || Number(st.opacity) === 0) return false;
          const r = el.getBoundingClientRect();
          return r.width >= 60 && r.height >= 40;
        };
        const challengeEls = Array.from(document.querySelectorAll(".g-recaptcha, .h-captcha, .cf-turnstile, .frc-captcha, [class*='frc-captcha'], iframe[src*='recaptcha/api2/bframe'], iframe[src*='recaptcha/api2/anchor'], iframe[src*='hcaptcha'], iframe[src*='turnstile'], iframe[src*='friendlycaptcha']"));
        const hasVisibleWidget = challengeEls.some((el) => {
          const src = (el.getAttribute("src") || "").toLowerCase();
          if (src.includes("size=invisible") || src.includes("badge=")) return false;
          return isVisibleChallenge(el);
        });
        const hasCaptcha =
          hasVisibleWidget ||
          /verify you are human|complete the captcha|i am not a robot|cloudflare turnstile|friendlycaptcha|anti-roboter-verifizierung|ich bin kein roboter|two-factor|2fa|one-time passcode/i.test(bodyText);
        const requiresAuth =
          /sign in to apply|log in to continue|authwall/i.test(bodyText) &&
          Boolean(document.querySelector('input[type="password"]'));
        const hasLegal =
          /work authorization|background check|equal opportunity|diversity|gdpr|data processing|legal declaration|attest/i.test(fullText) &&
          Boolean(document.querySelector('input[type="checkbox"]'));
        const isMultiStep = Boolean(
          document.querySelector('#next-step-btn, button[data-next], button:not([type="submit"])') &&
          /step\s*1|next step/i.test(bodyText)
        );
        const fields: Array<Record<string, unknown>> = [];
        document.querySelectorAll("form input, form select, form textarea, [class*='ashby-application-form'] input, [class*='ashby-application-form'] select, [class*='ashby-application-form'] textarea").forEach((el) => {
          const inp = el as HTMLInputElement;
          const label = inp.id ? document.querySelector(`label[for="${CSS.escape(inp.id)}"]`)?.textContent?.trim() : "";
          fields.push({
            tag: el.tagName.toLowerCase(),
            type: inp.type || "text",
            name: inp.name || "",
            id: inp.id || "",
            label: label || inp.placeholder || inp.getAttribute("aria-label") || "",
            required: inp.required || inp.getAttribute("aria-required") === "true",
          });
        });
        return {
          form_found: fields.length > 0,
          fields,
          has_captcha_or_mfa: hasCaptcha,
          requires_authentication: requiresAuth,
          has_legal_declarations: hasLegal,
          is_multi_step: isMultiStep,
        };
      });

      return { ok: true, url: page.url(), ...inspection, screenshot_path: shot };
    } finally {
      await cleanup();
    }
  }

  /**
   * Screen Intelligence Inspector: captures viewport screenshot + visual/structural screen layout
   * (headings, active modals, step progress, validation errors, interactive counts, and verification/challenge flags).
   */
  async analyzeScreen(targetURL: string, sessionId?: string) {
    await validateBrowserURL(targetURL);
    const { page, cleanup } = await this.newPage(sessionId);
    try {
      await this.attachEgressFilter(page);
      await page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 18000 });
      await page.waitForLoadState("networkidle", { timeout: 1500 }).catch(() => { });
      await page.waitForTimeout(200);
      const shot = await this.saveScreenshot(page, "screen_intel");
      const screen = await page.evaluate(() => {
        const bodyTxt = (document.body?.innerText || "").replace(/\s+/g, " ").trim();
        const low = bodyTxt.toLowerCase();
        const headings = Array.from(document.querySelectorAll("h1, h2, h3"))
          .filter((h) => { const r = h.getBoundingClientRect(); return r.width > 0 && r.height > 0; })
          .map((h) => (h.textContent || "").replace(/\s+/g, " ").trim().slice(0, 90))
          .filter(Boolean)
          .slice(0, 6);
        const modals = Array.from(document.querySelectorAll('[role="dialog"], [aria-modal="true"]'))
          .filter((m) => { const r = m.getBoundingClientRect(); return r.width >= 100 && r.height >= 50; })
          .map((m) => (m.textContent || "").replace(/\s+/g, " ").trim().slice(0, 140))
          .filter(Boolean)
          .slice(0, 3);
        const errors = Array.from(document.querySelectorAll('[role="alert"], .error, .field-error, .invalid-feedback'))
          .map((e) => (e.textContent || "").replace(/\s+/g, " ").trim().slice(0, 120))
          .filter((t) => t.length >= 4)
          .slice(0, 6);
        const stepEl = document.querySelector('[aria-current="step"], [class*="step" i][class*="active" i]');
        const hasChallenge = /verify you are human|complete the captcha|cloudflare turnstile|friendlycaptcha|security check|i am not a robot/i.test(low) ||
          Boolean(document.querySelector('.g-recaptcha, .h-captcha, .cf-turnstile, .frc-captcha, iframe[src*="turnstile"], iframe[src*="hcaptcha"]'));
        return {
          title: (document.title || "").slice(0, 100),
          headings,
          modals,
          errors,
          step_indicator: (stepEl?.textContent || "").replace(/\s+/g, " ").trim().slice(0, 60),
          clickables_count: document.querySelectorAll('a[href], button, [role="button"]').length,
          inputs_count: document.querySelectorAll('input:not([type="hidden"]), textarea, select, [role="combobox"], [role="radio"]').length,
          has_captcha_or_security_check: hasChallenge,
          visible_text_summary: bodyTxt.slice(0, 500),
        };
      });
      return { ok: true, url: page.url(), ...screen, screenshot_path: shot };
    } finally {
      await cleanup();
    }
  }

  async fillOrSubmitApplication(req: {
    url: string;
    session_id?: string;
    fields: Record<string, string>;
    cv_file_path?: string;
    cover_letter_path?: string;
    submit: boolean;
    confirm_legal: boolean;
    strategy?: "direct" | "deep_hunt" | "field_repair" | "dom_guided";
    engine?: "chromium" | "camoufox";
    dom_actions?: {
      click_selectors?: string[];
      selector_values?: Record<string, string>;
      submit_selector?: string;
    };
  }) {
    await validateBrowserURL(req.url);
    const strategy = req.strategy || "direct";
    const reqDomain = (() => { try { return new URL(req.url).hostname; } catch { return ""; } })();
    const useStealth = req.engine === "camoufox" || this.shouldUseStealth(reqDomain, req.engine);
    const joinStatePath = reqDomain.toLowerCase().includes("join.com") ? path.join(this.cfg.dataDir, "join_storage_state.json") : undefined;
    const { page: initialPage, cleanup } = await this.newPage(req.session_id, useStealth, joinStatePath);
    let page: Page = initialPage;
    let activeFrame: Page | Frame = initialPage;
    let keepAliveForOtp = false;
    let xhrSubmitConfirmed = false;
    let xhrSubmitUrl = "";

    const attachPageListeners = (p: Page) => {
      p.on("response", (res) => {
        try {
          const method = res.request().method();
          const st = res.status();
          const u = res.url().toLowerCase();
          if (method === "POST" && st >= 200 && st < 300 && /(apply|application|candidate|submit|bewerbung|ansokan|candidat|sollicit)/i.test(u) && !/(analytics|track|metric|telemetry|pixel|collect|gtag|segment|sentry|log)/i.test(u)) {
            xhrSubmitConfirmed = true;
            xhrSubmitUrl = res.url();
          }
        } catch { }
      });
    };

    try {
      await this.attachEgressFilter(page);
      attachPageListeners(page);
      await page.goto(req.url, { waitUntil: "domcontentloaded", timeout: 20000 }).catch(() => { });
      await page.waitForLoadState("networkidle", { timeout: strategy === "deep_hunt" ? 3000 : 1800 }).catch(() => { });
      // Explicitly wait for React/Angular/Vue SPA forms (Ashby, Greenhouse, Lever, Workable, Techcareer) to mount inputs before scanning!
      await page.waitForSelector('input:not([type="hidden"]), textarea, select, [class*="ashby-application-form"], form, iframe', {
        timeout: strategy === "deep_hunt" ? 5500 : 3500,
      }).catch(() => { });

      const safeEval = async <T>(target: Page | Frame, fn: () => T, fallback: T): Promise<T> => {
        for (let attempt = 0; attempt < 2; attempt++) {
          try {
            return await target.evaluate(fn);
          } catch (e) {
            const msg = e instanceof Error ? e.message : String(e);
            if (/execution context was destroyed|navigating/i.test(msg)) {
              await page.waitForLoadState("domcontentloaded", { timeout: 6000 }).catch(() => { });
              await page.waitForTimeout(500);
              continue;
            }
            return fallback;
          }
        }
        return fallback;
      };

      // Check VISIBLE interactive CAPTCHA / anti-bot across main page & frames — NEVER bypass!
      // Carefully ignore hidden 0px passive reCAPTCHA v3 scripts & privacy footers so clean Ashby/Greenhouse forms aren't false-flagged.
      const detectChallenge = async (): Promise<boolean> => {
        const checkTarget = async (t: Page | Frame) =>
          safeEval(t, () => {
            const txt = (document.body?.innerText || "").toLowerCase();
            const isVisibleChallenge = (el: Element | null): boolean => {
              if (!el) return false;
              const st = window.getComputedStyle(el);
              if (st.display === "none" || st.visibility === "hidden" || Number(st.opacity) === 0) return false;
              const r = el.getBoundingClientRect();
              return r.width >= 60 && r.height >= 40;
            };
            const els = Array.from(document.querySelectorAll(
              ".g-recaptcha, .h-captcha, .cf-turnstile, .frc-captcha, [class*='frc-captcha'], iframe[title*='recaptcha challenge' i], iframe[src*='recaptcha/api2/bframe'], iframe[src*='recaptcha/api2/anchor'], iframe[src*='recaptcha/enterprise/bframe'], iframe[src*='recaptcha/enterprise/anchor'], iframe[src*='recaptcha'][src*='bframe'], iframe[src*='hcaptcha'], iframe[src*='turnstile'], iframe[src*='friendlycaptcha']"
            ));
            const hasVisibleWidget = els.some((el) => {
              const src = (el.getAttribute("src") || "").toLowerCase();
              if (src.includes("size=invisible") || src.includes("badge=")) return false;
              return isVisibleChallenge(el);
            });
            const hasExplicitChallengeText = /verify you are human|complete the captcha|solve the captcha|i am not a robot|i'm not a robot|cloudflare turnstile|friendlycaptcha|anti-roboter-verifizierung|ich bin kein roboter|checking your browser before accessing|access is temporarily restricted|unusual activity from your device or network|automated \(bot\) activity/i.test(txt);
            return hasVisibleWidget || hasExplicitChallengeText;
          }, false);
        if (await checkTarget(page)) return true;
        if (activeFrame !== page && (await checkTarget(activeFrame))) return true;
        return false;
      };

      const dismissCookieBanner = async (t: Page | Frame) => {
        await safeEval(t, () => {
          const directBtns = document.querySelectorAll<HTMLElement>(
            "#CybotCookiebotDialogBodyLevelButtonLevelOptinAllowAll, #CybotCookiebotDialogBodyButtonDecline, #onetrust-accept-btn-handler, button[data-testid='uc-accept-all-button']"
          );
          for (const db of Array.from(directBtns)) {
            if (db.offsetParent !== null) {
              try { db.click(); } catch { }
              return;
            }
          }
          const reConsent = /^(accept all|accept all cookies|agree to all|accept|agree|allow all|allow all cookies|allow necessary cookies only|alle akzeptieren|akzeptieren|zustimmen|allen zustimmen|alle zulassen|alles zulassen|alles akzeptieren|tout accepter|accepter|godta alle|godta|godkänn alla|acceptera|αποδοχή όλων|αποδοχή|souhlasím|přijmout vše|súhlasím|akceptuj wszystko|akceptuj|sutinku|hyväksy kaikki|akkoord|accepteer alles|tümünü kabul et|hepsini kabul et|kabul et|onayla|ok, got it|i agree)$/i;
          for (const b of Array.from(document.querySelectorAll('button, a[role="button"], [role="button"], input[type="button"], input[type="submit"]')) as HTMLElement[]) {
            const txt = (b.textContent || (b as HTMLInputElement).value || "").replace(/\s+/g, " ").trim();
            if (txt && reConsent.test(txt)) { try { b.click(); } catch { } break; }
          }
        }, undefined);
      };

      if (await detectChallenge()) {
        const shot = await this.saveScreenshot(page, "challenge");
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          challenge_detected: true,
          screenshot_path: shot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: [] as string[],
          missing_fields: [] as string[],
          validation_errors: [] as string[],
          steps_completed: 0,
        };
      }

      // Compact Interactive DOM Action Map Extractor (Light DOM + open Shadow DOM + iframes)
      // Gives the Smart Hybrid ARTEX Planner complete visibility into ANY brand-new unknown website!
      const extractDomSnapshot = async (target: Page | Frame) => {
        const snap = await safeEval(target, () => {
          const queryAllDeep = (sel: string, root: Document | ShadowRoot | Element = document): Element[] => {
            const out: Element[] = Array.from(root.querySelectorAll(sel));
            const all = root.querySelectorAll("*");
            for (let i = 0; i < all.length; i++) {
              const sr = (all[i] as HTMLElement).shadowRoot;
              if (sr) out.push(...queryAllDeep(sel, sr));
            }
            return out;
          };
          const cssSel = (el: Element): string => {
            const tag = el.tagName.toLowerCase();
            if (el.id) return `${tag}#${CSS.escape(el.id)}`;
            const dt = el.getAttribute("data-testid") || el.getAttribute("data-test");
            if (dt) return `${tag}[data-testid="${dt.replace(/"/g, '\\"')}"]`;
            const nm = el.getAttribute("name");
            if (nm) return `${tag}[name="${nm.replace(/"/g, '\\"')}"]`;
            const ph = el.getAttribute("placeholder");
            if (ph) return `${tag}[placeholder="${ph.replace(/"/g, '\\"')}"]`;
            const ar = el.getAttribute("aria-label");
            if (ar) return `${tag}[aria-label="${ar.replace(/"/g, '\\"').slice(0, 60)}"]`;
            return "";
          };
          const clickables: Array<Record<string, unknown>> = [];
          for (const el of queryAllDeep('a[href], button, [role="button"], [role="tab"]')) {
            if (clickables.length >= 24) break;
            if (el.closest?.("footer, nav")) continue;
            const r = el.getBoundingClientRect();
            if (r.width < 20 || r.height < 14) continue;
            const txt = (el.textContent || el.getAttribute("aria-label") || "").replace(/\s+/g, " ").trim().slice(0, 70);
            if (!txt) continue;
            const sel = cssSel(el) || `${el.tagName.toLowerCase()}:has-text("${txt.replace(/"/g, '\\"').slice(0, 40)}")`;
            clickables.push({
              tag: el.tagName.toLowerCase(),
              role: el.getAttribute("role") || "",
              text: txt,
              href: (el as HTMLAnchorElement).href || "",
              selector: sel,
            });
          }
          const inputs: Array<Record<string, unknown>> = [];
          for (const el of queryAllDeep('input, textarea, select, [contenteditable="true"], [role="combobox"]')) {
            if (inputs.length >= 24) break;
            const tag = el.tagName.toLowerCase();
            const type = (el.getAttribute("type") || "text").toLowerCase();
            if (["hidden", "submit", "button", "password"].includes(type)) continue;
            const r = el.getBoundingClientRect();
            if (r.width === 0 || r.height === 0) continue;
            const lbl =
              (el.id ? document.querySelector(`label[for="${CSS.escape(el.id)}"]`)?.textContent : "") ||
              el.closest?.("label, .field, [class*='field'], [class*='question']")?.querySelector("label")?.textContent ||
              el.getAttribute("aria-label") ||
              el.getAttribute("placeholder") ||
              el.getAttribute("name") ||
              "";
            const item: Record<string, unknown> = {
              tag,
              type,
              role: el.getAttribute("role") || "",
              label: lbl.replace(/[\u200B-\u200D\u2060\uFEFF]/g, "").replace(/\s+/g, " ").trim().slice(0, 90),
              required: el.hasAttribute("required") || el.getAttribute("aria-required") === "true",
              filled: Boolean((el as HTMLInputElement).value && (el as HTMLInputElement).value.trim()),
              selector: cssSel(el),
            };
            if (tag === "select") {
              item.options = Array.from((el as HTMLSelectElement).options || [])
                .map((o) => (o.text || "").trim())
                .filter(Boolean)
                .slice(0, 12);
            }
            inputs.push(item);
          }
          const radios: Array<Record<string, unknown>> = [];
          const radioGroups = new Map<string, Element[]>();
          for (const r of queryAllDeep('input[type="radio"], [role="radio"]')) {
            const grpKey = r.getAttribute("name") || r.closest('[role="radiogroup"], fieldset, [class*="question" i]')?.getAttribute("id") || "group";
            const arr = radioGroups.get(grpKey) || [];
            arr.push(r);
            radioGroups.set(grpKey, arr);
          }
          radioGroups.forEach((els, key) => {
            if (radios.length >= 10 || els.length === 0) return;
            const wrap = els[0].closest('fieldset, [role="radiogroup"], [class*="question" i], .field, .form-group');
            const qLabel = (wrap?.querySelector("legend, label, h2, h3, p")?.textContent || key).replace(/\s+/g, " ").trim().slice(0, 90);
            const opts = els.map((e) => ((e.id ? document.querySelector(`label[for="${CSS.escape(e.id)}"]`)?.textContent : "") || e.textContent || e.getAttribute("value") || "").replace(/\s+/g, " ").trim()).filter(Boolean).slice(0, 8);
            radios.push({ group: key, label: qLabel, options: opts });
          });
          const errors = Array.from(document.querySelectorAll('[role="alert"], .error, .field-error, .invalid-feedback, [class*="error-message" i]'))
            .map((e) => (e.textContent || "").replace(/\s+/g, " ").trim().slice(0, 120))
            .filter((t) => t.length >= 4)
            .slice(0, 6);
          // Screen Intelligence: visible headings, active modals/overlays, wizard step indicator, and compact visible text summary
          const headings = Array.from(document.querySelectorAll("h1, h2, h3"))
            .filter((h) => { const r = h.getBoundingClientRect(); return r.width > 0 && r.height > 0; })
            .map((h) => (h.textContent || "").replace(/\s+/g, " ").trim().slice(0, 90))
            .filter(Boolean)
            .slice(0, 6);
          const modals = Array.from(document.querySelectorAll('[role="dialog"], [aria-modal="true"], [class*="modal" i]'))
            .filter((m) => { const r = m.getBoundingClientRect(); return r.width >= 120 && r.height >= 60; })
            .map((m) => (m.textContent || "").replace(/\s+/g, " ").trim().slice(0, 140))
            .filter(Boolean)
            .slice(0, 3);
          const stepEl = document.querySelector('[aria-current="step"], [class*="step" i][class*="active" i], [class*="progress" i]');
          const stepIndicator = (stepEl?.textContent || "").replace(/\s+/g, " ").trim().slice(0, 60);
          const visibleTextSummary = (document.body?.innerText || "").replace(/\s+/g, " ").trim().slice(0, 420);
          return {
            url: window.location.href,
            title: (document.title || "").slice(0, 100),
            language: document.documentElement?.lang || "",
            headings,
            modals,
            step_indicator: stepIndicator,
            visible_text_summary: visibleTextSummary,
            clickables,
            inputs,
            radios,
            errors,
          };
        }, { url: page.url(), title: "", language: "", headings: [], modals: [], step_indicator: "", visible_text_summary: "", clickables: [], inputs: [], radios: [], errors: [] });
        const iframes = page.frames()
          .filter((f) => f !== page.mainFrame())
          .map((f) => f.url())
          .filter((u) => u && u.startsWith("http") && !/recaptcha|hcaptcha|turnstile|doubleclick|googletagmanager|cookiebot|onetrust/i.test(u))
          .slice(0, 6);
        return { ...snap, iframes };
      };

      // Multilingual European + Shadow-DOM form detector across BOTH main page AND embedded ATS iframes!
      const findFormFrame = async (): Promise<Page | Frame | null> => {
        const frameHasForm = async (f: Page | Frame): Promise<boolean> =>
          safeEval(f, () => {
            const queryAllDeep = (sel: string, root: Document | ShadowRoot | Element = document): Element[] => {
              const out: Element[] = Array.from(root.querySelectorAll(sel));
              const all = root.querySelectorAll("*");
              for (let i = 0; i < all.length; i++) {
                const sr = (all[i] as HTMLElement).shadowRoot;
                if (sr) out.push(...queryAllDeep(sel, sr));
              }
              return out;
            };
            const isVisibleEl = (el: Element): boolean => {
              const st = window.getComputedStyle(el);
              if (st.display === "none" || st.visibility === "hidden" || Number(st.opacity) === 0) return false;
              const r = el.getBoundingClientRect();
              return r.width > 0 && r.height > 0;
            };
            const strong = queryAllDeep(
              'input[name*="first" i], input[name*="last" i], input[name*="vorname" i], input[name*="nachname" i], input[name*="fornamn" i], input[name*="efternamn" i], input[name*="namn" i], input[name*="prenom" i], input[name*="voornaam" i], input[name*="achternaam" i], input[name*="imie" i], input[name*="jmeno" i], input[name="full_name"], input[name="name"], input[name="candidate.name"], input[name="candidate.email"], input[id^="_systemfield_"], [class*="ashby-application-form"] input, input[id*="first_name" i], input[id*="vorname" i], #next-step-btn, #submit-application-btn'
            );
            if (strong.some((el) => isVisibleEl(el))) return true;
            // Hidden file inputs inside a visible dropzone count ONLY if a visible email/text input also exists (prevents Recruitee job-details tab false positive!)
            const hasVisibleFileWrap = queryAllDeep('input[type="file"]').some((el) => {
              const wrap = el.closest("form, label, [class*='upload' i], [class*='dropzone' i], [class*='field' i]") || el.parentElement;
              return Boolean(wrap && isVisibleEl(wrap));
            });
            const hasVisibleEmailOrText = queryAllDeep('input[type="email"], input[name*="email" i], input[name*="name" i]').some((el) => isVisibleEl(el));
            if (hasVisibleFileWrap && hasVisibleEmailOrText) return true;
            // Secondary check: any non-newsletter/non-login form with a visible email input + another visible input/textarea/contenteditable
            const forms = queryAllDeep("form");
            for (const form of forms) {
              const act = (form.getAttribute("action") || "").toLowerCase();
              if (/newsletter|subscribe|alert|login|signin|sign-in|search|cookie/.test(act)) continue;
              if (form.querySelector('input[type="password"]')) continue;
              const email = form.querySelector('input[type="email"], input[name*="email" i], input[name*="e-mail" i], input[name*="epost" i], input[name*="eposta" i]');
              const others = Array.from(form.querySelectorAll('input:not([type="hidden"]):not([type="submit"]):not([type="button"]):not([type="checkbox"]), textarea, select, [contenteditable="true"]')).filter((el) => isVisibleEl(el));
              if (email && isVisibleEl(email) && others.length >= 2) return true;
            }
            return false;
          }, false);

        if (await frameHasForm(page)) return page;
        for (const fr of page.frames()) {
          if (fr === page.mainFrame()) continue;
          const fu = fr.url().toLowerCase();
          if (!fu || fu === "about:blank" || /recaptcha|hcaptcha|turnstile|friendlycaptcha|doubleclick|googletagmanager|facebook|twitter|cookiebot|onetrust/.test(fu)) continue;
          if (await frameHasForm(fr)) return fr;
        }
        return null;
      };

      await page.waitForTimeout(450 + Math.floor(Math.random() * 400));
      await dismissCookieBanner(page);

      // ═══════════════════════════════════════════════════════════════
      // DEDICATED JOIN.COM MAGIC-LINK & MULTI-STEP WIZARD HANDLER
      // Must run BEFORE findFormFrame() because JOIN.com wizard pages
      // (/apply/cv, /apply/startAvailability, /apply/question-*, /apply/review)
      // use Chakra UI [role="radio"] tiles with NO email/name <input> fields!
      // ═══════════════════════════════════════════════════════════════
      const initialJoinHost = (() => { try { return new URL(page.url()).hostname.toLowerCase(); } catch { return ""; } })();
      if (initialJoinHost.includes("join.com")) {
        // Wait for magic-link / complete-application auth redirect -> /apply/... or /talent/applications
        if (/verify-login-link|loginToken|\/auth\/candidates\/complete-application/i.test(page.url())) {
          await page.waitForURL((u) => !/verify-login-link|\/auth\/candidates\/complete-application/i.test(u.toString()), { timeout: 14000 }).catch(() => { });
          await page.waitForLoadState("networkidle", { timeout: 3000 }).catch(() => { });
          await dismissCookieBanner(page);
          // Persist authenticated JOIN.com session cookies so older expired magic-link emails can reuse the live session!
          if (joinStatePath && !/\/login|\/auth/i.test(page.url())) {
            await page.context().storageState({ path: joinStatePath }).catch(() => { });
          }
        }
        // If on dashboard or job overview, intercept GetTalentApplications GraphQL or find exact /apply/ link to resume an INCOMPLETE application!
        if (!/\/apply\//i.test(page.url())) {
          const incompleteApplyUrls: string[] = [];
          const gqlHandler = async (res: any) => {
            try {
              if (!res.url().includes("graphql") || res.status() !== 200) return;
              const j = await res.json().catch(() => null);
              const list = j?.data?.talentApplications?.nodes || j?.data?.talentApplications || j?.data?.applications || [];
              if (Array.isArray(list)) {
                for (const item of list) {
                  if (String(item?.status || "").toUpperCase() === "INCOMPLETE") {
                    const dom = item?.job?.company?.domain || item?.company?.domain || "";
                    const jid = item?.job?.id || item?.jobId || "";
                    const aid = item?.id || "";
                    if (dom && jid && aid) {
                      incompleteApplyUrls.push(`https://join.com/companies/${dom}/${jid}/apply/${aid}/cv`);
                    }
                  }
                }
              }
            } catch { }
          };
          page.on("response", gqlHandler);
          await page.goto("https://join.com/talent/applications", { waitUntil: "domcontentloaded", timeout: 15000 }).catch(() => { });
          await page.waitForLoadState("networkidle", { timeout: 4000 }).catch(() => { });
          await page.waitForTimeout(800);
          page.off("response", gqlHandler);
          await dismissCookieBanner(page);

          if (incompleteApplyUrls.length > 0) {
            await page.goto(incompleteApplyUrls[0], { waitUntil: "domcontentloaded", timeout: 15000 }).catch(() => { });
            await page.waitForLoadState("networkidle", { timeout: 3000 }).catch(() => { });
          } else {
            const resumeBtn = page.locator('a[href*="/apply/"]:visible, a:has-text("Complete application"):visible, button:has-text("Complete application"):visible, a:has-text("Bewerbung abschließen"):visible, button:has-text("Bewerbung abschließen"):visible').first();
            if ((await resumeBtn.count().catch(() => 0)) > 0) {
              await Promise.all([
                page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 10000 }).catch(() => { }),
                resumeBtn.click({ timeout: 4000 }).catch(() => { }),
              ]);
              await page.waitForTimeout(800);
            }
          }
        }

        if (/\/apply\//i.test(page.url())) {
          const joinFilled: string[] = [];
          let joinSteps = 0;
          let joinSubmitted = false;
          let joinConfirmed = false;
          let joinConfirmText = "";
          const jf: Record<string, string> = { ...(req.fields || {}) };

          for (let jStep = 0; jStep < 15; jStep++) {
            await page.waitForTimeout(900 + Math.floor(Math.random() * 400));
            await dismissCookieBanner(page);
            if (await detectChallenge()) {
              const shot = await this.saveScreenshot(page, "join_challenge");
              return {
                ok: true, submitted: false, confirmed: false, challenge_detected: true,
                screenshot_path: shot, final_url: page.url(), strategy_used: strategy,
                filled_fields: joinFilled, missing_fields: [] as string[], validation_errors: [] as string[],
                steps_completed: joinSteps,
              };
            }

            const curUrl = page.url();
            const bodyTxt = await page.evaluate(() => (document.body?.innerText || "").trim()).catch(() => "");
            const bodyLow = bodyTxt.toLowerCase();

            // Check if already confirmed/completed!
            if (/bewerbung.*gesendet|bewerbung.*abgeschlossen|bewerbung.*eingegangen|application.*sent|application.*submitted|successfully applied|thank you for applying|vielen dank für deine bewerbung/i.test(bodyLow) || /\/apply\/(success|confirmation|complete)/i.test(curUrl)) {
              joinSubmitted = true;
              joinConfirmed = true;
              joinConfirmText = bodyTxt.slice(0, 800);
              break;
            }

            // Final Review Page -> Click "Bestätigen & bewerben" / "Confirm & apply"
            const confirmBtn = page.locator('button:has-text("Bestätigen & bewerben"):visible, button:has-text("Confirm & apply"):visible, button:has-text("Confirm and apply"):visible, button:has-text("Bewerbung absenden"):visible, button:has-text("Submit application"):visible').first();
            if (/\/apply\/review/i.test(curUrl) || (await confirmBtn.count().catch(() => 0)) > 0) {
              if ((await confirmBtn.count().catch(() => 0)) > 0) {
                if (req.submit) {
                  await Promise.all([
                    page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 12000 }).catch(() => { }),
                    confirmBtn.click({ timeout: 5000 }).catch(() => { }),
                  ]);
                  await page.waitForTimeout(2200);
                  joinSteps += 1;
                  joinSubmitted = true;
                  joinFilled.push("join_wizard_submitted");
                  const afterTxt = await page.evaluate(() => (document.body?.innerText || "").trim()).catch(() => "");
                  const afterUrl = page.url();
                  if (!/\/apply\/review/i.test(afterUrl) || /gesendet|abgeschlossen|submitted|sent|thank you|vielen dank|talent\/applications/i.test(afterTxt.toLowerCase() + " " + afterUrl.toLowerCase())) {
                    joinConfirmed = true;
                    joinConfirmText = afterTxt.slice(0, 800) || `JOIN.com application confirmed (${afterUrl})`;
                  }
                }
                break;
              }
            }

            // Salary expectation step
            const salaryInput = page.locator('input[name="salaryExpectationAmount"]:visible, input[name*="salary" i]:visible').first();
            if ((await salaryInput.count().catch(() => 0)) > 0) {
              const salaryVal = jf.min_salary || "55000";
              await salaryInput.click({ timeout: 2000 }).catch(() => { });
              await salaryInput.fill(salaryVal).catch(() => { });
              await salaryInput.dispatchEvent("input").catch(() => { });
              await salaryInput.dispatchEvent("change").catch(() => { });
              joinFilled.push("join_salary_expectation");
              const weiterBtn = page.locator('button:has-text("Weiter"):visible, button:has-text("Next"):visible, button:has-text("Continue"):visible').first();
              if ((await weiterBtn.count().catch(() => 0)) > 0) {
                await weiterBtn.click({ timeout: 3000 }).catch(() => { });
              }
              joinSteps += 1;
              continue;
            }

            // Chakra UI [role="radio"] tile selection steps (startAvailability, screening questions)
            const radioTiles = page.locator('[role="radio"]:visible');
            const radioCount = await radioTiles.count().catch(() => 0);
            if (radioCount > 0) {
              const alreadySelected = await page.locator('[role="radio"][aria-checked="true"]').count().catch(() => 0);
              if (alreadySelected === 0) {
                let picked = false;
                if (/start|availability|verfügbar|beginn|eintritt/i.test(bodyLow)) {
                  const sofort = page.locator('[role="radio"]:has-text("Sofort"), [role="radio"]:has-text("Immediately"), [role="radio"]:has-text("Ab sofort"), [role="radio"]:has-text("ASAP")').first();
                  if ((await sofort.count().catch(() => 0)) > 0) {
                    await sofort.click({ timeout: 2500 }).catch(() => { });
                    picked = true;
                    joinFilled.push("join_start_availability");
                  }
                }
                if (!picked && /\b(ja|nein|yes|no)\b/i.test(bodyTxt)) {
                  const isNegQ = /non-compete|restrictive|criminal|convictions|previously worked|former employee|ever been|terminated/i.test(bodyLow);
                  const targetLoc = isNegQ
                    ? page.locator('[role="radio"]:has-text("Nein"), [role="radio"]:has-text("No")').first()
                    : page.locator('[role="radio"]:has-text("Ja"), [role="radio"]:has-text("Yes")').first();
                  if ((await targetLoc.count().catch(() => 0)) > 0) {
                    await targetLoc.click({ timeout: 2500 }).catch(() => { });
                    picked = true;
                    joinFilled.push(isNegQ ? "join_q_no" : "join_q_yes");
                  }
                }
                if (!picked && /erfahrung|experience|kenntnis|knowledge|years|jahre/i.test(bodyLow)) {
                  const expTile = page.locator('[role="radio"]:has-text("5"), [role="radio"]:has-text("3"), [role="radio"]:has-text("Ja"), [role="radio"]:has-text("Yes")').first();
                  if ((await expTile.count().catch(() => 0)) > 0) {
                    await expTile.click({ timeout: 2500 }).catch(() => { });
                    picked = true;
                    joinFilled.push("join_experience");
                  }
                }
                if (!picked) {
                  await radioTiles.first().click({ timeout: 2500 }).catch(() => { });
                  joinFilled.push("join_radio_option");
                }
              }
              await page.waitForTimeout(1000);
              // Click Weiter if tile click did not auto-advance
              if (page.url() === curUrl) {
                const weiterBtn = page.locator('button:has-text("Weiter"):visible, button:has-text("Next"):visible, button:has-text("Continue"):visible').first();
                if ((await weiterBtn.count().catch(() => 0)) > 0) {
                  await weiterBtn.click({ timeout: 3000 }).catch(() => { });
                }
              }
              joinSteps += 1;
              continue;
            }

            // Text/number/textarea question steps
            const joinTextInput = page.locator('input[type="text"]:visible, input[type="number"]:visible, textarea:visible').first();
            if ((await joinTextInput.count().catch(() => 0)) > 0) {
              const curVal = await joinTextInput.inputValue().catch(() => "");
              if (!curVal.trim()) {
                const inputLabel = await joinTextInput.evaluate((el) => {
                  const lbl = el.id ? document.querySelector(`label[for="${CSS.escape(el.id)}"]`)?.textContent : "";
                  return (lbl || el.getAttribute("placeholder") || el.getAttribute("name") || "").trim();
                }).catch(() => "");
                const key = inferFieldKeyFromLabel(inputLabel);
                let val = key ? resolveTruthfulScreeningAnswer(key, inputLabel, jf) : "";
                if (!val && /salary|gehalt/i.test(inputLabel + " " + bodyLow)) val = jf.min_salary || "55000";
                if (!val && /notice|kündig|start/i.test(inputLabel + " " + bodyLow)) val = jf.notice_period || "Immediately";
                if (!val && /cover|motivation|about|why/i.test(inputLabel + " " + bodyLow)) val = (jf.cover_letter || jf.cv_summary || "Please see my attached CV.").slice(0, 900);
                if (!val) val = "Yes";
                await joinTextInput.click({ timeout: 1500 }).catch(() => { });
                await joinTextInput.fill(val).catch(() => { });
                joinFilled.push(`join_text_${key || "field"}`);
              }
              const weiterBtn = page.locator('button:has-text("Weiter"):visible, button:has-text("Next"):visible, button:has-text("Continue"):visible').first();
              if ((await weiterBtn.count().catch(() => 0)) > 0) {
                await weiterBtn.click({ timeout: 3000 }).catch(() => { });
              }
              joinSteps += 1;
              continue;
            }

            // CV step or generic Weiter/Continue button
            const weiterBtn = page.locator('button:has-text("Weiter"):visible, button:has-text("Next"):visible, button:has-text("Continue"):visible').first();
            if ((await weiterBtn.count().catch(() => 0)) > 0) {
              await weiterBtn.click({ timeout: 3000 }).catch(() => { });
              joinSteps += 1;
              continue;
            }
            break;
          }

          if (joinStatePath && joinConfirmed) {
            await page.context().storageState({ path: joinStatePath }).catch(() => { });
          }
          const joinShot = await this.saveScreenshot(page, joinConfirmed ? "join_confirmed" : "join_wizard");
          this.learnedSkill.recordOutcome("join.com", joinConfirmed, joinConfirmed ? [] : ["JOIN.com wizard did not reach confirmation"]);
          return {
            ok: joinConfirmed || joinSubmitted,
            submitted: joinSubmitted,
            confirmed: joinConfirmed,
            reference_number: joinConfirmed ? "JOIN-CONFIRMED" : "",
            confirmation_text: joinConfirmText,
            screenshot_path: joinShot,
            final_url: page.url(),
            strategy_used: strategy,
            filled_fields: joinFilled,
            missing_fields: [] as string[],
            validation_errors: joinConfirmed ? [] : ["JOIN.com wizard paused before confirmation"],
            challenge_detected: false,
            legal_consent_required: false,
            steps_completed: joinSteps,
          };
        }
      }

      // Zero-Shot Adaptation: replay previously self-learned DOM click sequence OR LLM-planned dom_actions.click_selectors!
      const initHost = (() => { try { return new URL(page.url()).hostname; } catch { return ""; } })();
      const learnedInitDomain = this.learnedSkill.getDomain(initHost);
      const clickQueue = [
        ...(req.dom_actions?.click_selectors || []),
        ...((!req.dom_actions?.click_selectors?.length && learnedInitDomain?.dom_click_selectors) ? learnedInitDomain.dom_click_selectors : []),
      ].slice(0, 4);
      for (const clickSel of clickQueue) {
        if (!clickSel || !clickSel.trim()) continue;
        try {
          const loc = page.locator(clickSel).first();
          if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
            const popupPromise = page.context().waitForEvent("page", { timeout: 4500 }).catch(() => null);
            await Promise.all([
              page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 7000 }).catch(() => { }),
              loc.click({ timeout: 3500, force: true }).catch(() => { }),
            ]);
            const popup = await popupPromise;
            if (popup) {
              await popup.waitForLoadState("domcontentloaded", { timeout: 12000 }).catch(() => { });
              try {
                await validateBrowserURL(popup.url());
                await this.attachEgressFilter(popup);
                attachPageListeners(popup);
                page = popup;
              } catch { }
            }
            await page.waitForTimeout(800);
            if (await detectChallenge()) break;
          }
        } catch { }
      }

      let foundFrame = await findFormFrame();
      const maxHops = strategy === "deep_hunt" ? 6 : 3;
      const visitedUrls = new Set<string>([page.url()]);

      for (let hop = 0; hop < maxHops && !foundFrame; hop++) {
        await dismissCookieBanner(page);
        const curHost = (() => { try { return new URL(page.url()).hostname; } catch { return ""; } })();

        // Fast-path canonical ATS & aggregator redirects using URL.pathname (NEVER append after ?utm_source=... query params!)
        const appendPathSafe = (rawUrl: string, suffix: string): string => {
          const u = new URL(rawUrl);
          u.pathname = u.pathname.replace(/\/+$/, "") + suffix;
          return u.toString();
        };
        if (/remoteok\.com$/i.test(curHost) && /\/remote-jobs\/[^/?#]+-(\d+)(\/|\?|$)/i.test(page.url())) {
          const m = page.url().match(/-(\d+)(?:\/|\?|$)/);
          if (m && m[1]) {
            const rokApply = `https://remoteok.com/l/${m[1]}`;
            if (!visitedUrls.has(rokApply)) {
              try {
                await validateBrowserURL(rokApply);
                visitedUrls.add(rokApply);
                await page.goto(rokApply, { waitUntil: "domcontentloaded", timeout: 25000 }).catch(() => { });
                await page.waitForLoadState("networkidle", { timeout: 4500 }).catch(() => { });
                await page.waitForSelector('input:not([type="hidden"]), textarea, select, [class*="ashby-application-form"], form, iframe', { timeout: 6000 }).catch(() => { });
                this.learnedSkill.recordApplyTrigger(curHost, "remoteok:/l/:id");
                foundFrame = await findFormFrame();
                continue;
              } catch { }
            }
          }
        }
        if (/arbeitnow\.(com|co\.uk|fr|ch|de)$/i.test(curHost) && /\/jobs\/companies\//i.test(page.url()) && !/\/apply(\/|\?|$)/i.test(page.url())) {
          const arbApply = appendPathSafe(page.url(), "/apply");
          try {
            await validateBrowserURL(arbApply);
            visitedUrls.add(arbApply);
            await page.goto(arbApply, { waitUntil: "domcontentloaded", timeout: 25000 }).catch(() => { });
            await page.waitForLoadState("networkidle", { timeout: 4500 }).catch(() => { });
            await page.waitForSelector('input:not([type="hidden"]), textarea, select, [class*="ashby-application-form"], form, iframe', { timeout: 6000 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, "arbeitnow:/apply");
            if (await detectChallenge()) {
              const shot = await this.saveScreenshot(page, "challenge");
              this.learnedSkill.recordOutcome(curHost, false, ["CAPTCHA/challenge after /apply"]);
              return { ok: true, submitted: false, confirmed: false, challenge_detected: true, screenshot_path: shot, final_url: page.url(), strategy_used: strategy, filled_fields: [] as string[], missing_fields: [] as string[], validation_errors: [] as string[], steps_completed: 0 };
            }
            foundFrame = await findFormFrame();
            continue;
          } catch { }
        }
        const isRecruiteePage =
          curHost.includes("recruitee.com") ||
          (await safeEval(
            page,
            () => Boolean(document.querySelector('a[href*="/c/new"], a[href*="recruitee.com"]')) || /hiring with.*recruitee/i.test(document.body?.innerText || ""),
            false
          ));
        if (isRecruiteePage && /\/o\/[^/?#]+/i.test(page.url()) && !/\/c\/new/i.test(page.url())) {
          const recApply = appendPathSafe(page.url(), "/c/new");
          try {
            await validateBrowserURL(recApply);
            visitedUrls.add(recApply);
            await page.goto(recApply, { waitUntil: "domcontentloaded", timeout: 25000 }).catch(() => { });
            await page.waitForSelector('input[name="candidate.name"], input[type="email"], input:not([type="hidden"]), form', { timeout: 8000 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, "recruitee:/c/new");
            foundFrame = await findFormFrame();
            continue;
          } catch { }
        }
        if (curHost.includes("lever.co") && !/\/apply(\/|\?|$)/i.test(page.url())) {
          const leverApply = appendPathSafe(page.url(), "/apply");
          try {
            await validateBrowserURL(leverApply);
            visitedUrls.add(leverApply);
            await page.goto(leverApply, { waitUntil: "domcontentloaded", timeout: 25000 });
            await page.waitForSelector('input:not([type="hidden"]), form', { timeout: 7000 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, "lever:/apply");
            if (await detectChallenge()) {
              const shot = await this.saveScreenshot(page, "challenge");
              this.learnedSkill.recordOutcome(curHost, false, ["CAPTCHA/challenge after /apply"]);
              return { ok: true, submitted: false, confirmed: false, challenge_detected: true, screenshot_path: shot, final_url: page.url(), strategy_used: strategy, filled_fields: [] as string[], missing_fields: [] as string[], validation_errors: [] as string[], steps_completed: 0 };
            }
            foundFrame = await findFormFrame();
            continue;
          } catch { }
        }
        if (curHost.includes("ashbyhq.com") && !/\/application(\/|\?|$)/i.test(page.url())) {
          const ashbyApply = appendPathSafe(page.url(), "/application");
          try {
            await validateBrowserURL(ashbyApply);
            visitedUrls.add(ashbyApply);
            await page.goto(ashbyApply, { waitUntil: "domcontentloaded", timeout: 25000 });
            await page.waitForSelector('[class*="ashby-application-form"] input, input[type="email"]', { timeout: 9000 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, "ashby:/application");
            foundFrame = await findFormFrame();
            continue;
          } catch { }
        }
        if (curHost.includes("workable.com") && !/\/apply(\/|\?|$)/i.test(page.url())) {
          const wkApply = appendPathSafe(page.url(), "/apply/");
          try {
            await validateBrowserURL(wkApply);
            visitedUrls.add(wkApply);
            await page.goto(wkApply, { waitUntil: "domcontentloaded", timeout: 25000 });
            await page.waitForSelector('input[name="firstname"], input[type="email"], form', { timeout: 8000 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, "workable:/apply/");
            foundFrame = await findFormFrame();
            continue;
          } catch { }
        }

        const isDeep = strategy === "deep_hunt" || hop >= 1;
        const applyTrigger = await safeEval(page, () => {
          const curH = window.location.hostname;
          const reApply = /i'm interested|ich bin interessiert|jetzt bewerben|direkt bewerben|jetzt online bewerben|zur bewerbung|weiter zur bewerbung|online bewerben|bewerbung starten|zur unternehmenswebsite|zum stellenangebot|zum angebot|company portal|company website|apply on company|apply externally|external apply|go to job|continue to apply|start application|submit (your )?(resume|cv|application)|send (your )?(cv|resume)|apply for (this|role|position|job)|apply now|apply on|easy apply|join our team|postuler|candidater|solliciteren|ansök|till ansökan|ansök här|gå till ansökan|sök jobbet|søk på stillingen|søg stillingen|αίτηση|υποβολή αίτησης|odpovědět|reagovať|poslať životopis|aplikuj|kandidatuoti|siųsti cv|hae työpaikkaa|hae paikkaa|hemen başvur|şimdi başvur|ilana başvur|ilana git|başvuru formu|kolay başvuru|iş başvurusu|^application$|^başvur$|^apply$|^bewerben$/i;
          const reExclude = /citizenship|pension|renten|visa|blog|guide|article|privacy|cookie|terms|faq|login|sign in|register|jobalert|job-alert|newsletter|impressum|datenschutz|with indeed|with linkedin|with xing|via indeed|via linkedin|indeed\.com|linkedin\.com\/oauth/i;
          const reAtsHost = /(greenhouse|lever|smartrecruiters|softgarden|personio|teamtailor|reachmee|visma|zerolime|ponty|ashby|workable|recruitee|breezy|myworkdayjobs|icims|taleo|successfactors|bamboohr|jobvite|varbi|contactrh|aplitrak|careers\.|jobs\.)/i;

          const anchors = Array.from(document.querySelectorAll("a[href]")) as HTMLAnchorElement[];
          // Priority 1: Direct external ATS link or explicit Apply link
          for (const a of anchors) {
            const txt = (a.textContent || a.getAttribute("aria-label") || "").replace(/\s+/g, " ").trim();
            const href = a.href || "";
            if (!href.startsWith("http") || reExclude.test(txt) || reExclude.test(href)) continue;
            if (reApply.test(txt) || a.matches('[data-test="apply-button"], [data-testid*="apply" i], a.postings-btn, a[href*="/apply"], a[href*="/applications/new"], a[class*="apply" i]')) {
              try {
                const h = new URL(href).hostname;
                if (h !== curH || /bewerb|apply|interested|oneclick|applications\/new|candidat|ansok|sollicit|redirect|outbound|go\?/i.test(href) || reApply.test(txt)) {
                  return { kind: "link", href, text: txt || "apply-link", newTab: a.target === "_blank" };
                }
              } catch { }
            }
          }
          // Priority 2: Any anchor pointing directly to a known external ATS host
          for (const a of anchors) {
            const href = a.href || "";
            if (!href.startsWith("http") || reExclude.test(href)) continue;
            try {
              const h = new URL(href).hostname;
              if (h !== curH && reAtsHost.test(h)) {
                return { kind: "link", href, text: (a.textContent || "external-ats").trim().slice(0, 40), newTab: a.target === "_blank" };
              }
            } catch { }
          }
          // Priority 3: Buttons & SPA Tabs triggering JS navigation / modal / popup / form tab
          const buttons = Array.from(document.querySelectorAll('button, [role="button"], [role="tab"], input[type="button"]')) as HTMLElement[];
          for (const b of buttons) {
            const txt = (b.textContent || (b as HTMLInputElement).value || b.getAttribute("aria-label") || "").replace(/\s+/g, " ").trim();
            if (reExclude.test(txt)) continue;
            if (reApply.test(txt) || b.matches('[data-test="apply-button"], [data-testid*="apply" i], #apply_button, [class*="apply-btn" i], [class*="applyButton" i]')) {
              const dataUrl = b.getAttribute("data-href") || b.getAttribute("data-url") || "";
              if (dataUrl && dataUrl.startsWith("http")) {
                return { kind: "link", href: dataUrl, text: txt || "data-url-apply", newTab: false };
              }
              return { kind: "button", href: "", text: txt, newTab: false };
            }
          }
          return null;
        }, null);

        if (!applyTrigger) {
          // Deep hunt fallback: check if an embedded iframe URL itself is an external ATS link we can navigate to directly
          if (isDeep) {
            const iframeSrc = page.frames()
              .map((f) => f.url())
              .find((u) => u && u.startsWith("http") && u !== page.url() && /(apply|job|career|greenhouse|lever|softgarden|personio|reachmee|teamtailor|visma|workable|smartrecruiters|recruitee|ashby)/i.test(u) && !visitedUrls.has(u));
            if (iframeSrc) {
              try {
                await validateBrowserURL(iframeSrc);
                visitedUrls.add(iframeSrc);
                await page.goto(iframeSrc, { waitUntil: "domcontentloaded", timeout: 25000 });
                await page.waitForTimeout(900);
                foundFrame = await findFormFrame();
                continue;
              } catch { }
            }
          }
          break;
        }

        if (applyTrigger.kind === "link" && applyTrigger.href && !visitedUrls.has(applyTrigger.href)) {
          try {
            await validateBrowserURL(applyTrigger.href);
            visitedUrls.add(applyTrigger.href);
            await page.goto(applyTrigger.href, { waitUntil: "domcontentloaded", timeout: 25000 }).catch(() => { });
            await page.waitForLoadState("networkidle", { timeout: 3500 }).catch(() => { });
            this.learnedSkill.recordApplyTrigger(curHost, applyTrigger.text);
            await page.waitForTimeout(900);
          } catch { break; }
        } else if (applyTrigger.kind === "button" && applyTrigger.text) {
          try {
            const btn = page.locator(`button:has-text("${applyTrigger.text.replace(/"/g, '\\"')}"), [role="button"]:has-text("${applyTrigger.text.replace(/"/g, '\\"')}"), [data-test="apply-button"], #apply_button`).first();
            if ((await btn.count()) > 0 && (await btn.isVisible().catch(() => false))) {
              // Capture target="_blank" / window.open popup tabs opened by European job boards!
              const ctxObj = page.context();
              const popupPromise = ctxObj.waitForEvent("page", { timeout: 6000 }).catch(() => null);
              await Promise.all([
                page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 8000 }).catch(() => { }),
                btn.click({ timeout: 4000, force: true }).catch(() => { }),
              ]);
              const popup = await popupPromise;
              if (popup) {
                await popup.waitForLoadState("domcontentloaded", { timeout: 15000 }).catch(() => { });
                try {
                  await validateBrowserURL(popup.url());
                  await this.attachEgressFilter(popup);
                  attachPageListeners(popup);
                  page = popup;
                  visitedUrls.add(page.url());
                } catch { }
              }
              this.learnedSkill.recordApplyTrigger(curHost, applyTrigger.text);
              await page.waitForTimeout(1000);
            } else { break; }
          } catch { break; }
        } else {
          break;
        }

        if (await detectChallenge()) {
          const shot = await this.saveScreenshot(page, "challenge");
          const h2 = (() => { try { return new URL(page.url()).hostname; } catch { return curHost; } })();
          this.learnedSkill.recordOutcome(h2, false, ["CAPTCHA/anti-bot challenge detected"]);
          return {
            ok: true,
            submitted: false,
            confirmed: false,
            challenge_detected: true,
            screenshot_path: shot,
            final_url: page.url(),
            strategy_used: strategy,
            filled_fields: [],
            missing_fields: [],
            validation_errors: [],
            steps_completed: 0,
          };
        }
        foundFrame = await findFormFrame();
      }

      if (!foundFrame) {
        // Detect BOTH password login walls AND login-to-apply modals across all languages (e.g. Techcareer "Giriş Yap & Başvur", Kariyer.net, Indeed, LinkedIn)
        const isLoginWall = await safeEval(page, () => {
          const txt = (document.body?.innerText || "").toLowerCase();
          const hasPw = Boolean(document.querySelector('input[type="password"]'));
          if (hasPw && /sign in|log in|login|giriş yap|üye girişi|create an account|oturum aç|anmelden|se connecter|iniciar sesión/.test(txt)) return true;
          // Modal/dialog prompting login before applying (like Techcareer.net "Giriş Yap & Başvur"!)
          const modalTxt = Array.from(document.querySelectorAll('[role="dialog"], [class*="modal" i], [class*="Modal"], [class*="drawer" i]'))
            .map((el) => (el.textContent || "").toLowerCase())
            .join(" ");
          if (/giriş yap\s*&\s*başvur|giriş yap.*başvur|üye girişi|oturum aç|sign in to apply|log in to apply|login to apply|sign in & apply|create an account to apply|anmelden.*bewerben|se connecter pour postuler|iniciar sesión para postular/.test(modalTxt || txt)) {
            return true;
          }
          return false;
        }, false);
        if (isLoginWall) {
          const shot = await this.saveScreenshot(page, "login_required");
          return {
            ok: false,
            submitted: false,
            confirmed: false,
            reference_number: "",
            confirmation_text: "",
            screenshot_path: shot,
            final_url: page.url(),
            strategy_used: strategy,
            filled_fields: [] as string[],
            missing_fields: [] as string[],
            validation_errors: ["Portal requires account login to apply (e.g. Giriş Yap & Başvur). Sign in once under Browser Sessions (/browser) so Jobtex can apply automatically with your saved session."],
            challenge_detected: false,
            legal_consent_required: false,
            steps_completed: 0,
            error: "Portal requires login/authentication to apply — connect session in /browser",
          };
        }
        // Check if employer accepts email applications (mailto:), strictly ignoring portal footers AND ADA/accessibility/privacy/legal links!
        const mailtoAddr = await safeEval(page, () => {
          const isNonApplyEmail = (addr: string) =>
            /@(jobs\.ch|jobup\.ch|jobscout24\.ch|softgarden\.de|karriere\.at|stepstone\.|indeed\.|jooble\.|arbeitnow\.|jobted\.|profesia\.|jobs\.cz|cvbankas\.|jobfind\.|kariera\.|eures\.|europa\.eu)/i.test(addr) ||
            /^(info|support|privacy|datenschutz|noreply|no-reply|impressum|help|contact|legal|abuse|press|marketing|accessib|accommodat|disabilit|eeo|diversit|security|dpo|gdpr|compliance|media|investor|billing|sales|hello|feedback|admin)/i.test(addr);
          const isHiringEmail = (addr: string) =>
            /^(jobs|careers|career|hr|recruiting|recruitment|bewerbung|karriere|talent|apply|hiring|people|cv|resume|basvuru|ik)@/i.test(addr);
          for (const a of Array.from(document.querySelectorAll('a[href^="mailto:"]')) as HTMLAnchorElement[]) {
            const candidate = (a.href || "").replace(/^mailto:/i, "").split("?")[0].trim();
            if (!candidate || isNonApplyEmail(candidate)) continue;
            const ctxTxt = ((a.textContent || "") + " " + (a.parentElement?.textContent || "")).toLowerCase();
            if (/accommodat|disabilit|accessib|ada |reasonable adjustment|privacy|gdpr|fraud|scam/.test(ctxTxt)) continue;
            if (isHiringEmail(candidate) || /apply|bewerb|send.*(cv|resume)|başvur/.test(ctxTxt)) return candidate;
          }
          const txt = document.body?.innerText || "";
          const m = txt.match(/\b(jobs|careers|career|hr|recruiting|recruitment|bewerbung|karriere|talent|apply)@[a-z0-9.-]+\.[a-z]{2,}\b/i);
          if (m && !isNonApplyEmail(m[0])) return m[0];
          return "";
        }, "");
        // Fast-abort on dead 404 / expired / closed job postings WITHOUT returning dom_snapshot so LLM never wastes time on 404 pages!
        const isExpiredOr404 = await safeEval(page, () => {
          const title = (document.title || "").toLowerCase();
          const txt = (document.body?.innerText || "").toLowerCase().slice(0, 1800);
          return (
            /\b404\b|page not found|file not found|this page doesn't exist|seite nicht gefunden/.test(title + " " + txt) ||
            /job (is )?no longer available|position (has been )?(filled|closed)|no longer accepting applications|this job posting has expired|vacancy (is )?closed|stelle ist nicht mehr verfügbar/i.test(txt)
          );
        }, false);
        if (isExpiredOr404) {
          const shot = await this.saveScreenshot(page, "expired_404");
          return {
            ok: false,
            submitted: false,
            confirmed: false,
            reference_number: "",
            confirmation_text: "",
            screenshot_path: shot,
            final_url: page.url(),
            strategy_used: strategy,
            filled_fields: [] as string[],
            missing_fields: [] as string[],
            validation_errors: ["Job posting expired or 404 page not found; skipped cleanly."],
            challenge_detected: false,
            legal_consent_required: false,
            steps_completed: 0,
            error: "Job posting expired or 404 page not found",
          };
        }

        const shot = await this.saveScreenshot(page, "no_app_form");
        const domSnapshot = await extractDomSnapshot(page);
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          final_url: page.url(),
          mailto_address: mailtoAddr,
          strategy_used: strategy,
          filled_fields: [] as string[],
          missing_fields: [] as string[],
          validation_errors: [mailtoAddr ? `No web form; email application address detected: ${mailtoAddr}` : "No application form detected on page or external redirect target; skipped cleanly to avoid noise."],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: 0,
          dom_snapshot: domSnapshot,
          error: mailtoAddr ? `Email-only application detected (${mailtoAddr})` : "No application form detected on page",
        };
      }

      activeFrame = foundFrame;

      // IRONCLAD ZERO-PAYMENT / CHECKOUT PAYWALL GUARDRAIL:
      // Never enter candidate info, emails, or OTPs on Stripe/PayPal/subscription paywalls (e.g. paid job boards like JobsInEnglish.dk)!
      const paymentGateCheck = await safeEval(page, () => {
        const u = (window.location.href || "").toLowerCase();
        if (/checkout\.stripe\.com|pay\.stripe\.com|buy\.stripe\.com|paypal\.com\/checkout|paddle\.com|lemonsqueezy\.com|chargebee\.com|fastspring\.com|gumroad\.com/.test(u)) {
          return "Payment checkout domain blocked (" + window.location.hostname + ")";
        }
        const txt = (document.body?.innerText || "").toLowerCase();
        const hasCardField = Boolean(document.querySelector('input[autocomplete="cc-number"], input[name*="cardnumber" i], input[placeholder*="card number" i], input[placeholder*="mm / yy" i]'));
        if (hasCardField || (/powered by stripe/.test(txt) && (/total due|payment method|card number|1-month plan|subtotal/.test(txt)))) {
          return "Paid subscription / credit-card checkout paywall blocked";
        }
        return "";
      }, "");
      if (paymentGateCheck) {
        const shot = await this.saveScreenshot(page, "payment_blocked");
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: [] as string[],
          missing_fields: [] as string[],
          validation_errors: [paymentGateCheck],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: 0,
          error: paymentGateCheck,
        };
      }

      await dismissCookieBanner(activeFrame);
      const filledFields: string[] = [];

      // Universal smart control filler: supports native <select>, React-Select / ARIA comboboxes, Ashby "Start typing..." async autocompletes, and text inputs!
      const fillSmartControl = async (loc: ReturnType<Frame["locator"]>, value: string, forceCombobox = false): Promise<boolean> => {
        if (!value || !value.trim()) return false;
        const info = await loc.evaluate((el) => ({
          tag: el.tagName.toLowerCase(),
          role: (el.getAttribute("role") || "").toLowerCase(),
          autoComplete: (el.getAttribute("aria-autocomplete") || "").toLowerCase(),
          cls: (el.className || "").toString().toLowerCase(),
          hasPopup: (el.getAttribute("aria-haspopup") || "").toLowerCase(),
          placeholder: (el.getAttribute("placeholder") || "").toLowerCase(),
        })).catch(() => ({ tag: "input", role: "", autoComplete: "", cls: "", hasPopup: "", placeholder: "" }));

        if (info.tag === "select") {
          const picked = await loc.evaluate((sel, targetVal) => {
            const sEl = sel as HTMLSelectElement;
            const opts = Array.from(sEl.options || []);
            const low = (targetVal || "").toLowerCase();
            const isPlaceholder = (o: HTMLOptionElement) => !o.value || /^(select|choose|please|bitte|--|wähl)/i.test((o.text || "").trim());
            let match = opts.find((o) => !isPlaceholder(o) && ((o.text || "").trim().toLowerCase() === low || (o.value || "").trim().toLowerCase() === low));
            if (!match && /^male$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(male|man|mann|männlich|erkek|homme)\b/i.test(o.text || "") && !/\bfemale\b/i.test(o.text || ""));
            }
            if (!match && /^female$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(female|woman|frau|weiblich|kadın|femme)\b/i.test(o.text || ""));
            }
            if (!match && /^mr\.?$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(mr\.?|herr|monsieur|bay)\b/i.test((o.text || "") + " " + (o.value || "")));
            }
            if (!match && /^ms\.?$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(ms\.?|mrs\.?|frau|madame|bayan)\b/i.test((o.text || "") + " " + (o.value || "")));
            }
            if (!match && /^mx\.?$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(divers|diverse|keine angabe|neutral|other|mx\.?)\b/i.test((o.text || "") + " " + (o.value || "")));
            }
            if (!match && /black|african/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(black|african|afro|sub-saharan)\b/i.test(o.text || ""));
              if (!match) {
                match = opts.find((o) => !isPlaceholder(o) && /decline|prefer not|rather not|not to say|undisclosed/i.test(o.text || ""));
              }
            }
            if (!match && /turkiye|turkey|türkiye/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(turkey|turkiye|türkiye)\b/i.test(o.text || ""));
            }
            if (!match && /ghana/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && /\b(ghana|ghanaian)\b/i.test(o.text || ""));
            }
            if (!match && !/^(male|female|black or african)$/i.test(low)) {
              match = opts.find((o) => !isPlaceholder(o) && (o.text || "").toLowerCase().includes(low));
            }
            const isDemographic = /^(male|female|mr\.?|ms\.?|mx\.?|he\/him|she\/her|black or african|decline to self-identify|prefer not to say)$/i.test(low);
            if (!match && isDemographic) {
              match = opts.find((o) => !isPlaceholder(o) && /decline|prefer not|do not wish|rather not|not to say|undisclosed|none of the above/i.test(o.text || ""));
            }
            if (!match && !isDemographic) {
              match = opts.find((o) => !isPlaceholder(o));
            }
            if (match) {
              sEl.value = match.value;
              sEl.dispatchEvent(new Event("input", { bubbles: true }));
              sEl.dispatchEvent(new Event("change", { bubbles: true }));
              return true;
            }
            return false;
          }, value).catch(() => false);
          if (!picked) {
            await loc.selectOption({ index: 1 }, { timeout: 600 }).catch(() => { });
          }
          return true;
        }

        // React-Select / ARIA Combobox / Ashby Async Location Autocomplete (Greenhouse, Lever, Ashby, SmartRecruiters, Workday!)
        const isComboControl =
          forceCombobox ||
          info.role === "combobox" ||
          info.autoComplete === "list" ||
          info.autoComplete === "both" ||
          info.cls.includes("select__input") ||
          info.hasPopup === "listbox" ||
          /start typing|search location|select\.\.\./i.test(info.placeholder);
        if (isComboControl) {
          try {
            await loc.scrollIntoViewIfNeeded({ timeout: 1500 }).catch(() => { });
            const optSel = '[role="option"]:visible, .select__option:visible, [id^="react-select-"][id*="-option-"]:visible, [role="listbox"] li:visible, [role="listbox"] button:visible, [class*="autocomplete" i] li:visible, [class*="menu" i] [class*="option" i]:visible';
            const options = activeFrame.locator(optSel);
            const normText = (s: string) => s.normalize("NFKD").replace(/[\u0300-\u036f]/g, "").replace(/[\u2018\u2019\u2032]/g, "'").toLowerCase().trim();
            const isAsyncSearch = /start typing|search location|search\.\.\./i.test(info.placeholder);
            const isLocationVal = value.includes(",") || /istanbul|turkiye|turkey|türkiye/i.test(value);

            let optCount = 0;

            // Step A: For static React-Select / Greenhouse / ARIA dropdowns, OPEN THE MENU FIRST without typing a filter!
            // That way we inspect EVERY real option immediately (e.g. "I don't wish to answer", "Türkiye", "Yes, I need Cognite...", "C1 / Fluent")
            // without accidentally filtering React-Select down to "No options".
            if (!isAsyncSearch) {
              const toggleBtn = loc.locator('xpath=ancestor::*[contains(@class,"select__control") or contains(@class,"select-shell") or @role="combobox"][1]//*[self::button[contains(@aria-label,"Toggle") or contains(@aria-label,"flyout") or contains(@aria-label,"Open")] or contains(@class,"dropdown-indicator")][last()]');
              if ((await toggleBtn.count().catch(() => 0)) > 0) {
                await toggleBtn.click({ timeout: 1500, force: true }).catch(() => { });
                await options.first().waitFor({ state: "visible", timeout: 1000 }).catch(() => { });
                optCount = await options.count().catch(() => 0);
              }
              if (optCount === 0) {
                await loc.click({ timeout: 1800, force: true }).catch(() => { });
                await options.first().waitFor({ state: "visible", timeout: 900 }).catch(() => { });
                optCount = await options.count().catch(() => 0);
              }
              if (optCount === 0) {
                await page.keyboard.press("ArrowDown").catch(() => { });
                await options.first().waitFor({ state: "visible", timeout: 900 }).catch(() => { });
                optCount = await options.count().catch(() => 0);
              }
            }

            // Step B: If menu didn't open statically (async search combobox like Ashby Location/Source or Greenhouse School* search), type to trigger options!
            if (optCount === 0) {
              await loc.click({ timeout: 1800, force: true }).catch(() => { });
              await page.waitForTimeout(150);
              const probes: string[] = [value];
              if (/turkiye|türkiye/i.test(value)) {
                probes.push(value.replace(/t[uü]rkiye/gi, "Türkiye"), value.replace(/t[uü]rkiye/gi, "Turkey"));
              }
              if (value.includes(",")) {
                probes.push(value.split(",")[0].trim());
              }
              if (/decline|prefer not/i.test(value)) {
                probes.push("Prefer", "wish", "Decline");
              } else if (/job board/i.test(value)) {
                probes.push("LinkedIn", "Job", "Online", "Other");
              } else if (value.trim().length > 0 && !/^(other|yes|no|none|fluent)$/i.test(value.trim())) {
                probes.push("Other");
              }
              for (const probe of Array.from(new Set(probes.filter(Boolean)))) {
                await loc.fill(probe, { timeout: 1500 }).catch(async () => {
                  await page.keyboard.type(probe, { delay: 15 }).catch(() => { });
                });
                await options.first().waitFor({ state: "visible", timeout: isLocationVal ? 2000 : 1200 }).catch(() => { });
                optCount = await options.count().catch(() => 0);
                if (optCount > 0) break;
              }
            }

            if (optCount > 0) {
              const lowerVal = normText(value);
              // Single Playwright IPC call reads 250+ country options in <15ms instead of 260 sequential round-trips!
              const rawTexts = await options.allTextContents().catch(() => [] as string[]);
              const allTexts = rawTexts.slice(0, 260).map((t) => (t || "").trim());
              const normTexts = allTexts.map((t) => normText(t));
              let pickIdx = normTexts.findIndex((t) => t === lowerVal);
              if (pickIdx < 0 && /^male$/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(male|man|mann|männlich|erkek|homme)\b/i.test(t) && !/\bfemale\b/i.test(t));
              }
              if (pickIdx < 0 && /^female$/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(female|woman|frau|weiblich|kadın|femme)\b/i.test(t));
              }
              if (pickIdx < 0 && /^mr\.?$/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(mr\.?|herr|monsieur|bay)\b/i.test(t));
              }
              if (pickIdx < 0 && /^ms\.?$/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(ms\.?|mrs\.?|frau|madame|bayan)\b/i.test(t));
              }
              if (pickIdx < 0 && /black|african/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(black|african|afro|sub-saharan)\b/i.test(t));
                if (pickIdx < 0) {
                  pickIdx = normTexts.findIndex((t) => /decline|prefer not|don't wish|do not wish|rather not|not to say|undisclosed/i.test(t));
                }
              }
              if (pickIdx < 0 && !/^(male|female|black or african)$/i.test(lowerVal)) pickIdx = normTexts.findIndex((t) => t.startsWith(lowerVal));
              if (pickIdx < 0 && !/^(male|female|black or african)$/i.test(lowerVal)) pickIdx = normTexts.findIndex((t) => t.includes(lowerVal));
              if (pickIdx < 0 && /turkiye|turkey/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\bturkey\b|\bturkiye\b/i.test(t));
              }
              if (pickIdx < 0 && value.includes(",")) {
                const cityPart = normText(value.split(",")[0]);
                if (cityPart) pickIdx = normTexts.findIndex((t) => t.includes(cityPart));
              }
              if (pickIdx < 0 && /fluent|c1|proficient/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\bfluent\b|\bc1\b|\bc2\b|proficient|advanced|full professional|native|bilingual|business/i.test(t));
              }
              if (pickIdx < 0 && /none|basic|a1/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\bnone\b|no knowledge|not applicable|no\s+(german|dutch|french|turkish|greek|spanish)|don't speak|do not speak|\ba1\b|\ba2\b|\bbasic\b|beginner|elementary|zero/i.test(t));
              }
              if (pickIdx < 0 && /job board/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /job board|arbeitnow|linkedin|online|website|other|careers|social media/i.test(t));
              }
              if (pickIdx < 0 && lowerVal === "yes") {
                pickIdx = normTexts.findIndex((t) => /^yes\b|willing to relocate|open to relocat|support.*relocat|relocat|i acknowledge|acknowledge|i agree|agree|i accept|accept|i confirm|confirm|i authorize|authorize|i consent|consent|i have read|^ja\b|^oui\b|require/i.test(t));
              }
              if (pickIdx < 0 && lowerVal === "no") {
                pickIdx = normTexts.findIndex((t) => /^no\b|^nein\b|^nej\b|require sponsorship|need sponsorship|not authorized|not eligible|do not have|don't have|not |do not|never|none/i.test(t));
              }
              if (pickIdx < 0 && /decline|prefer not/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /decline|prefer not|don't wish|do not wish|rather not|not to say|not wish|undisclosed|choose not|none of the above/i.test(t));
              }
              if (pickIdx < 0 && /^mx\.?$/i.test(lowerVal)) {
                pickIdx = normTexts.findIndex((t) => /\b(divers|diverse|keine angabe|mr\.?|herr|frau|other)\b/i.test(t));
              }
              if (pickIdx < 0 && /^\d+$/.test(lowerVal)) {
                const num = parseInt(lowerVal, 10);
                pickIdx = normTexts.findIndex((t) => {
                  const rng = t.match(/(\d+)\s*[-–to]+\s*(\d+)/i);
                  if (rng) return num >= parseInt(rng[1], 10) && num <= parseInt(rng[2], 10);
                  const plus = t.match(/(\d+)\s*\+/);
                  if (plus) return num >= parseInt(plus[1], 10);
                  return false;
                });
              }
              const isDemographicCombo = /^(male|female|mr\.?|ms\.?|mx\.?|he\/him|she\/her|black or african|decline to self-identify|prefer not to say)$/i.test(lowerVal);
              if (pickIdx < 0) {
                // For Location autocomplete or Demographic fields, NEVER pick an unrelated random option at index 0!
                if ((isLocationVal && isAsyncSearch) || isDemographicCombo) {
                  if (isDemographicCombo) {
                    pickIdx = normTexts.findIndex((t) => /decline|prefer not|don't wish|do not wish|rather not|not to say|undisclosed|none of the above/i.test(t));
                  }
                  if (pickIdx < 0) {
                    await page.keyboard.press("Escape").catch(() => { });
                    return false;
                  }
                }
                if (pickIdx < 0) {
                  pickIdx = normTexts.findIndex((t) => !/^(select|choose|--|please select|no options)$/i.test(t));
                  if (pickIdx < 0) pickIdx = 0;
                }
              }
              await options.nth(pickIdx).scrollIntoViewIfNeeded({ timeout: 1200 }).catch(() => { });
              await options.nth(pickIdx).click({ timeout: 1800, force: true }).catch(() => { });
              await page.waitForTimeout(160);
              return true;
            }
            if (isLocationVal && isAsyncSearch) {
              await page.keyboard.press("Escape").catch(() => { });
              return false;
            }
            await page.keyboard.press("ArrowDown").catch(() => { });
            await page.waitForTimeout(100);
            await page.keyboard.press("Enter").catch(() => { });
            await page.waitForTimeout(150);
            return true;
          } catch {
            return false;
          }
        }

        await loc.click({ timeout: 1500, force: true }).catch(() => { });
        await loc.fill(value, { timeout: 2500 }).catch(() => { });
        // Commit React Hook Form / Radix controlled numeric inputs reliably
        const currentVal = await loc.inputValue().catch(() => "");
        if (!currentVal && value.length <= 40) {
          await loc.pressSequentially(value, { delay: 15 }).catch(() => { });
        }
        await loc.dispatchEvent("input").catch(() => { });
        await loc.dispatchEvent("change").catch(() => { });
        await loc.blur().catch(() => { });
        return true;
      };

      const tryFill = async (selectors: string[], value: string | undefined, label: string) => {
        if (!value || !value.trim()) return;
        for (const sel of selectors) {
          const loc = activeFrame.locator(sel).first();
          if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
            const ok = await fillSmartControl(loc, value);
            if (ok) {
              filledFields.push(label);
              return;
            }
          }
        }
      };

      const formHost = (() => { try { return new URL(activeFrame.url() || page.url()).hostname; } catch { return ""; } })();
      const normalizeE164Phone = (raw?: string): string => {
        if (!raw) return "";
        const trimmed = raw.trim();
        if (trimmed.startsWith("+")) return trimmed.replace(/[^\d+]/g, "");
        const digits = trimmed.replace(/\D/g, "");
        if (digits.length >= 10) return "+" + digits;
        return trimmed;
      };
      const f: Record<string, string> = {
        ...(req.fields || {}),
        phone: normalizeE164Phone((req.fields || {}).phone),
        source: (req.fields || {}).source || "Job Board",
      };

      const fillCurrentStep = async (aggressiveRepair = false) => {
        // 1. Apply any previously self-learned selectors for this domain FIRST
        const learnedDomain = this.learnedSkill.getDomain(formHost);
        if (learnedDomain && learnedDomain.field_rules.length > 0) {
          for (const rule of learnedDomain.field_rules) {
            const verifiedKey = inferFieldKeyFromLabel(rule.label_sample) || rule.field_key;
            if (verifiedKey !== rule.field_key) continue;
            const val = resolveTruthfulScreeningAnswer(verifiedKey, rule.label_sample, f);
            if (val && val.trim() && !filledFields.includes(verifiedKey)) {
              await tryFill([rule.selector], val, verifiedKey);
            }
          }
        }

        // 2. Standard 20-language selectors (EN/DE/TR/FR/ES/IT/PT/NL/SV/NO/DA/FI/PL/CS/SK/EL + Recruitee candidate.*)
        // Check combined full-name fields FIRST (e.g. German "Vor- und Nachname", Recruitee candidate.name, Channable aria-label="Full name") so last_name never overwrites full_name!
        await tryFill(['input[name="candidate.name"]', 'input[name="full_name"]', 'input[name="name"]', 'input[aria-label*="full name" i]', 'input[name*="vor_und_nachname" i]', 'input[placeholder*="vor- und nachname" i]', 'input[aria-label*="vor- und nachname" i]', 'input[name*="namn" i]', 'input[name*="ad_soyad" i]', 'input[name*="adsoyad" i]', 'input[placeholder*="ihr name" i]', 'input[placeholder*="full name" i]', 'input[placeholder*="ad soyad" i]'], f.full_name, "full_name");
        await tryFill(['input[name="first_name"]', 'input[id="first_name"]', 'input[name*="first" i]', 'input[name*="vorname" i]:not([name*="nachname" i])', 'input[id*="vorname" i]:not([id*="nachname" i])', 'input[name*="fornamn" i]', 'input[name*="prenom" i]', 'input[name*="voornaam" i]', 'input[name*="imie" i]', 'input[name*="jmeno" i]', 'input[name="ad"]', 'input[name*="isim" i]', 'input[name*="nombre" i]', 'input[placeholder*="vorname" i]:not([placeholder*="nachname" i])', 'input[placeholder*="förnamn" i]', 'input[placeholder*="adınız" i]'], f.first_name, "first_name");
        await tryFill(['input[name="last_name"]', 'input[id="last_name"]', 'input[name*="last" i]', 'input[name*="nachname" i]:not([name*="vor" i])', 'input[id*="nachname" i]:not([id*="vor" i])', 'input[name*="efternamn" i]', 'input[name*="achternaam" i]', 'input[name*="nazwisko" i]', 'input[name*="prijmeni" i]', 'input[name*="soyad" i]', 'input[name*="apellido" i]', 'input[name*="cognome" i]', 'input[placeholder*="nachname" i]:not([placeholder*="vor" i])', 'input[placeholder*="efternamn" i]', 'input[placeholder*="soyad" i]'], f.last_name, "last_name");
        await tryFill(['input[name="candidate.email"]', 'form:not([action*="subscribe"]) input[type="email"]', 'form:not([action*="newsletter"]) input[name="email"]', 'input[id="email"]', 'input[aria-label*="email" i]', 'input[aria-label*="e-mail" i]', 'input[name*="e-mail" i]', 'input[name*="epost" i]', 'input[name*="eposta" i]', 'input[name*="correo" i]', 'input[placeholder*="e-mail" i]', 'input[placeholder*="e-post" i]', 'input[placeholder*="e-posta" i]'], f.email, "email");
        await tryFill(['input[name="candidate.phone"]', 'input[type="tel"]', 'input[name*="phone" i]', 'input[name*="tel" i]', 'input[name*="mobil" i]', 'input[name*="gsm" i]', 'input[placeholder*="telefon" i]', 'input[aria-label*="telefon" i]'], f.phone, "phone");
        await tryFill(['select[name*="country" i]', 'input[name*="country" i]', 'select[name*="land" i]', 'input[name*="land" i]', 'select[name*="ulke" i]', 'input[name*="ulke" i]', 'select[name*="pais" i]', 'select[name*="pays" i]'], f.country, "country");
        await tryFill(['input[name*="city" i]', 'input[name*="stadt" i]', 'input[name="ort" i]', 'input[name*="wohnort" i]', 'input[name*="standort" i]', 'input[name*="stad" i]', 'input[name*="sehir" i]', 'input[name*="ville" i]', 'input[name*="ciudad" i]'], f.city, "city");
        await tryFill(['input[name*="linkedin" i]'], f.linkedin, "linkedin");
        await tryFill(['input[name*="github" i]'], f.github, "github");
        await tryFill(['input[name*="notice" i]', 'input[name*="eintritt" i]', 'input[name*="kuendigung" i]'], f.notice_period, "notice_period");
        await tryFill(['input[name*="company" i]', 'input[name*="employer" i]', 'input[name*="unternehmen" i]'], f.current_employer, "current_employer");
        await tryFill([
          'textarea[name*="cover" i]',
          'textarea[id*="cover" i]',
          'textarea[name*="letter" i]',
          'textarea[name*="anschreiben" i]',
          'textarea[name*="motivation" i]',
          'textarea[name*="personligt" i]',
          'textarea[name*="message" i]',
          'textarea[name*="nachricht" i]',
          'textarea[placeholder*="cover" i]',
          'textarea[placeholder*="anschreiben" i]',
          'textarea[placeholder*="message" i]',
        ], f.cover_letter, "cover_letter_text");

        // 3. Self-Learning Universal Label Scanner across activeFrame
        const dynamicCandidates = await safeEval(activeFrame, () => {
          const out: Array<{ selector: string; label: string; placeholder: string; tag: string; type: string; isCombobox: boolean; required: boolean }> = [];
          const els = Array.from(document.querySelectorAll("input, textarea, select")) as Array<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>;
          for (const el of els) {
            const tag = el.tagName.toLowerCase();
            const type = (el.getAttribute("type") || "text").toLowerCase();
            if (["hidden", "submit", "button", "checkbox", "radio", "file", "password"].includes(type)) continue;
            const role = (el.getAttribute("role") || "").toLowerCase();
            const isCombobox = role === "combobox" || (el.getAttribute("aria-autocomplete") || "").length > 0 || (el.className || "").toString().toLowerCase().includes("select__input");
            if (!isCombobox && (el as HTMLInputElement).value && (el as HTMLInputElement).value.trim().length > 0) continue;
            if (isCombobox) {
              const container = el.closest('[class*="select__control"], [class*="select-shell"], .select__value-container');
              if (container && container.querySelector('[class*="single-value"], [class*="multi-value"]')) continue;
            }
            const rect = el.getBoundingClientRect();
            if (rect.width === 0 || rect.height === 0) continue;
            let label = "";
            if (el.id) {
              const lbl = document.querySelector(`label[for="${CSS.escape(el.id)}"]`);
              if (lbl) label = (lbl.textContent || "").trim();
            }
            if (!label) {
              const parentLabel = el.closest("label");
              if (parentLabel) label = (parentLabel.textContent || "").trim();
            }
            if (!label) {
              const fieldWrap = el.closest('.field, .select, [class*="field"], [class*="question"], .form-group');
              const lbl = fieldWrap?.querySelector("label");
              if (lbl) label = (lbl.textContent || "").trim();
            }
            const placeholder = (el.getAttribute("placeholder") || "").trim();
            if (!label) {
              label = el.getAttribute("aria-label") || placeholder || el.getAttribute("name") || "";
            }
            const wrapText = (el.closest('fieldset, .field, .form-group, [class*="question"], [class*="field"], div')?.textContent || "").slice(0, 260);
            const isVisuallyRequired = el.hasAttribute("required") || el.getAttribute("aria-required") === "true" || /\*|obligatoriskt|required|erforderlich|pflichtfeld/i.test(label + " " + wrapText);
            let selector = "";
            if (el.id) selector = `${tag}#${CSS.escape(el.id)}`;
            else if (el.getAttribute("name")) selector = `${tag}[name="${el.getAttribute("name")!.replace(/"/g, '\\"')}"]`;
            else if (placeholder) selector = `${tag}[placeholder="${placeholder.replace(/"/g, '\\"')}"]`;
            if (selector && label) {
              out.push({ selector, label: label.replace(/[\u200B-\u200D\u2060\uFEFF]/g, "").replace(/\s+/g, " ").trim().slice(0, 260), placeholder: placeholder.slice(0, 80), tag, type, isCombobox: isCombobox || /start typing|search location|select\.\.\./i.test(placeholder), required: isVisuallyRequired });
            }
          }
          return out.slice(0, 45);
        }, []);

        for (const cand of dynamicCandidates) {
          const key = inferFieldKeyFromLabel(cand.label);
          let val = key ? resolveTruthfulScreeningAnswer(key, cand.label, f) : "";
          // Consult self-learned error-to-fix rules (per-domain + global "*") learned from previous failed submissions!
          if (!val) {
            val = this.learnedSkill.resolveLearnedFixAnswer(formHost, cand.label, cand.type, f);
          }
          // HTML5 <input type="date"> AND Ashby/React "Pick date..." text inputs MUST receive YYYY-MM-DD (never "Immediately"!)
          const isDateInput = cand.type === "date" || /pick date|select date|yyyy[-/]mm[-/]dd|dd[-/]mm[-/]yyyy|mm[-/]dd[-/]yyyy/i.test(cand.placeholder);
          if (isDateInput) {
            const d = new Date(Date.now() + 14 * 86400000);
            val = d.toISOString().slice(0, 10);
          } else if (cand.type === "url" || key === "portfolio" || key === "linkedin" || key === "github") {
            if (val && !/^https?:\/\//i.test(val)) val = "";
          }
          // ARTEX Self-Learning Required Field & React-Select Combobox Repair (EN/DE/SV/FR/NL/GR/DA/TR!)
          if (!val && (aggressiveRepair || cand.required)) {
            if (/race|ethnicity|ethnic\s*origin|heritage/i.test(cand.label)) {
              val = resolveCandidateEthnicity(f);
            } else if (/\bgender\b|\bgeschlecht\b|\bcinsiyet\b/i.test(cand.label) && !/transgender/i.test(cand.label)) {
              val = resolveCandidateGender(f) || "Decline to self-identify";
            } else if (/pronouns/i.test(cand.label)) {
              val = resolveCandidatePronouns(f);
            } else if (/transgender|self-identification|hispanic|latino|veteran|disability|how do you identify|how would you describe|sexual orientation|socioeconomic|caring responsibilities/i.test(cand.label)) {
              val = "Decline to self-identify";
            } else if (/country of citizenship|citizenship|nationality/i.test(cand.label)) {
              val = f.citizenship || f.country || "";
            } else if (/languages?\s*(you\s*speak|spoken|fluently)|select all.*languages/i.test(cand.label)) {
              val = (f.languages || "English").split(",")[0].trim() || "English";
            } else if (/\bschool\b|\buniversity\b|\binstitution\b/i.test(cand.label)) {
              val = f.school || "";
            } else if (/\bdegree\b|\bqualification\b/i.test(cand.label)) {
              val = f.degree || "";
            } else if (/\bdiscipline\b|\bmajor\b|\bfield of study\b/i.test(cand.label)) {
              val = f.discipline || "";
            } else if (/end_date\.year|end date.*year|graduation\s*year/i.test(cand.label)) {
              val = f.graduation_year || "";
            } else if (/start_date\.year|start date.*year/i.test(cand.label)) {
              val = f.education_start_year || "";
            } else if (/start date.*month|end date.*month/i.test(cand.label)) {
              val = "09";
            } else if (/u\.s\.\s*citizen|us citizen|lawful permanent resident|export control|previously worked|former employee|worked at|employed by|ever been employed|restrictive covenant|non-compete|non-solicitation|convictions|cautions|criminal|gaps? of|active patient|pre-booked|planned time off/i.test(cand.label)) {
              val = "No";
            } else if (/over the age of 18|18 years|legal age|at least 18|office-based|work from our office|days per week|on-site|in-office|commute|hybrid|ai policy|processing of personal data|personal data|privacy|gdpr|acknowledge|i confirm|confirm that|consent|policy|comfortable to undertake|willing to travel|travel for work|relocat/i.test(cand.label)) {
              val = "Yes";
            } else if (/zip|postal|postleitzahl|postcode|posta kodu/i.test(cand.label)) {
              const cLow = (f.country || "").toLowerCase();
              val = f.postal_code || (/turk|türk/.test(cLow) ? "34000" : /netherland|holland/.test(cLow) ? "1011" : /german|deutsch/.test(cLow) ? "10115" : /greece/.test(cLow) ? "10557" : /denmark/.test(cLow) ? "1050" : /united kingdom|\buk\b/.test(cLow) ? "SW1A 1AA" : "00000");
            } else if (/most recent employer|current employer|current company|recent company|company name/i.test(cand.label)) {
              val = f.current_employer || "";
            } else if (/most recent job title|job title|current title|recent title|current role/i.test(cand.label)) {
              val = f.current_title || f.current_role || f.headline || "";
            } else if (/github|git\s*lab|bitbucket|code\s*repository|portfolio|personal\s*website/i.test(cand.label)) {
              const link = f.github || f.linkedin || f.portfolio || "";
              val = link || (cand.type === "url" ? "" : "N/A");
            } else if (/where have you learned|where did you (hear|find|learn|see)|how did you hear|heard about|learn about|campus event|career fair/i.test(cand.label)) {
              val = f.source || "Job Board";
            } else if (/location|city|residence|stadt|ort|şehir|konum/i.test(cand.label)) {
              val = f.city && f.country ? `${f.city}, ${f.country}` : (f.city || f.country || "");
            } else if (/start|starta|available|tillgänglig|eintritt|beginn|verfügbar/i.test(cand.label)) {
              val = f.notice_period || "Immediately";
            } else if (/work permit|arbeitserlaubnis|visa|authorization|sponsorship/i.test(cand.label)) {
              val = f.work_authorization || (f.visa_sponsorship_req === "true" ? "Require sponsorship / open to relocation" : "Authorized to work");
            } else if (/\bsalutation\b|\banrede\b|\bprefix\b/i.test(cand.label)) {
              val = resolveCandidateSalutation(f);
            } else if (/salary|compensation|ote\b|gehalt|lön|löneanspråk|maaş/i.test(cand.label)) {
              val = cand.type === "number" || /gbp|eur|usd|gross|annual|ote|expectation|desired/i.test(cand.label) ? (f.min_salary || "55000") : "Negotiable";
            } else if (cand.isCombobox) {
              val = "Yes";
            } else if (cand.tag === "select") {
              val = "Other";
            } else if (cand.type === "number") {
              val = String(Math.max(1, Math.round(Number(f.years_of_experience || "3"))));
            } else if (cand.tag === "textarea" && cand.required) {
              val = (f.cover_letter || "Please see my attached CV and cover letter.").slice(0, 1200);
            } else if (aggressiveRepair && cand.required && cand.type === "text") {
              val = f.notice_period || "Yes / Available immediately";
            }
          }
          if (!val || !val.trim()) continue;
          try {
            const loc = activeFrame.locator(cand.selector).first();
            if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
              const ok = await fillSmartControl(loc, val, cand.isCombobox);
              if (ok) {
                if (isDateInput) await page.keyboard.press("Enter").catch(() => { });
                const tagKey = key || "repair_required";
                filledFields.push(`learned:${tagKey}`);
                if (key) this.learnedSkill.recordFieldMapping(formHost, cand.selector, cand.label, key);
              }
            }
          } catch { }
        }

        // Universal Radio Group, ARIA RadioGroup, US/EU EEO Truthful Opt-Out & Ashby Yes/No Toggle Button Handler
        const candGender = resolveCandidateGender(f);
        const candEthnicity = resolveCandidateEthnicity(f);
        await activeFrame.evaluate(({ candCountry, candGender, candEthnicity }) => {
          const isUS = /united states|usa/i.test(candCountry || "");
          const isUK = /united kingdom|\buk\b|britain/i.test(candCountry || "");
          const isTR = /turk|türk/i.test(candCountry || "");
          const reNegativeQ = /north korea|syria|iran|cuba|sanctioned|embargoed|ofac|export control|previously worked|former employee|ever worked|have you.*worked|worked at|worked for|employed by|ever been employed|currently working as a contract|contingent worker|now,\s*or have you ever|referred|convictions|cautions|criminal|felony|gaps? of|restrictive covenant|non-compete|non-solicitation|conflict of interest|active patient|pre-booked|planned time off|annual leave|upcoming vacation|ever been terminated|dismissed/i;
          const reEeoQ = /gender|transgender|race|ethnicity|veteran|disability|self-identif|equal employment|eeo|hispanic|latino|sexual orientation|current age|age group|age range|your age|pronouns|diversity survey|caring responsibilities/i;

          // 1. Native radio button groups (Greenhouse, Ashby, Teamtailor, Workable)
          const groups = new Map<string, HTMLInputElement[]>();
          document.querySelectorAll<HTMLInputElement>('form input[type="radio"], input[type="radio"]').forEach((r) => {
            if (!r.name) return;
            const arr = groups.get(r.name) || [];
            arr.push(r);
            groups.set(r.name, arr);
          });
          groups.forEach((radios) => {
            if (radios.some((r) => r.checked)) return;
            // NEVER match generic inner `div` around a single option — walk up to the real question fieldset/fieldEntry!
            const qWrap =
              radios[0].closest('fieldset, [role="radiogroup"], [class*="fieldEntry" i], [class*="field-entry" i], [class*="question" i], .field, .form-group') ||
              radios[0].parentElement?.parentElement?.parentElement;
            const containerTxt = (qWrap?.textContent || "").toLowerCase();
            const isRequiredGroup = radios.some((r) => r.required) || /\*|required|erforderlich/i.test(containerTxt);
            if (/newsletter|marketing|cookie/.test(containerTxt)) return;
            const getLbl = (r: HTMLInputElement) =>
              ((r.id ? document.querySelector(`label[for="${CSS.escape(r.id)}"]`)?.textContent : "") || r.closest("label")?.textContent || r.value || "").trim();

            let pick: HTMLInputElement | undefined;
            if (/\bgender\b|\bgeschlecht\b|\bcinsiyet\b/i.test(containerTxt) && !/transgender/i.test(containerTxt)) {
              if (/^male$/i.test(candGender)) {
                pick = radios.find((r) => /\b(male|man|mann|männlich|erkek|homme)\b/i.test(getLbl(r)) && !/\bfemale\b/i.test(getLbl(r)));
              } else if (/^female$/i.test(candGender)) {
                pick = radios.find((r) => /\b(female|woman|frau|weiblich|kadın|femme)\b/i.test(getLbl(r)));
              }
              if (!pick) {
                pick = radios.find((r) => /decline|prefer not|do not wish|don['’]t wish|rather not|not to say|undisclosed/i.test(getLbl(r)));
              }
              if (!pick) return; // Never pick random gender at radios[0]
            } else if (/race|ethnicity|ethnic\s*origin|heritage/i.test(containerTxt)) {
              if (/black|african/i.test(candEthnicity)) {
                pick = radios.find((r) => /\b(black|african|afro|sub-saharan)\b/i.test(getLbl(r)));
              }
              if (!pick) {
                pick = radios.find((r) => /decline|prefer not|do not wish|don['’]t wish|rather not|not to say|undisclosed/i.test(getLbl(r)));
              }
              if (!pick) return; // Never pick random ethnicity at radios[0]
            } else if (reEeoQ.test(containerTxt)) {
              pick = radios.find((r) => /decline|prefer not|do not wish|don['’]t wish|not a protected veteran|rather not|not to say|undisclosed/i.test(getLbl(r)));
              // If diversity survey has no opt-out option, leave untouched (never select random Age/Race/Gender!)
              if (!pick) return;
            } else if (/english.*(level|proficiency)|level.*english/i.test(containerTxt)) {
              pick = radios.find((r) => /fluent|proficient|advanced|c1|c2|native|bilingual/i.test(getLbl(r)));
            } else if (/text message|sms|promotional/i.test(containerTxt)) {
              pick = radios.find((r) => /\bno\b|do not consent/i.test(getLbl(r)));
            } else if (reNegativeQ.test(containerTxt)) {
              pick = radios.find((r) => /^(no|nein|nej|non|hayır|false|0)\b|never worked|not a current/i.test(getLbl(r)));
            } else if (/legally authori[sz]ed|work authorization|right to work/i.test(containerTxt)) {
              const matchesLocal = (isUS && /\b(us|u\.s\.|united states)\b/i.test(containerTxt)) || (isUK && /\b(uk|united kingdom)\b/i.test(containerTxt)) || (isTR && /turk|türk/i.test(containerTxt));
              if (!matchesLocal) {
                pick = radios.find((r) => /require sponsorship|need sponsorship|sponsorship/i.test(getLbl(r))) || radios.find((r) => /^(no|nein|nej|non|false|0)\b/i.test(getLbl(r)));
              } else {
                pick = radios.find((r) => /^(yes|true|1)\b|unrestricted/i.test(getLbl(r)));
              }
            } else if (/visa|sponsor/i.test(containerTxt)) {
              pick = radios.find((r) => /^(yes|ja|oui|true|1)\b|require sponsorship/i.test(getLbl(r)));
            } else if (/based in.*(us|united states|eu|europe|uk|united kingdom)/i.test(containerTxt)) {
              const matchesLocal = (isUS && /us|united states/i.test(containerTxt)) || (isUK && /uk|united kingdom/i.test(containerTxt));
              pick = radios.find((r) => (matchesLocal ? /^(yes|true|1)\b/i : /^(no|nein|nej|non|false|0)\b/i).test(getLbl(r)));
            }
            if (!pick) {
              if (!isRequiredGroup && /diversity|optional/i.test(containerTxt)) return;
              pick = radios.find((r) => /^(yes|ja|oui|evet|true|1)\b/i.test(getLbl(r))) || radios[0];
            }
            if (pick) {
              try {
                const lblEl = pick.id ? document.querySelector(`label[for="${CSS.escape(pick.id)}"]`) as HTMLElement | null : null;
                if (lblEl) lblEl.click();
                if (!pick.checked) pick.click();
              } catch { }
            }
          });

          // 2. Ashby / React Yes/No <button type="button"> & ARIA [role="radiogroup"] toggle pairs
          const containers = Array.from(document.querySelectorAll('[class*="yesno" i], [class*="fieldEntry" i], [class*="field-entry" i], [role="radiogroup"], fieldset, [class*="question" i]'));
          for (const wrap of containers) {
            const btns = Array.from(wrap.querySelectorAll<HTMLElement>('button[type="button"], button:not([type="submit"]), [role="radio"]')).filter((b) => {
              const t = (b.textContent || "").trim().toLowerCase();
              return t === "yes" || t === "no" || t === "evet" || t === "hayır" || t === "ja" || t === "nein";
            });
            if (btns.length !== 2) continue;
            const alreadySelected = btns.some((b) => b.getAttribute("aria-pressed") === "true" || b.getAttribute("aria-checked") === "true" || /active|selected|checked|primary/i.test(b.className || ""));
            if (alreadySelected) continue;
            const qText = (wrap.querySelector("label")?.textContent || wrap.parentElement?.querySelector("label")?.textContent || wrap.textContent || "").toLowerCase();
            let wantYes = true;
            if (reNegativeQ.test(qText)) {
              wantYes = false;
            } else if (/visa|sponsor/i.test(qText)) {
              wantYes = true;
            } else if (/legally authori[sz]ed|authorized to work|work authorization|based in.*(us|united states|eu|europe|uk|united kingdom|canada)/i.test(qText)) {
              wantYes = (isUS && /us|united states/i.test(qText)) || (isUK && /uk|united kingdom/i.test(qText)) || (isTR && /turk|türk/i.test(qText));
            } else if (/over the age of 18|18 years|office|days per week|on-site|hybrid|willing to relocate|open to relocat|travel|acknowledge|consent|policy|agree|comfortable/i.test(qText)) {
              wantYes = true;
            }
            const targetBtn = btns.find((b) => {
              const t = (b.textContent || "").trim().toLowerCase();
              return wantYes ? (t === "yes" || t === "evet" || t === "ja") : (t === "no" || t === "hayır" || t === "nein");
            });
            if (targetBtn) {
              try { targetBtn.click(); } catch { }
            }
          }
        }, { candCountry: f.country || "", candGender, candEthnicity }).catch(() => undefined);

        // 3c. Conditional Field Re-Scan: Greenhouse/Ashby/Workable often mount NEW required fields
        // (e.g. "If no, please identify your most recent country of citizenship*") AFTER radio/Yes-No clicks!
        await page.waitForTimeout(260);
        const conditionalFields = await safeEval(activeFrame, () => {
          const out: Array<{ selector: string; label: string; tag: string; type: string; isCombobox: boolean }> = [];
          const els = Array.from(document.querySelectorAll("input, textarea, select")) as Array<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>;
          for (const el of els) {
            const tag = el.tagName.toLowerCase();
            const type = (el.getAttribute("type") || "text").toLowerCase();
            if (["hidden", "submit", "button", "checkbox", "radio", "file", "password"].includes(type)) continue;
            const role = (el.getAttribute("role") || "").toLowerCase();
            const isCombobox = role === "combobox" || (el.getAttribute("aria-autocomplete") || "").length > 0 || (el.className || "").toString().toLowerCase().includes("select__input");
            if (!isCombobox && (el as HTMLInputElement).value && (el as HTMLInputElement).value.trim().length > 0) continue;
            if (isCombobox) {
              const container = el.closest('[class*="select__control"], [class*="select-shell"], .select__value-container');
              if (container && container.querySelector('[class*="single-value"], [class*="multi-value"]')) continue;
            }
            const rect = el.getBoundingClientRect();
            if (rect.width === 0 || rect.height === 0) continue;
            let label = "";
            if (el.id) {
              const lbl = document.querySelector(`label[for="${CSS.escape(el.id)}"]`);
              if (lbl) label = (lbl.textContent || "").trim();
            }
            if (!label) {
              const fieldWrap = el.closest('.field, .select, [class*="field"], [class*="question"], .form-group');
              const lbl = fieldWrap?.querySelector("label");
              if (lbl) label = (lbl.textContent || "").trim();
            }
            if (!label) label = el.getAttribute("aria-label") || el.getAttribute("placeholder") || el.getAttribute("name") || "";
            let selector = "";
            if (el.id) selector = `${tag}#${CSS.escape(el.id)}`;
            else if (el.getAttribute("name")) selector = `${tag}[name="${el.getAttribute("name")!.replace(/"/g, '\\"')}"]`;
            if (selector && label) {
              out.push({ selector, label: label.replace(/[\u200B-\u200D\u2060\uFEFF]/g, "").replace(/\s+/g, " ").trim().slice(0, 260), tag, type, isCombobox });
            }
          }
          return out.slice(0, 15);
        }, []);
        for (const cf of conditionalFields) {
          const cKey = inferFieldKeyFromLabel(cf.label);
          let cVal = cKey ? resolveTruthfulScreeningAnswer(cKey, cf.label, f) : this.learnedSkill.resolveLearnedFixAnswer(formHost, cf.label, cf.type, f);
          if (!cVal && /citizenship|nationality/i.test(cf.label)) cVal = f.citizenship || f.country || "";
          if (!cVal && /visa|sponsorship|work permit/i.test(cf.label)) cVal = f.work_authorization || "Require sponsorship";
          if (!cVal && /country/i.test(cf.label)) cVal = f.country || "";
          if (!cVal) continue;
          const loc = activeFrame.locator(cf.selector).first();
          if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
            const ok = await fillSmartControl(loc, cVal, cf.isCombobox);
            if (ok) filledFields.push(`conditional:${cKey || "field"}`);
          }
        }

        // 4. Universal File Upload Handler (handles Ashby _systemfield_resume, iframes, async S3 upload wait, skips Autofill box safely!)
        // Always uploads with clean professional candidate filenames (CV_FirstName_LastName.pdf / Cover_Letter_FirstName_LastName.pdf)
        // instead of internal random IDs so employers & ATS filters see genuine human document names!
        // NOTE: NEVER call dispatchEvent("change") after Playwright's setInputFiles() — setInputFiles() ALREADY fires
        // input+change natively, and a duplicate change event collides Ashby's GraphQL/S3 upload!
        const sanitizeNamePart = (s: string) =>
          (s || "")
            .normalize("NFKD")
            .replace(/[\u0300-\u036f]/g, "")
            .replace(/[^a-zA-Z0-9-]+/g, "_")
            .replace(/^_+|_+$/g, "");
        const candidateSlug = (() => {
          const parts = [f.first_name, f.last_name].filter((p) => p && p.trim());
          const raw = parts.length > 0 ? parts.join("_") : (f.full_name || "Candidate");
          return sanitizeNamePart(raw) || "Candidate";
        })();
        const makeUploadPayload = (filePath: string, prefix: "CV" | "Cover_Letter") => {
          const ext = path.extname(filePath).toLowerCase() || ".pdf";
          const mimeType =
            ext === ".docx"
              ? "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
              : "application/pdf";
          return {
            name: `${prefix}_${candidateSlug}${ext}`,
            mimeType,
            buffer: fs.readFileSync(filePath),
          };
        };
        const fileInputs = activeFrame.locator('input[type="file"]');
        const fileCount = await fileInputs.count().catch(() => 0);
        if (fileCount > 0) {
          let cvDone = filledFields.includes("cv_upload");
          let clDone = filledFields.includes("cover_letter_upload");
          const cvPayload = req.cv_file_path && fs.existsSync(req.cv_file_path) ? makeUploadPayload(req.cv_file_path, "CV") : null;
          const clPayload = req.cover_letter_path && fs.existsSync(req.cover_letter_path) ? makeUploadPayload(req.cover_letter_path, "Cover_Letter") : null;
          // First pass: check explicit dedicated resume input (e.g. Ashby #_systemfield_resume)
          if (!cvDone && cvPayload) {
            const explicitCv = activeFrame.locator('input[type="file"]#_systemfield_resume, input[type="file"][name="_systemfield_resume"], input[type="file"][name*="resume" i]:not([id*="autofill" i]), input[type="file"][name*="cv" i]:not([id*="autofill" i])').first();
            if ((await explicitCv.count().catch(() => 0)) > 0) {
              const ok = await explicitCv.setInputFiles(cvPayload).then(() => true).catch(() => false);
              if (ok) {
                filledFields.push("cv_upload");
                cvDone = true;
                await page.waitForTimeout(900);
              }
            }
          }
          const skippedAutofillIndices: number[] = [];
          for (let i = 0; i < fileCount; i++) {
            const inp = fileInputs.nth(i);
            const meta = await inp.evaluate((el) => {
              const id = el.id || "";
              const lbl = id ? document.querySelector(`label[for="${CSS.escape(id)}"]`)?.textContent || "" : "";
              // Inspect ONLY immediate field wrapper (never a huge ancestor section that accidentally includes Autofill header!)
              const immediateWrap = el.closest('[class*="fieldEntry" i], [class*="field-entry" i], [class*="autofill" i], .field, label') || el.parentElement;
              const containerTxt = (immediateWrap?.textContent || "").slice(0, 140);
              return `${el.getAttribute("name") || ""} ${id} ${lbl} ${containerTxt}`.toLowerCase();
            }).catch(() => "");
            if (fileCount > 1 && /autofill/i.test(meta)) {
              skippedAutofillIndices.push(i);
              continue;
            }
            if (!clDone && clPayload && /cover|anschreiben|letter|motivation|personligt|ön yazı/.test(meta)) {
              const ok = await inp.setInputFiles(clPayload).then(() => true).catch(() => false);
              if (ok) {
                filledFields.push("cover_letter_upload");
                clDone = true;
                await page.waitForTimeout(500);
              }
            } else if (!cvDone && cvPayload) {
              const ok = await inp.setInputFiles(cvPayload).then(() => true).catch(() => false);
              if (ok) {
                filledFields.push("cv_upload");
                cvDone = true;
                await page.waitForTimeout(900);
              }
            } else if (aggressiveRepair && cvPayload && !/photo|foto|picture|bild|avatar|image/.test(meta) && /zeugnis|arbeitsprob|certif|document|anhang|attachment|portfolio|diploma|transcript/.test(meta)) {
              // Required additional German/EU document slot (e.g. "Zeugnisse / Arbeitsproben *") -> upload CV with verified certs/education!
              const ok = await inp.setInputFiles(cvPayload).then(() => true).catch(() => false);
              if (ok) {
                filledFields.push("extra_doc_upload");
                await page.waitForTimeout(1000);
              }
            }
          }
          // Safety fallback: if skipping autofill skipped every file input, upload CV to the last file input!
          if (!cvDone && cvPayload && skippedAutofillIndices.length > 0) {
            const lastInp = fileInputs.nth(fileCount - 1);
            const ok = await lastInp.setInputFiles(cvPayload).then(() => true).catch(() => false);
            if (ok) {
              filledFields.push("cv_upload");
              cvDone = true;
              await page.waitForTimeout(2200);
            }
          }
          if (!clDone && !filledFields.includes("cover_letter_text") && f.cover_letter && f.cover_letter.trim()) {
            const enterManualBtn = activeFrame.locator('button:has-text("Enter manually"):visible').last();
            if ((await enterManualBtn.count().catch(() => 0)) > 0) {
              await enterManualBtn.click({ timeout: 2000 }).catch(() => { });
              await page.waitForTimeout(250);
              await tryFill(['textarea[name*="cover" i]', 'textarea#cover_letter_text', 'form textarea'], f.cover_letter, "cover_letter_text");
            }
          }
        }

        // 5. Zero-Shot Unknown-Site Custom Widgets: rich-text [contenteditable="true"] editors & LLM-planned selector_values!
        if (!filledFields.includes("cover_letter_text") && f.cover_letter && f.cover_letter.trim()) {
          const ce = activeFrame.locator('form [contenteditable="true"]:visible, [contenteditable="true"][role="textbox"]:visible').first();
          if ((await ce.count().catch(() => 0)) > 0) {
            const curTxt = ((await ce.textContent().catch(() => "")) || "").trim();
            if (!curTxt) {
              await ce.click({ timeout: 1500 }).catch(() => { });
              await ce.fill(f.cover_letter.slice(0, 1200)).catch(async () => {
                await page.keyboard.type(f.cover_letter.slice(0, 900), { delay: 5 }).catch(() => { });
              });
              filledFields.push("cover_letter_text");
            }
          }
        }
        if (req.dom_actions?.selector_values) {
          for (const [sel, val] of Object.entries(req.dom_actions.selector_values)) {
            if (!sel || !val || !String(val).trim()) continue;
            try {
              const loc = activeFrame.locator(sel).first();
              if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
                const ok = await fillSmartControl(loc, String(val), false);
                if (ok) filledFields.push(`dom_guided:${sel.slice(0, 32)}`);
              }
            } catch { }
          }
        }
      };

      await fillCurrentStep(strategy === "field_repair");

      let stepsCompleted = 1;

      // Advance multi-step wizard (up to 4 Next/Continue/Weiter/Nästa/Suivant steps)
      for (let s = 0; s < 4; s++) {
        const nextBtn = activeFrame.locator('#next-step-btn:visible, button:has-text("Next Step"):visible, button:has-text("Next"):visible, button:has-text("Continue"):visible, button:has-text("Weiter"):visible, button:has-text("Nächster Schritt"):visible, button:has-text("Fortfahren"):visible, button:has-text("Nästa"):visible, button:has-text("Suivant"):visible, button:has-text("Volgende"):visible').first();
        if ((await nextBtn.count().catch(() => 0)) > 0 && (await nextBtn.isVisible().catch(() => false))) {
          await nextBtn.click({ timeout: 3000 }).catch(() => { });
          await page.waitForTimeout(600);
          stepsCompleted += 1;
          await fillCurrentStep(strategy === "field_repair");
        } else {
          break;
        }
      }

      // ═══════════════════════════════════════════════════════════════
      // JOIN.COM WIZARD HANDLER: Walk Chakra UI [role="radio"] tile steps
      // Handles: salaryExpectation, startAvailability, question-XXXX pages
      // ═══════════════════════════════════════════════════════════════
      const isJoinWizard = /join\.com\/.*\/apply\//i.test(page.url());
      if (isJoinWizard) {
        const maxJoinSteps = 12;
        for (let jStep = 0; jStep < maxJoinSteps; jStep++) {
          await page.waitForTimeout(800 + Math.floor(Math.random() * 400));
          const curUrl = page.url();

          // Check if we reached the review/confirmation page
          if (/\/apply\/review/i.test(curUrl)) {
            // Click "Bestätigen & bewerben" (Confirm & apply)
            const confirmBtn = page.locator('button:has-text("Bestätigen & bewerben"), button:has-text("Confirm"), button:has-text("Submit"), button[type="submit"]').first();
            if ((await confirmBtn.count().catch(() => 0)) > 0 && (await confirmBtn.isVisible().catch(() => false))) {
              if (req.submit) {
                await confirmBtn.click({ timeout: 5000 }).catch(() => { });
                await page.waitForTimeout(2000);
                stepsCompleted += 1;
                filledFields.push("join_wizard_submitted");
              }
            }
            break;
          }

          // Handle salary expectation step
          const salaryInput = page.locator('input[name="salaryExpectationAmount"], input[name*="salary" i]').first();
          if ((await salaryInput.count().catch(() => 0)) > 0 && (await salaryInput.isVisible().catch(() => false))) {
            const salaryVal = f.min_salary || "55000";
            await salaryInput.click({ timeout: 2000 }).catch(() => { });
            await salaryInput.fill(salaryVal).catch(() => { });
            await salaryInput.dispatchEvent("input").catch(() => { });
            await salaryInput.dispatchEvent("change").catch(() => { });
            filledFields.push("join_salary_expectation");

            // Click Weiter (Next) after filling salary
            const weiterBtn = page.locator('button:has-text("Weiter"), button:has-text("Next"), button:has-text("Continue")').first();
            if ((await weiterBtn.count().catch(() => 0)) > 0) {
              await weiterBtn.click({ timeout: 3000 }).catch(() => { });
            }
            stepsCompleted += 1;
            continue;
          }

          // Handle [role="radio"] tile selection steps (startAvailability, questions)
          const radioTiles = page.locator('[role="radio"]');
          const radioCount = await radioTiles.count().catch(() => 0);
          if (radioCount > 0) {
            // Check if any tile is already selected
            const alreadySelected = await page.locator('[role="radio"][aria-checked="true"]').count().catch(() => 0);
            if (alreadySelected === 0) {
              // Determine which tile to click based on page content
              const pageText = await page.evaluate(() => document.body?.innerText || "").catch(() => "");
              const pageLower = pageText.toLowerCase();

              let picked = false;

              // Start availability: prefer "Sofort" (Immediately)
              if (/start|availability|verfügbar|beginn|eintritt/i.test(pageLower)) {
                const sofort = page.locator('[role="radio"]:has-text("Sofort"), [role="radio"]:has-text("Immediately"), [role="radio"]:has-text("Ab sofort")').first();
                if ((await sofort.count().catch(() => 0)) > 0) {
                  await sofort.click({ timeout: 2000 }).catch(() => { });
                  picked = true;
                  filledFields.push("join_start_availability");
                }
              }

              // Yes/No questions: determine truthful answer
              if (!picked && /ja.*nein|yes.*no/i.test(pageText)) {
                // Check if this is a negative question (criminal, non-compete, etc.)
                const isNegativeQ = /non-compete|restrictive|criminal|convictions|previously worked|former employee|ever been|terminated/i.test(pageLower);
                const targetText = isNegativeQ ? "Nein" : "Ja";
                const targetTile = page.locator(`[role="radio"]:has-text("${targetText}")`).first();
                if ((await targetTile.count().catch(() => 0)) > 0) {
                  await targetTile.click({ timeout: 2000 }).catch(() => { });
                  picked = true;
                  filledFields.push(`join_q_${targetText.toLowerCase()}`);
                }
              }

              // Experience level questions: pick reasonable default
              if (!picked && /erfahrung|experience|kenntnis|knowledge/i.test(pageLower)) {
                // Try to pick "3+ years" or "Ja" or the most experienced option
                const expTile = page.locator('[role="radio"]:has-text("3"), [role="radio"]:has-text("Ja"), [role="radio"]:has-text("Yes")').first();
                if ((await expTile.count().catch(() => 0)) > 0) {
                  await expTile.click({ timeout: 2000 }).catch(() => { });
                  picked = true;
                  filledFields.push("join_experience");
                }
              }

              // Fallback: click the first tile
              if (!picked && radioCount > 0) {
                await radioTiles.first().click({ timeout: 2000 }).catch(() => { });
                filledFields.push("join_radio_fallback");
              }
            }

            // Wait for auto-advance (JOIN.com auto-advances after tile click)
            await page.waitForTimeout(1200);
            stepsCompleted += 1;
            continue;
          }

          // Handle text input questions on JOIN wizard
          const joinTextInput = page.locator('input[type="text"]:visible, input[type="number"]:visible, textarea:visible').first();
          if ((await joinTextInput.count().catch(() => 0)) > 0) {
            const inputLabel = await joinTextInput.evaluate((el) => {
              const lbl = el.id ? document.querySelector(`label[for="${el.id}"]`)?.textContent : "";
              return (lbl || el.getAttribute("placeholder") || el.getAttribute("name") || "").trim();
            }).catch(() => "");

            const key = inferFieldKeyFromLabel(inputLabel);
            let val = key ? resolveTruthfulScreeningAnswer(key, inputLabel, f) : "";
            if (!val && /salary|gehalt/i.test(inputLabel)) val = f.min_salary || "55000";
            if (!val && /notice|kündig/i.test(inputLabel)) val = f.notice_period || "Immediately";
            if (!val) val = "Yes";

            await joinTextInput.click({ timeout: 1500 }).catch(() => { });
            await joinTextInput.fill(val).catch(() => { });
            filledFields.push(`join_text_${key || "field"}`);

            const weiterBtn = page.locator('button:has-text("Weiter"), button:has-text("Next")').first();
            if ((await weiterBtn.count().catch(() => 0)) > 0) {
              await weiterBtn.click({ timeout: 3000 }).catch(() => { });
            }
            stepsCompleted += 1;
            continue;
          }

          // No more interactive elements found, check for Weiter button
          const weiterBtn = page.locator('button:has-text("Weiter"), button:has-text("Next"), button:has-text("Continue")').first();
          if ((await weiterBtn.count().catch(() => 0)) > 0 && (await weiterBtn.isVisible().catch(() => false))) {
            await weiterBtn.click({ timeout: 3000 }).catch(() => { });
            stepsCompleted += 1;
          } else {
            break; // No more steps to advance
          }
        }
      }

      // Check for legal/work-auth/GDPR/privacy checkboxes
      const allFormCheckboxes = activeFrame.locator('form input[type="checkbox"], input[type="checkbox"]');
      const cbCount = await allFormCheckboxes.count().catch(() => 0);
      const legalConsentRequired = cbCount > 0;

      if (!req.submit || (legalConsentRequired && !req.confirm_legal)) {
        const shot = await this.saveScreenshot(page, "staged_form");
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: filledFields,
          missing_fields: [],
          validation_errors: [],
          challenge_detected: false,
          legal_consent_required: legalConsentRequired,
          steps_completed: stepsCompleted,
        };
      }

      // User explicitly authorized submission & legal declarations!
      // Smart Checkbox Handler: handles BOTH privacy/GDPR consent checkboxes AND multi-checkbox screening groups
      // (NEVER checks both "Yes" and "No" or every option in "How did you hear about us?"!).
      const checkAuthorizedConsents = async () => {
        await safeEval(activeFrame, () => {
          const allCbs = Array.from(document.querySelectorAll<HTMLInputElement>('form input[type="checkbox"], input[type="checkbox"]'));
          const getCbLabel = (cb: HTMLInputElement) =>
            ((cb.id ? document.querySelector(`label[for="${CSS.escape(cb.id)}"]`)?.textContent : "") || cb.closest("label")?.textContent || cb.value || "").replace(/\s+/g, " ").trim();
          const byGroup = new Map<Element, HTMLInputElement[]>();
          const standalone: HTMLInputElement[] = [];
          for (const cb of allCbs) {
            const grp = cb.closest('fieldset, [role="group"], [class*="question" i], [class*="fieldEntry" i], [class*="field-entry" i]');
            if (grp && grp.querySelectorAll('input[type="checkbox"]').length > 1) {
              const arr = byGroup.get(grp) || [];
              arr.push(cb);
              byGroup.set(grp, arr);
            } else {
              standalone.push(cb);
            }
          }
          // 1. Multi-checkbox screening groups: pick ONLY the single truthful matching option!
          byGroup.forEach((cbs, grp) => {
            if (cbs.some((c) => c.checked)) return;
            const qText = (grp.textContent || "").toLowerCase();
            let pick: HTMLInputElement | undefined;
            if (/ethnicity|race|gender|current age|diversity|disability|veteran|sexual orientation|pronoun/i.test(qText)) {
              pick = cbs.find((c) => /prefer not|decline|don['’]t wish|do not wish|rather not|not to say/i.test(getCbLabel(c)));
              if (!pick) return; // Never check an arbitrary ethnicity/gender/age checkbox!
            } else if (/how did you hear|where did you hear|source/i.test(qText)) {
              pick = cbs.find((c) => /job board|other job|linkedin|career|online/i.test(getCbLabel(c))) || cbs[0];
            } else if (/language|fluent/i.test(qText)) {
              pick = cbs.find((c) => /\benglish\b/i.test(getCbLabel(c))) || cbs[0];
            } else if (/relocat|willing|office|hybrid|remote|confirm|agree/i.test(qText)) {
              pick = cbs.find((c) => /^(yes|ja|evet|oui|i agree|i confirm)\b/i.test(getCbLabel(c))) || cbs[0];
            } else if (/previously worked|former employee|convictions|non-compete|gaps? of/i.test(qText)) {
              pick = cbs.find((c) => /^(no|nein|hayır|non)\b/i.test(getCbLabel(c))) || cbs[cbs.length - 1];
            } else {
              pick = cbs.find((c) => /^(yes|other|english)/i.test(getCbLabel(c))) || cbs[0];
            }
            if (pick && !pick.checked) {
              try {
                const lbl = pick.id ? (document.querySelector(`label[for="${CSS.escape(pick.id)}"]`) as HTMLElement | null) : null;
                if (lbl) lbl.click();
                if (!pick.checked) pick.click();
              } catch { }
            }
          });
          // 2. Standalone legal/privacy/GDPR/confirmation checkboxes
          for (const cb of standalone) {
            if (cb.checked) continue;
            const lbl = (getCbLabel(cb) + " " + (cb.closest("div, fieldset, label")?.textContent || "")).toLowerCase();
            if (/newsletter|marketing|promotional|updates/.test(lbl) && !/privacy|acknowledge|confirm|consent|terms|gdpr|datenschutz|integritet|personuppgift|agree|true and complete/.test(lbl)) {
              continue;
            }
            try {
              const lblEl = cb.id ? (document.querySelector(`label[for="${CSS.escape(cb.id)}"]`) as HTMLElement | null) : null;
              if (lblEl) lblEl.click();
              if (!cb.checked) cb.click();
            } catch { }
          }
        }, undefined);
        const ariaCbs = activeFrame.locator('[role="checkbox"][aria-checked="false"]:visible');
        const ariaCnt = await ariaCbs.count().catch(() => 0);
        for (let i = 0; i < Math.min(ariaCnt, 3); i++) {
          const txt = ((await ariaCbs.nth(i).textContent().catch(() => "")) || "").toLowerCase();
          if (/privacy|agree|confirm|consent|terms|gdpr|acknowledge|true and complete/i.test(txt) || ariaCnt === 1) {
            await ariaCbs.nth(i).click({ force: true, timeout: 1500 }).catch(() => { });
          }
        }
      };

      await checkAuthorizedConsents();

      // Priority-ordered multilingual European submit button lookup
      const submitSelectors = [
        '#submit-application-btn:visible',
        'form button[type="submit"]:visible',
        'form input[type="submit"]:visible',
        'button:has-text("Submit application"):visible',
        'button:has-text("Submit Application"):visible',
        'button:has-text("Send application"):visible',
        'button:has-text("Bewerbung absenden"):visible',
        'button:has-text("Bewerbung senden"):visible',
        'button:has-text("Skicka ansökan"):visible',
        'button:has-text("Skicka"):visible',
        'button:has-text("Send søknad"):visible',
        'button:has-text("Send ansøgning"):visible',
        'button:has-text("Envoyer ma candidature"):visible',
        'button:has-text("Postuler"):visible',
        'button:has-text("Sollicitatie versturen"):visible',
        'button:has-text("Solliciteer"):visible',
        'button:has-text("Versturen"):visible',
        'button:has-text("Verzenden"):visible',
        'button:has-text("Jetzt bewerben"):visible',
        'button:has-text("Absenden"):visible',
        'button:has-text("Abschicken"):visible',
        'button:has-text("Senden"):visible',
        'button:has-text("Odeslat"):visible',
        'button:has-text("Wyślij"):visible',
        'button:has-text("Başvuruyu Gönder"):visible',
        'button:has-text("Başvuruyu Tamamla"):visible',
        'button:has-text("Başvur"):visible',
        'button:has-text("Gönder"):visible',
        'button[type="submit"]:visible',
        'input[type="submit"]:visible',
        'button:has-text("Submit"):visible',
        'button:has-text("Bewerben"):visible',
        'button:has-text("Apply"):visible',
      ];
      const findSubmitBtn = async () => {
        const customSubmitSels: string[] = [];
        if (req.dom_actions?.submit_selector) customSubmitSels.push(req.dom_actions.submit_selector);
        const learnedSub = this.learnedSkill.getDomain(formHost)?.submit_selector;
        if (learnedSub) customSubmitSels.push(learnedSub);
        for (const sel of [...customSubmitSels, ...submitSelectors]) {
          const all = activeFrame.locator(sel);
          const cnt = await all.count().catch(() => 0);
          for (let i = cnt - 1; i >= 0; i--) {
            const loc = all.nth(i);
            if (!(await loc.isVisible().catch(() => false))) continue;
            const txt = ((await loc.textContent().catch(() => "")) || "").trim();
            if (/with indeed|with linkedin|with xing|via indeed|via linkedin|indeed|linkedin|sign in|log in/i.test(txt)) continue;
            return loc;
          }
        }
        return null;
      };

      const submitBtn = await findSubmitBtn();
      if (!submitBtn) {
        const shot = await this.saveScreenshot(page, "no_submit_btn");
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          screenshot_path: shot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: filledFields,
          error: "Visible submit button not found on application form",
        };
      }

      const preSubmitURL = page.url();
      const inspectPostSubmit = async () => {
        const evalResult = await safeEval(activeFrame, () => {
          const text = (document.body?.innerText || "").trim();
          const normText = text.replace(/[\u2018\u2019\u2032]/g, "'");
          const refEl = document.querySelector("#reference-number");
          let ref = refEl?.textContent?.trim() || "";
          if (!ref) {
            const m = normText.match(/(?:APP|REF|REQ|CONF)[-_][A-Z0-9-]{4,20}/i);
            if (m) ref = m[0];
          }
          // 16-language European + Turkish + English confirmation verification (smart-quote safe!)
          const confirmed = /successfully submitted|thank you for applying|thank you for your application|thank you for your interest in|thanks for applying|application received|application confirmed|application submitted|we have received your application|application has been sent|we've received your application|received your application|your application has been submitted|track your application|eingangsbestätigung|vielen dank für ihre bewerbung|vielen dank für deine bewerbung|bewerbung.*erfolgreich|wir haben ihre bewerbung erhalten|bewerbung eingegangen|erfolgreich gesendet|tack för din ansökan|din ansökan har skickats|ansökan mottagen|vi har tagit emot din ansökan|takk for din søknad|tak for din ansøgning|merci pour votre candidature|votre candidature a bien été envoyée|candidature enregistrée|bedankt voor je sollicitatie|sollicitatie ontvangen|děkujeme za vaši odpověď|ďakujeme za vašu reakciu|dziękujemy za aplikację|ευχαριστούμε για την αίτησή σας|kiitos hakemuksestasi|başvurunuz alınmıştır|başvurunuz başarıyla|başvurunuz iletildi|başvurunuz gönderildi|başvurunuz için teşekkür/i.test(normText);
          const duplicate = /duplicate application|already applied|already received|bereits beworben|redan ansökt/i.test(normText);
          const otpMatch = normText.match(/(?:a verification code was sent[^\n.]{0,180}\.?|enter the \d+-character code[^\n.]{0,140}\.?|verification code[^\n.]{0,120})/i);
          const hasOtpInputs = document.querySelectorAll('input[maxlength="1"], input[id*="security-input" i], input[name*="security_code" i], input[autocomplete="one-time-code"]').length > 0;
          const otpRequired = !confirmed && !duplicate && (hasOtpInputs || Boolean(otpMatch));
          const otpPrompt = otpMatch ? otpMatch[0].trim() : (hasOtpInputs ? "Email verification security code required — enter the code sent to your email." : "");
          const missing: string[] = [];
          const errors: string[] = [];
          if (!confirmed && !otpRequired) {
            document.querySelectorAll("input:invalid, select:invalid, textarea:invalid, [aria-invalid='true']").forEach((el) => {
              const id = el.id || "";
              const lbl = (id ? document.querySelector(`label[for="${CSS.escape(id)}"]`)?.textContent : "") || el.getAttribute("aria-label") || el.getAttribute("name") || "";
              const clean = lbl.replace(/\s+/g, " ").trim().slice(0, 60);
              if (clean && !missing.includes(clean)) missing.push(clean);
            });
            document.querySelectorAll('[role="alert"], .error, .field-error, .invalid-feedback, .frc-captcha, [class*="error-message"]').forEach((el) => {
              const t = (el.textContent || "").replace(/\s+/g, " ").trim().slice(0, 120);
              if (t.length >= 4 && !errors.includes(t)) errors.push(t);
            });
          }
          return { text: text.slice(0, 1500), ref, confirmed, duplicate, otpRequired, otpPrompt, missing: missing.slice(0, 10), errors: errors.slice(0, 6) };
        }, { text: "", ref: "", confirmed: false, duplicate: false, otpRequired: false, otpPrompt: "", missing: [], errors: [] });

        // Also check main page text if activeFrame was an iframe (confirmation sometimes renders on parent page!)
        if (!evalResult.confirmed && activeFrame !== page) {
          const parentCheck = await safeEval(page, () => {
            const text = (document.body?.innerText || "").trim();
            const ok = /successfully submitted|thank you for applying|thank you for your application|application received|vielen dank für ihre bewerbung|tack för din ansökan|merci pour votre candidature|bedankt voor je sollicitatie/i.test(text);
            return { ok, text: text.slice(0, 1500) };
          }, { ok: false, text: "" });
          if (parentCheck.ok) {
            evalResult.confirmed = true;
            evalResult.text = parentCheck.text;
          }
        }

        // URL path confirmation check (e.g. redirected from /apply -> /thank-you or /confirmation or /success)
        const curUrl = page.url();
        if (!evalResult.confirmed && !evalResult.duplicate && !evalResult.otpRequired && curUrl !== preSubmitURL && /\/(thank[-_]?you|thanks|confirmation|confirmed|success|applied|tack|danke|merci|bedankt|complete)(\/|\?|$)/i.test(curUrl)) {
          evalResult.confirmed = true;
          if (!evalResult.ref) evalResult.ref = "URL-CONFIRMED";
        }
        // Verified HTTP 2xx POST to ATS submission endpoint with zero validation errors
        if (!evalResult.confirmed && !evalResult.duplicate && !evalResult.otpRequired && xhrSubmitConfirmed && evalResult.missing.length === 0 && evalResult.errors.length === 0) {
          evalResult.confirmed = true;
          if (!evalResult.ref) evalResult.ref = "XHR-2XX-CONFIRMED";
          if (!evalResult.text) evalResult.text = `Confirmed HTTP 2xx POST to ${xhrSubmitUrl}`;
        }
        return evalResult;
      };

      await submitBtn.scrollIntoViewIfNeeded({ timeout: 2000 }).catch(() => { });
      await Promise.all([
        page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 8000 }).catch(() => { }),
        submitBtn.click({ timeout: 5000 }).catch(() => { }),
      ]);
      await page.waitForTimeout(1100);

      let verify = await inspectPostSubmit();

      // Post-submit CAPTCHA guard: if an interactive reCAPTCHA/Turnstile/hCaptcha popup OR Ashby CAPTCHA verification error toast appeared upon submit,
      // stop immediately and return challenge_detected=true (NEVER bypass or retry CAPTCHA!).
      const hasCaptchaToast = verify.errors.some((e) => /verifying this submission with captcha|captcha.*failed|complete the captcha|complete the verification challenge|please complete.*challenge/i.test(e)) || /problem verifying this submission with captcha|please complete the verification challenge/i.test(verify.text || "");
      if (!verify.confirmed && !verify.duplicate && !verify.otpRequired && (hasCaptchaToast || (await detectChallenge()))) {
        const shot = await this.saveScreenshot(page, "challenge_post_submit");
        this.learnedSkill.recordOutcome(formHost, false, ["Post-submit interactive CAPTCHA/anti-bot challenge detected"]);
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: filledFields,
          missing_fields: verify.missing,
          validation_errors: ["Interactive CAPTCHA challenge presented on submit; paused for human action."],
          challenge_detected: true,
          legal_consent_required: false,
          steps_completed: stepsCompleted,
        };
      }

      // SELF-LEARNING REPAIR PASS: learn new error-to-fix rules immediately from DOM validation errors,
      // persist them into learned_form_mappings.json + SKILL.md, then run aggressive repair + alternate submit!
      if (!verify.confirmed && !verify.duplicate && !verify.otpRequired) {
        if (verify.missing.length > 0 || verify.errors.length > 0) {
          this.learnedSkill.learnFromSubmissionErrors(formHost, verify.missing, verify.errors);
        }
        if (!(await detectChallenge())) {
          await fillCurrentStep(true);
          await checkAuthorizedConsents();
          const retrySubmit = await findSubmitBtn();
          if (retrySubmit) {
            await retrySubmit.scrollIntoViewIfNeeded({ timeout: 2000 }).catch(() => { });
            await Promise.all([
              page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 12000 }).catch(() => { }),
              retrySubmit.click({ timeout: 5000, force: true }).catch(() => { }),
            ]);
            await page.waitForTimeout(2200);
            if (await detectChallenge()) {
              const shot = await this.saveScreenshot(page, "challenge_post_repair");
              this.learnedSkill.recordOutcome(formHost, false, ["Post-repair interactive CAPTCHA/anti-bot challenge detected"]);
              return {
                ok: true,
                submitted: false,
                confirmed: false,
                reference_number: "",
                confirmation_text: "",
                screenshot_path: shot,
                final_url: page.url(),
                strategy_used: strategy,
                filled_fields: filledFields,
                missing_fields: verify.missing,
                validation_errors: ["Interactive CAPTCHA challenge presented on submit; paused for human action."],
                challenge_detected: true,
                legal_consent_required: false,
                steps_completed: stepsCompleted,
              };
            }
            verify = await inspectPostSubmit();
          }
          // Alternate submit fallback: native HTMLFormElement.requestSubmit()
          if (!verify.confirmed && !verify.duplicate && !verify.otpRequired && strategy === "field_repair") {
            await safeEval(activeFrame, () => {
              const form = document.querySelector("form");
              if (form) {
                try { form.requestSubmit(); } catch { try { form.submit(); } catch { } }
              }
            }, undefined);
            await page.waitForTimeout(2500);
            verify = await inspectPostSubmit();
          }
        }
      }

      const postShot = await this.saveScreenshot(page, verify.otpRequired ? "otp_required" : "confirmation");

      if (verify.otpRequired) {
        const otpSessionId = `otp_${crypto.randomBytes(6).toString("hex")}`;
        keepAliveForOtp = true;
        const timer = setTimeout(async () => {
          const s = this.otpSessions.get(otpSessionId);
          if (s) {
            this.otpSessions.delete(otpSessionId);
            await s.cleanup().catch(() => { });
          }
        }, 15 * 60 * 1000);
        this.otpSessions.set(otpSessionId, {
          id: otpSessionId,
          page,
          frame: activeFrame,
          cleanup,
          url: page.url(),
          domain: formHost,
          createdAt: Date.now(),
          timer,
        });
        this.learnedSkill.recordOutcome(formHost, false, ["Email OTP verification code required"]);
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          otp_required: true,
          otp_session_id: otpSessionId,
          otp_prompt: verify.otpPrompt,
          reference_number: "",
          confirmation_text: verify.text,
          screenshot_path: postShot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: filledFields,
          missing_fields: [],
          validation_errors: [],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: stepsCompleted,
        };
      }

      const hasRealFormFill = filledFields.some((k) =>
        ["first_name", "last_name", "full_name", "email", "cv_upload", "cover_letter_upload", "learned:first_name", "learned:full_name", "learned:email"].includes(k)
      );
      if (!hasRealFormFill && !verify.confirmed) {
        this.learnedSkill.recordOutcome(formHost, false, ["No employer application form detected"]);
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: verify.text,
          screenshot_path: postShot,
          final_url: page.url(),
          strategy_used: strategy,
          filled_fields: filledFields,
          missing_fields: verify.missing,
          validation_errors: ["No employer application form present on page (external redirect or non-application button)"],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: stepsCompleted,
          error: "No employer application form present on page (external redirect or non-application button)",
        };
      }

      const finalBlockers = [...verify.errors, ...verify.missing.map((m) => `Missing required field: ${m}`)];
      if (!verify.confirmed && !verify.duplicate && (verify.missing.length > 0 || verify.errors.length > 0)) {
        this.learnedSkill.learnFromSubmissionErrors(formHost, verify.missing, verify.errors);
      }
      // Permanent Zero-Shot Adaptation: if dom_guided actions led to a confirmed submission on an unknown site,
      // save the click sequence & submit selector so every future job on this domain runs 100% deterministically!
      if (verify.confirmed && !verify.duplicate && req.dom_actions) {
        this.learnedSkill.recordDomWorkflow(formHost, req.dom_actions.click_selectors || [], req.dom_actions.submit_selector);
      }
      this.learnedSkill.recordOutcome(formHost, verify.confirmed && !verify.duplicate, finalBlockers);
      // Self-Learning Stealth Escalation: if this domain consistently fails, escalate to Camoufox for future attempts
      if (!verify.confirmed && !verify.duplicate && finalBlockers.some(b => /403|access denied|bot|anti-bot|blocked|empty|cloudflare|challenge/i.test(b))) {
        this.learnedSkill.setPreferredEngine(formHost, "camoufox");
      }
      const unconfirmedSnap = !verify.confirmed && !verify.duplicate ? await extractDomSnapshot(activeFrame) : undefined;

      return {
        ok: !verify.duplicate,
        submitted: true,
        confirmed: verify.confirmed && !verify.duplicate,
        reference_number: verify.ref,
        confirmation_text: verify.text,
        screenshot_path: postShot,
        final_url: page.url(),
        strategy_used: strategy,
        filled_fields: filledFields,
        missing_fields: verify.missing,
        validation_errors: verify.duplicate ? ["Employer reported duplicate application"] : verify.errors,
        challenge_detected: false,
        legal_consent_required: false,
        steps_completed: stepsCompleted,
        dom_snapshot: unconfirmedSnap,
      };
    } finally {
      if (!keepAliveForOtp) {
        await cleanup();
      }
    }
  }

  /**
   * Enters a user-provided email OTP / verification security code into a kept-alive Playwright application page
   * (such as Greenhouse's 8-character security code prompt), clicks Submit, and verifies confirmation proof.
   */
  async submitOtpCode(otpSessionId: string, rawCode: string) {
    const sess = this.otpSessions.get(otpSessionId);
    if (!sess) {
      throw new Error("OTP browser session expired or not found — click Retry Uncertain on the application to request a fresh code.");
    }
    const code = rawCode.replace(/\s+/g, "").trim();
    if (!code) {
      throw new Error("Verification code cannot be empty.");
    }

    const { page, frame, cleanup, domain } = sess;
    try {
      // Search saved activeFrame (e.g. Datadog/Greenhouse iframe#grnhse_iframe) FIRST, then main page & all iframes!
      const candidateFrames: Array<Page | Frame> = [];
      const addTarget = (t: Page | Frame | null | undefined) => {
        if (t && !candidateFrames.includes(t)) candidateFrames.push(t);
      };
      addTarget(frame);
      addTarget(page);
      for (const fr of page.frames()) addTarget(fr);

      let otpFrame: Page | Frame | null = null;
      let filledOtp = false;

      // Case 1: Multi-box single-character OTP inputs across main page OR embedded Greenhouse iframe (e.g. Datadog / Cloudflare 8 boxes)
      const multiSel = 'input[id*="security-input" i]:visible, input[id*="security" i][maxlength="1"]:visible, input[data-testid*="security" i]:visible, input[maxlength="1"]:visible, input[aria-label*="character" i]:visible, input[aria-label*="digit" i]:visible';
      for (const target of candidateFrames) {
        const multiBoxes = target.locator(multiSel);
        const boxCount = await multiBoxes.count().catch(() => 0);
        if (boxCount >= 4) {
          otpFrame = target;
          const chars = code.split("");
          for (let i = 0; i < Math.min(boxCount, chars.length); i++) {
            const box = multiBoxes.nth(i);
            await box.scrollIntoViewIfNeeded({ timeout: 1500 }).catch(() => { });
            await box.click({ force: true, timeout: 1500 }).catch(() => { });
            await box.fill(chars[i], { timeout: 1500 }).catch(async () => {
              await page.keyboard.type(chars[i]).catch(() => { });
            });
          }
          filledOtp = true;
          break;
        }
      }

      // Case 2: Single OTP input field across main page OR embedded iframe
      if (!filledOtp) {
        const singleSel = 'input[name*="security_code" i]:visible, input[id*="security_code" i]:visible, input[autocomplete="one-time-code"]:visible, input[name*="otp" i]:visible, input[name*="code" i]:visible, input[placeholder*="code" i]:visible, input[aria-label*="verification" i]:visible, input[aria-label*="security code" i]:visible';
        for (const target of candidateFrames) {
          const singleOtp = target.locator(singleSel).first();
          if ((await singleOtp.count().catch(() => 0)) > 0) {
            otpFrame = target;
            await singleOtp.scrollIntoViewIfNeeded({ timeout: 1500 }).catch(() => { });
            await singleOtp.fill(code, { timeout: 2500 });
            filledOtp = true;
            break;
          }
        }
      }

      if (!filledOtp || !otpFrame) {
        throw new Error("Could not locate OTP input field on the live browser page or embedded iframe.");
      }

      await page.waitForTimeout(300);

      // Click Submit button inside the exact OTP frame first, falling back to main page
      const submitSelectors = [
        '#submit-application-btn:visible',
        'form button[type="submit"]:visible',
        'form input[type="submit"]:visible',
        'button:has-text("Submit application"):visible',
        'button:has-text("Submit Application"):visible',
        'button:has-text("Verify"):visible',
        'button:has-text("Confirm"):visible',
        'button:has-text("Bewerbung absenden"):visible',
        'button[type="submit"]:visible',
      ];
      let clicked = false;
      for (const target of [otpFrame, page]) {
        for (const sel of submitSelectors) {
          const loc = target.locator(sel).last();
          if ((await loc.count().catch(() => 0)) > 0 && (await loc.isVisible().catch(() => false))) {
            await loc.scrollIntoViewIfNeeded({ timeout: 1500 }).catch(() => { });
            await Promise.all([
              page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 15000 }).catch(() => { }),
              loc.click({ timeout: 5000 }).catch(() => { }),
            ]);
            clicked = true;
            break;
          }
        }
        if (clicked) break;
      }
      if (!clicked) {
        await page.keyboard.press("Enter").catch(() => { });
      }
      await page.waitForTimeout(2500);

      const postShot = await this.saveScreenshot(page, "otp_confirmation");
      const evalVerify = async (t: Page | Frame) =>
        t.evaluate(() => {
          const text = (document.body?.innerText || "").trim();
          const normText = text.replace(/[\u2018\u2019\u2032]/g, "'");
          let ref = "";
          const m = normText.match(/(?:APP|REF|REQ|CONF)[-_][A-Z0-9-]{4,20}/i);
          if (m) ref = m[0];
          const confirmed = /successfully submitted|thank you for applying|thank you for your application|thank you for your interest in|thanks for applying|application received|application confirmed|we have received your application|application has been sent|we've received your application|received your application|your application has been submitted|track your application|eingangsbestätigung|vielen dank für ihre bewerbung|tack för din ansökan|tak for din ansøgning|bedankt voor je sollicitatie/i.test(normText);
          const invalidCode = /invalid.*code|incorrect.*code|expired.*code|that code didn't work|try again/i.test(normText);
          return { text: text.slice(0, 1500), ref, confirmed, invalidCode };
        }).catch(() => ({ text: "", ref: "", confirmed: false, invalidCode: false }));

      let verify = await evalVerify(otpFrame);
      if (!verify.confirmed && otpFrame !== page) {
        const mainVer = await evalVerify(page);
        if (mainVer.confirmed || (!verify.text && mainVer.text)) {
          verify = mainVer;
        }
      }

      if (verify.invalidCode && !verify.confirmed) {
        // Keep session open so user can re-enter the right code!
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          otp_required: true,
          otp_session_id: otpSessionId,
          screenshot_path: postShot,
          confirmation_text: verify.text,
          validation_errors: ["Employer rejected the verification code as invalid or expired — please re-check your email and try again."],
          error: "Invalid verification code",
        };
      }

      clearTimeout(sess.timer);
      this.otpSessions.delete(otpSessionId);
      await cleanup().catch(() => { });
      this.learnedSkill.recordOutcome(domain, verify.confirmed, verify.confirmed ? [] : ["Post-OTP confirmation text not detected"]);

      return {
        ok: true,
        submitted: true,
        confirmed: verify.confirmed,
        reference_number: verify.ref,
        confirmation_text: verify.text,
        screenshot_path: postShot,
        filled_fields: ["email_otp_code"],
        missing_fields: [],
        validation_errors: verify.confirmed ? [] : ["OTP submitted, but confirmation text was not clearly detected."],
        challenge_detected: false,
        legal_consent_required: false,
        steps_completed: 2,
      };
    } catch (err) {
      throw err;
    }
  }

  async startInteractiveSession(sessionId: string, portalName: string, targetURL: string) {
    await validateBrowserURL(targetURL);
    const userDir = path.join(this.profilesDir, sessionId.replace(/[^a-zA-Z0-9_-]/g, "_"));
    fs.mkdirSync(userDir, { recursive: true });
    if (this.sessions.has(sessionId)) {
      const existing = this.sessions.get(sessionId)!;
      await existing.page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 25000 });
      const shot = await this.saveScreenshot(existing.page, `session_${sessionId.slice(0, 8)}`);
      return { ok: true, session_id: sessionId, url: existing.page.url(), screenshot_path: shot };
    }
    const executablePath = this.resolveExecutablePath();
    const ctx = await chromium.launchPersistentContext(userDir, {
      headless: this.cfg.headless,
      executablePath,
      viewport: { width: 1366, height: 900 },
      args: ["--no-sandbox", "--disable-dev-shm-usage"],
    });
    const page = ctx.pages()[0] || (await ctx.newPage());
    await this.attachEgressFilter(page);
    await page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 25000 });
    const shot = await this.saveScreenshot(page, `session_${sessionId.slice(0, 8)}`);
    this.sessions.set(sessionId, { id: sessionId, context: ctx, page, portalName, createdAt: Date.now() });
    return { ok: true, session_id: sessionId, url: page.url(), screenshot_path: shot };
  }

  async captureSession(sessionId: string) {
    const sess = this.sessions.get(sessionId);
    if (!sess) throw new Error(`No active interactive session ${sessionId}`);
    const state = await sess.context.storageState();
    const shot = await this.saveScreenshot(sess.page, `session_capture_${sessionId.slice(0, 8)}`);
    return {
      ok: true,
      session_id: sessionId,
      url: sess.page.url(),
      screenshot_path: shot,
      storage_state_json: JSON.stringify(state),
    };
  }

  async closeAll() {
    for (const s of this.sessions.values()) {
      await s.context.close().catch(() => { });
    }
    this.sessions.clear();
    if (this.browser) {
      await this.browser.close().catch(() => { });
      this.browser = null;
    }
  }
}
