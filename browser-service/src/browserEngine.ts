import crypto from "node:crypto";
import fs from "node:fs";
import path from "node:path";
import { Browser, BrowserContext, chromium, Page } from "playwright-core";
import { validateBrowserURL } from "./egressGuard.js";
import { inferFieldKeyFromLabel, LearnedFormSkill, resolveTruthfulScreeningAnswer } from "./learnedFormSkill.js";

export interface BrowserEngineConfig {
  dataDir: string;
  headless: boolean;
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
  cleanup: () => Promise<void>;
  url: string;
  domain: string;
  createdAt: number;
  timer: ReturnType<typeof setTimeout>;
}

export class BrowserEngine {
  private browser: Browser | null = null;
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
      args: ["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu"],
    });
    return this.browser;
  }

  private async newPage(sessionId?: string): Promise<{ page: Page; cleanup: () => Promise<void> }> {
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
        args: ["--no-sandbox", "--disable-dev-shm-usage"],
      });
      const page = ctx.pages()[0] || (await ctx.newPage());
      return { page, cleanup: async () => { await ctx.close(); } };
    }
    const browser = await this.ensureBrowser();
    const ctx = await browser.newContext({ viewport: { width: 1366, height: 900 } });
    const page = await ctx.newPage();
    return { page, cleanup: async () => { await ctx.close(); } };
  }

  private async saveScreenshot(page: Page, prefix: string): Promise<string> {
    const file = path.join(this.screenshotsDir, `${prefix}_${Date.now()}_${crypto.randomBytes(3).toString("hex")}.png`);
    await page.screenshot({ path: file, fullPage: true });
    return file;
  }

  private async attachEgressFilter(page: Page) {
    await page.route("**/*", async (route) => {
      const u = route.request().url();
      if (u.startsWith("data:") || u.startsWith("blob:") || u.startsWith("about:")) {
        return route.continue();
      }
      try {
        await validateBrowserURL(u);
        return route.continue();
      } catch {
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

      const jobs = await page.evaluate((maxItems: number) => {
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
          const reJobHref = /(\/job\/|\/jobs\/[^/?#]+|\/jobad|\/vacancy\/|\/vacancies\/[^/?#]+|\/vacature|\/stellenangebot|\/stelle\/|\/inserat|\/emplois\/|\/offre|\/praca\/[^/?#]+|\/prace\/[^/?#]+|\/rpd\/|\/nabidka\/|\/oferta\/|\/oferty\/|\/stillinger\/|\/annonser\/|\/darbo-skelbimai\/|\/darbas\/|\/ergasia\/|\/theseis-ergasias\/|\/ad\.html|\/job-detail|\/job-offer|\/jv-details\/|\/applications\/|\/position\/|\/careers\/[^/?#]+|profesia\.sk\/O\d+|cvbankas\.lt\/[^/?#]+-\d+)/i;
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

        return results.slice(0, maxItems);
      }, limit);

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
      await page.goto(targetURL, { waitUntil: "domcontentloaded", timeout: 25000 });
      const shot = await this.saveScreenshot(page, "analyze_form");

      const inspection = await page.evaluate(() => {
        const bodyText = (document.body?.innerText || "").toLowerCase();
        const fullText = (document.body?.textContent || "").toLowerCase();
        const hasCaptcha =
          Boolean(document.querySelector(".g-recaptcha, .h-captcha, .cf-turnstile, .frc-captcha, [class*='frc-captcha'], iframe[src*='recaptcha'], iframe[src*='hcaptcha'], iframe[src*='turnstile'], iframe[src*='friendlycaptcha']")) ||
          /verify you are human|captcha|friendlycaptcha|anti-roboter-verifizierung|ich bin kein roboter|two-factor|2fa|one-time passcode/i.test(bodyText);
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
        document.querySelectorAll("form input, form select, form textarea").forEach((el) => {
          const inp = el as HTMLInputElement;
          const label = inp.id ? document.querySelector(`label[for="${inp.id}"]`)?.textContent?.trim() : "";
          fields.push({
            tag: el.tagName.toLowerCase(),
            type: inp.type || "text",
            name: inp.name || "",
            id: inp.id || "",
            label: label || inp.placeholder || inp.getAttribute("aria-label") || "",
            required: inp.required,
          });
        });
        return {
          form_found: document.querySelectorAll("form").length > 0 && fields.length > 0,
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

  async fillOrSubmitApplication(req: {
    url: string;
    session_id?: string;
    fields: Record<string, string>;
    cv_file_path?: string;
    cover_letter_path?: string;
    submit: boolean;
    confirm_legal: boolean;
  }) {
    await validateBrowserURL(req.url);
    const { page, cleanup } = await this.newPage(req.session_id);
    let keepAliveForOtp = false;
    try {
      await this.attachEgressFilter(page);
      await page.goto(req.url, { waitUntil: "domcontentloaded", timeout: 25000 });

      // Check CAPTCHA / anti-bot immediately — NEVER bypass!
      const detectChallenge = () =>
        page.evaluate(() => {
          const txt = (document.body?.innerText || "").toLowerCase();
          return (
            Boolean(document.querySelector(".g-recaptcha, .h-captcha, .cf-turnstile, .frc-captcha, [class*='frc-captcha'], iframe[src*='recaptcha'], iframe[src*='hcaptcha'], iframe[src*='turnstile'], iframe[src*='friendlycaptcha']")) ||
            /verify you are human|captcha|cloudflare turnstile|friendlycaptcha|anti-roboter-verifizierung|ich bin kein roboter/i.test(txt)
          );
        });
      const challengeDetected = await detectChallenge();
      if (challengeDetected) {
        const shot = await this.saveScreenshot(page, "challenge");
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          challenge_detected: true,
          screenshot_path: shot,
          filled_fields: [],
          missing_fields: [],
          validation_errors: [],
          steps_completed: 0,
        };
      }

      // Low-noise pre-flight: check if page actually has an application form; if not, follow up to 2 ATS Apply link/button hops
      // (e.g. Remote OK -> ATS, SmartRecruiters "I'm interested", Lever /apply, Greenhouse "Apply for this job", Stellenanzeigen "Jetzt bewerben")
      await page.waitForTimeout(450 + Math.floor(Math.random() * 450));
      const checkHasAppForm = async () =>
        page.evaluate(() => {
          const appInputs = document.querySelectorAll(
            'input[name*="first" i], input[name*="last" i], input[name*="vorname" i], input[name*="nachname" i], input[name="full_name"], input[name="name"], input[type="file"], #next-step-btn, #submit-application-btn'
          );
          return appInputs.length > 0;
        });

      let hasAppForm = await checkHasAppForm();
      for (let hop = 0; hop < 3 && !hasAppForm; hop++) {
        // Dismiss EU cookie banner if blocking Apply triggers
        await page.evaluate(() => {
          const reConsent = /^(accept all|accept|agree|allow all|alle akzeptieren|akzeptieren|zustimmen|tout accepter|accepter|godta|godkänn|acceptera|αποδοχή|souhlasím|súhlasím|akceptuj|sutinku|hyväksy|akkoord)$/i;
          for (const b of Array.from(document.querySelectorAll('button, [role="button"]')) as HTMLElement[]) {
            const t = (b.textContent || "").replace(/\s+/g, " ").trim();
            if (t && reConsent.test(t)) { try { b.click(); } catch { } break; }
          }
        }).catch(() => { });
        const curHost = (() => { try { return new URL(page.url()).hostname; } catch { return ""; } })();
        // Fast-path for Lever job description URLs -> /apply
        if (curHost.includes("lever.co") && !page.url().includes("/apply")) {
          const leverApply = page.url().replace(/\/?$/, "/apply");
          try {
            await validateBrowserURL(leverApply);
            await page.goto(leverApply, { waitUntil: "domcontentloaded", timeout: 25000 });
            this.learnedSkill.recordApplyTrigger(curHost, "lever:/apply");
            await page.waitForTimeout(700);
            if (await detectChallenge()) {
              const shot = await this.saveScreenshot(page, "challenge");
              this.learnedSkill.recordOutcome(curHost, false, ["CAPTCHA/challenge after /apply"]);
              return { ok: true, submitted: false, confirmed: false, challenge_detected: true, screenshot_path: shot, filled_fields: [], missing_fields: [], validation_errors: [], steps_completed: 0 };
            }
            hasAppForm = await checkHasAppForm();
            continue;
          } catch { }
        }

        const applyTrigger = await page.evaluate(() => {
          const curH = window.location.hostname;
          const reApply = /i'm interested|ich bin interessiert|jetzt bewerben|direkt bewerben|zur bewerbung|online bewerben|company portal|apply for this|apply for job|apply now|apply on|easy apply|postuler|candidater|solliciteren|ansök|sök jobbet|søk på stillingen|søg stillingen|αίτηση|υποβολή αίτησης|odpovědět|reagovať|poslať životopis|aplikuj|kandidatuoti|siųsti cv|hae työpaikkaa|hae paikkaa|^apply$|^bewerben$/i;
          const reExclude = /citizenship|pension|renten|visa|blog|guide|article|privacy|cookie|terms|faq|login|sign in|register/i;
          const anchors = Array.from(document.querySelectorAll("a[href]")) as HTMLAnchorElement[];
          for (const a of anchors) {
            const txt = (a.textContent || "").replace(/\s+/g, " ").trim();
            const href = a.href || "";
            if (!href.startsWith("http") || reExclude.test(txt) || reExclude.test(href)) continue;
            if (reApply.test(txt) || a.matches('[data-test="apply-button"], a.postings-btn, a[href*="/apply"], a[href*="/applications/new"]')) {
              try {
                if (new URL(href).hostname !== curH || /bewerb|apply|interested|oneclick|applications\/new|candidat|ansok|sollicit/i.test(href) || reApply.test(txt)) {
                  return { kind: "link", href, text: txt || "apply-link" };
                }
              } catch { }
            }
          }
          const buttons = Array.from(document.querySelectorAll('button, [role="button"]')) as HTMLElement[];
          for (const b of buttons) {
            const txt = (b.textContent || "").replace(/\s+/g, " ").trim();
            if (reApply.test(txt) || b.matches('[data-test="apply-button"], #apply_button')) {
              return { kind: "button", href: "", text: txt };
            }
          }
          return null;
        }).catch(() => null);

        if (!applyTrigger) break;

        if (applyTrigger.kind === "link" && applyTrigger.href) {
          try {
            await validateBrowserURL(applyTrigger.href);
            await page.goto(applyTrigger.href, { waitUntil: "domcontentloaded", timeout: 25000 });
            this.learnedSkill.recordApplyTrigger(curHost, applyTrigger.text);
            await page.waitForTimeout(900);
          } catch { break; }
        } else if (applyTrigger.kind === "button" && applyTrigger.text) {
          try {
            const btn = page.locator(`button:has-text("${applyTrigger.text.replace(/"/g, '\\"')}"), [data-test="apply-button"], #apply_button`).first();
            if ((await btn.count()) > 0 && (await btn.isVisible())) {
              await Promise.all([
                page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 10000 }).catch(() => { }),
                btn.click({ timeout: 4000 }).catch(() => { }),
              ]);
              this.learnedSkill.recordApplyTrigger(curHost, applyTrigger.text);
              await page.waitForTimeout(900);
            } else { break; }
          } catch { break; }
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
            filled_fields: [],
            missing_fields: [],
            validation_errors: [],
            steps_completed: 0,
          };
        }
        hasAppForm = await checkHasAppForm();
      }

      if (!hasAppForm) {
        const shot = await this.saveScreenshot(page, "no_app_form");
        return {
          ok: false,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          filled_fields: [],
          missing_fields: [],
          validation_errors: ["No application form detected on page or external redirect target; skipped cleanly to avoid noise."],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: 0,
          error: "No application form detected on page",
        };
      }

      const filledFields: string[] = [];

      // Universal smart control filler: supports native <select>, React-Select / ARIA comboboxes, and text inputs!
      const fillSmartControl = async (loc: ReturnType<Page["locator"]>, value: string): Promise<boolean> => {
        if (!value || !value.trim()) return false;
        const info = await loc.evaluate((el) => ({
          tag: el.tagName.toLowerCase(),
          role: (el.getAttribute("role") || "").toLowerCase(),
          autoComplete: (el.getAttribute("aria-autocomplete") || "").toLowerCase(),
          cls: (el.className || "").toString().toLowerCase(),
          hasPopup: (el.getAttribute("aria-haspopup") || "").toLowerCase(),
        })).catch(() => ({ tag: "input", role: "", autoComplete: "", cls: "", hasPopup: "" }));

        if (info.tag === "select") {
          await loc.selectOption({ label: value }, { timeout: 1500 }).catch(async () => {
            await loc.selectOption({ value }, { timeout: 1500 }).catch(async () => {
              await loc.selectOption({ label: "Other / International" }, { timeout: 800 }).catch(async () => {
                await loc.selectOption({ label: "Other" }, { timeout: 800 }).catch(async () => {
                  await loc.selectOption({ index: 1 }, { timeout: 600 }).catch(() => { });
                });
              });
            });
          });
          return true;
        }

        // React-Select / ARIA Combobox (Greenhouse, Lever, Ashby, SmartRecruiters, Workday!)
        if (info.role === "combobox" || info.autoComplete === "list" || info.autoComplete === "both" || info.cls.includes("select__input") || info.hasPopup === "listbox") {
          try {
            await loc.scrollIntoViewIfNeeded({ timeout: 1500 }).catch(() => { });
            await loc.click({ timeout: 2000, force: true });
            await page.waitForTimeout(180);
            // Type search text to filter dropdown options
            await loc.fill(value, { timeout: 2000 }).catch(async () => {
              await page.keyboard.type(value, { delay: 20 }).catch(() => { });
            });
            await page.waitForTimeout(450);

            // Try clicking exact/partial matching [role="option"] first
            const options = page.locator('[role="option"]:visible, .select__option:visible');
            let optCount = await options.count().catch(() => 0);

            // SELF-LEARNING OPTION DISCOVERY: if typing `value` (e.g. "Yes") filtered options to 0
            // (because options are phrased like "I am willing to relocate"), clear filter so ALL options appear!
            if (optCount === 0) {
              await loc.fill("", { timeout: 1500 }).catch(() => { });
              await page.waitForTimeout(350);
              optCount = await options.count().catch(() => 0);
            }

            if (optCount > 0) {
              const lowerVal = value.toLowerCase();
              const allTexts: string[] = [];
              for (let i = 0; i < Math.min(optCount, 20); i++) {
                allTexts.push(((await options.nth(i).textContent().catch(() => "")) || "").trim());
              }
              let pickIdx = allTexts.findIndex((t) => t.toLowerCase() === lowerVal);
              if (pickIdx < 0) pickIdx = allTexts.findIndex((t) => t.toLowerCase().startsWith(lowerVal));
              if (pickIdx < 0) pickIdx = allTexts.findIndex((t) => t.toLowerCase().includes(lowerVal));
              if (pickIdx < 0 && lowerVal === "yes") {
                pickIdx = allTexts.findIndex((t) => /willing to relocate|open to relocat|relocat|yes|agree|confirm|require/i.test(t));
              }
              if (pickIdx < 0 && lowerVal === "no") {
                pickIdx = allTexts.findIndex((t) => /\bno\b|not |do not/i.test(t));
              }
              if (pickIdx < 0) pickIdx = 0;
              await options.nth(pickIdx).click({ timeout: 1500, force: true }).catch(() => { });
              await page.waitForTimeout(150);
              return true;
            }
            // Fallback: ArrowDown + Enter commits React-Select highlighted option
            await page.keyboard.press("ArrowDown").catch(() => { });
            await page.waitForTimeout(100);
            await page.keyboard.press("Enter").catch(() => { });
            await page.waitForTimeout(150);
            return true;
          } catch {
            return false;
          }
        }

        await loc.fill(value, { timeout: 2500 }).catch(() => { });
        return true;
      };

      const tryFill = async (selectors: string[], value: string | undefined, label: string) => {
        if (!value || !value.trim()) return;
        for (const sel of selectors) {
          const loc = page.locator(sel).first();
          if ((await loc.count()) > 0 && (await loc.isVisible())) {
            const ok = await fillSmartControl(loc, value);
            if (ok) {
              filledFields.push(label);
              return;
            }
          }
        }
      };

      const formHost = (() => { try { return new URL(page.url()).hostname; } catch { return ""; } })();
      const f: Record<string, string> = { ...(req.fields || {}), source: (req.fields || {}).source || "Job Board" };

      const fillCurrentStep = async () => {
        // 1. Apply any previously self-learned selectors for this domain FIRST (self-correcting against latest classifier!)
        const learnedDomain = this.learnedSkill.getDomain(formHost);
        if (learnedDomain && learnedDomain.field_rules.length > 0) {
          for (const rule of learnedDomain.field_rules) {
            const verifiedKey = inferFieldKeyFromLabel(rule.label_sample) || rule.field_key;
            if (verifiedKey !== rule.field_key) continue; // self-correct stale rule
            const val = resolveTruthfulScreeningAnswer(verifiedKey, rule.label_sample, f);
            if (val && val.trim() && !filledFields.includes(verifiedKey)) {
              await tryFill([rule.selector], val, verifiedKey);
            }
          }
        }

        // 2. Standard multilingual EN/DE selectors
        await tryFill(['input[name="first_name"]', 'input[id="first_name"]', 'input[name*="first" i]', 'input[name*="vorname" i]', 'input[id*="vorname" i]', 'input[placeholder*="vorname" i]'], f.first_name, "first_name");
        await tryFill(['input[name="last_name"]', 'input[id="last_name"]', 'input[name*="last" i]', 'input[name*="nachname" i]', 'input[id*="nachname" i]', 'input[placeholder*="nachname" i]'], f.last_name, "last_name");
        await tryFill(['input[name="full_name"]', 'input[name="name"]', 'input[placeholder*="ihr name" i]'], f.full_name, "full_name");
        await tryFill(['form:not([action*="subscribe"]) input[type="email"]', 'form:not([action*="newsletter"]) input[name="email"]', 'input[id="email"]', 'input[name*="e-mail" i]', 'input[placeholder*="e-mail" i]'], f.email, "email");
        await tryFill(['input[type="tel"]', 'input[name*="phone" i]', 'input[name*="tel" i]', 'input[placeholder*="telefon" i]'], f.phone, "phone");
        await tryFill(['select[name*="country" i]', 'input[name*="country" i]', 'select[name*="land" i]', 'input[name*="land" i]'], f.country, "country");
        await tryFill(['input[name*="city" i]', 'input[name*="stadt" i]', 'input[name*="ort" i]'], f.city, "city");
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
          'textarea[name*="message" i]',
          'textarea[name*="nachricht" i]',
          'textarea[placeholder*="cover" i]',
          'textarea[placeholder*="anschreiben" i]',
          'textarea[placeholder*="message" i]',
          'form:not([action*="subscribe"]) textarea',
        ], f.cover_letter, "cover_letter_text");

        // 3. Self-Learning Universal Label Scanner: dynamically maps ANY custom ATS field (e.g. Greenhouse question_12345,
        // React-Select Country/Location/Screening dropdowns) by inspecting visible <label>, aria-label, placeholder, and nearby text!
        const dynamicCandidates = await page.evaluate(() => {
          const out: Array<{ selector: string; label: string; tag: string; type: string; isCombobox: boolean }> = [];
          const els = Array.from(document.querySelectorAll("input, textarea, select")) as Array<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>;
          for (const el of els) {
            const tag = el.tagName.toLowerCase();
            const type = (el.getAttribute("type") || "text").toLowerCase();
            if (["hidden", "submit", "button", "checkbox", "radio", "file", "password"].includes(type)) continue;
            const role = (el.getAttribute("role") || "").toLowerCase();
            const isCombobox = role === "combobox" || (el.getAttribute("aria-autocomplete") || "").length > 0 || (el.className || "").toString().toLowerCase().includes("select__input");
            // For non-combobox inputs, skip if already filled; for comboboxes, skip if parent container already shows a selected single-value pill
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
              const fieldWrap = el.closest('.field, .select, [class*="field"], [class*="question"]');
              const lbl = fieldWrap?.querySelector("label");
              if (lbl) label = (lbl.textContent || "").trim();
            }
            if (!label) {
              label = el.getAttribute("aria-label") || el.getAttribute("placeholder") || el.getAttribute("name") || "";
            }
            let selector = "";
            if (el.id) selector = `${tag}#${CSS.escape(el.id)}`;
            else if (el.getAttribute("name")) selector = `${tag}[name="${el.getAttribute("name")!.replace(/"/g, '\\"')}"]`;
            if (selector && label) {
              out.push({ selector, label: label.replace(/\s+/g, " ").trim().slice(0, 160), tag, type, isCombobox });
            }
          }
          return out.slice(0, 40);
        }).catch(() => []);

        for (const cand of dynamicCandidates) {
          const key = inferFieldKeyFromLabel(cand.label);
          if (!key) continue;
          const val = resolveTruthfulScreeningAnswer(key, cand.label, f);
          if (!val || !val.trim()) continue;
          try {
            const loc = page.locator(cand.selector).first();
            if ((await loc.count()) > 0 && (await loc.isVisible())) {
              const ok = await fillSmartControl(loc, val);
              if (ok) {
                filledFields.push(`learned:${key}`);
                this.learnedSkill.recordFieldMapping(formHost, cand.selector, cand.label, key);
              }
            }
          } catch { }
        }

        // 4. Universal File Upload Handler (works even on hidden <input type="file"> behind custom ATS Attach buttons!)
        const fileInputs = page.locator('input[type="file"]');
        const fileCount = await fileInputs.count();
        if (fileCount > 0) {
          let cvDone = filledFields.includes("cv_upload");
          let clDone = filledFields.includes("cover_letter_upload");
          for (let i = 0; i < fileCount; i++) {
            const inp = fileInputs.nth(i);
            const meta = await inp.evaluate((el) => {
              const id = el.id || "";
              const lbl = id ? document.querySelector(`label[for="${CSS.escape(id)}"]`)?.textContent || "" : "";
              const containerTxt = (el.closest("div, section, li, label")?.textContent || "").slice(0, 120);
              return `${el.getAttribute("name") || ""} ${id} ${lbl} ${containerTxt}`.toLowerCase();
            }).catch(() => "");
            if (!clDone && req.cover_letter_path && fs.existsSync(req.cover_letter_path) && /cover|anschreiben|letter|motivation/.test(meta)) {
              await inp.setInputFiles(req.cover_letter_path).catch(() => { });
              filledFields.push("cover_letter_upload");
              clDone = true;
            } else if (!cvDone && req.cv_file_path && fs.existsSync(req.cv_file_path)) {
              await inp.setInputFiles(req.cv_file_path).catch(() => { });
              filledFields.push("cv_upload");
              cvDone = true;
            }
          }
          // Greenhouse Cover Letter "Enter manually" fallback if cover letter wasn't uploaded via file input
          if (!clDone && !filledFields.includes("cover_letter_text") && f.cover_letter && f.cover_letter.trim()) {
            const enterManualBtn = page.locator('button:has-text("Enter manually"):visible').last();
            if ((await enterManualBtn.count()) > 0) {
              await enterManualBtn.click({ timeout: 2000 }).catch(() => { });
              await page.waitForTimeout(250);
              await tryFill(['textarea[name*="cover" i]', 'textarea#cover_letter_text', 'form textarea'], f.cover_letter, "cover_letter_text");
            }
          }
        }
      };

      await fillCurrentStep();

      let stepsCompleted = 1;

      // Advance multi-step wizard (up to 3 Next/Continue/Weiter steps) and re-run universal filler on each step!
      for (let s = 0; s < 3; s++) {
        const nextBtn = page.locator('#next-step-btn:visible, button:has-text("Next Step"):visible, button:has-text("Continue"):visible, button:has-text("Weiter"):visible, button:has-text("Nächster Schritt"):visible, button:has-text("Fortfahren"):visible').first();
        if ((await nextBtn.count()) > 0 && (await nextBtn.isVisible())) {
          await nextBtn.click({ timeout: 3000 }).catch(() => { });
          await page.waitForTimeout(500);
          stepsCompleted += 1;
          await fillCurrentStep();
        } else {
          break;
        }
      }

      // Check for legal/work-auth/GDPR/privacy checkboxes (including custom-styled visually hidden checkboxes like Greenhouse Acknowledge/Confirm!)
      const allFormCheckboxes = page.locator('form input[type="checkbox"], input[type="checkbox"]');
      const cbCount = await allFormCheckboxes.count();
      const legalConsentRequired = cbCount > 0;

      // Stop here for human review if not authorized to submit OR legal consent not explicitly confirmed
      if (!req.submit || (legalConsentRequired && !req.confirm_legal)) {
        const shot = await this.saveScreenshot(page, "staged_form");
        return {
          ok: true,
          submitted: false,
          confirmed: false,
          reference_number: "",
          confirmation_text: "",
          screenshot_path: shot,
          filled_fields: filledFields,
          missing_fields: [],
          validation_errors: [],
          challenge_detected: false,
          legal_consent_required: legalConsentRequired,
          steps_completed: stepsCompleted,
        };
      }

      // User explicitly authorized submission & legal declarations!
      const checkAuthorizedConsents = async () => {
        const cbs = page.locator('form input[type="checkbox"], input[type="checkbox"]');
        const cnt = await cbs.count();
        for (let i = 0; i < cnt; i++) {
          const cb = cbs.nth(i);
          const meta = await cb.evaluate((el) => {
            const id = el.id || "";
            const lbl = (id ? document.querySelector(`label[for="${CSS.escape(id)}"]`)?.textContent : "") || el.closest("label")?.textContent || el.closest("div")?.textContent || "";
            return { checked: (el as HTMLInputElement).checked, text: lbl.toLowerCase().slice(0, 180) };
          }).catch(() => ({ checked: true, text: "" }));
          if (meta.checked) continue;
          // Skip newsletter/marketing opt-ins; check privacy/GDPR/acknowledge/required legal boxes
          if (/newsletter|marketing|promotional|updates/.test(meta.text) && !/privacy|acknowledge|confirm|consent|terms|gdpr|datenschutz/.test(meta.text)) {
            continue;
          }
          await cb.check({ force: true, timeout: 1500 }).catch(async () => {
            await cb.click({ force: true, timeout: 1500 }).catch(() => { });
          });
        }
        // Also handle ARIA [role="checkbox"] custom components (e.g. Greenhouse Acknowledge/Confirm)
        const ariaCbs = page.locator('[role="checkbox"][aria-checked="false"]:visible');
        const ariaCnt = await ariaCbs.count().catch(() => 0);
        for (let i = 0; i < Math.min(ariaCnt, 6); i++) {
          await ariaCbs.nth(i).click({ force: true, timeout: 1500 }).catch(() => { });
        }
        // Trigger DOM click directly on unchecked required/privacy checkboxes (fires React synthetic onChange cleanly even behind SVG overlays!)
        await page.evaluate(() => {
          document.querySelectorAll<HTMLInputElement>('form input[type="checkbox"], input[type="checkbox"]').forEach((cb) => {
            if (cb.checked) return;
            const id = cb.id || "";
            const lbl = (id ? document.querySelector(`label[for="${CSS.escape(id)}"]`)?.textContent : "") || cb.closest("label, div, fieldset")?.textContent || "";
            const txt = lbl.toLowerCase();
            if (/newsletter|marketing|promotional/.test(txt) && !/privacy|acknowledge|confirm|consent|terms|gdpr|datenschutz/.test(txt)) return;
            cb.click();
          });
        }).catch(() => { });
      };

      await checkAuthorizedConsents();

      // Priority-ordered submit button lookup (NEVER match a top-of-page "Apply" anchor button before a real bottom-of-form Submit button!)
      const submitSelectors = [
        '#submit-application-btn:visible',
        'form button[type="submit"]:visible',
        'form input[type="submit"]:visible',
        'button:has-text("Submit application"):visible',
        'button:has-text("Submit Application"):visible',
        'button:has-text("Bewerbung absenden"):visible',
        'button:has-text("Jetzt bewerben"):visible',
        'button:has-text("Absenden"):visible',
        'button:has-text("Abschicken"):visible',
        'button[type="submit"]:visible',
        'input[type="submit"]:visible',
        'button:has-text("Submit"):visible',
        'button:has-text("Bewerben"):visible',
        'button:has-text("Apply"):visible',
      ];
      const findSubmitBtn = async () => {
        for (const sel of submitSelectors) {
          const loc = page.locator(sel).last();
          if ((await loc.count()) > 0 && (await loc.isVisible())) {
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
          filled_fields: filledFields,
          error: "Visible submit button not found on application form",
        };
      }

      const inspectPostSubmit = () =>
        page.evaluate(() => {
          const text = (document.body?.innerText || "").trim();
          const refEl = document.querySelector("#reference-number");
          let ref = refEl?.textContent?.trim() || "";
          if (!ref) {
            const m = text.match(/(?:APP|REF|REQ|CONF)[-_][A-Z0-9-]{4,20}/i);
            if (m) ref = m[0];
          }
          const confirmed = /successfully submitted|thank you for applying|thank you for your application|application received|application confirmed|we have received your application|application has been sent|we've received your application|eingangsbestätigung|vielen dank für ihre bewerbung|bewerbung.*erfolgreich/i.test(text);
          const duplicate = /duplicate application|already applied|already received/i.test(text);
          const otpMatch = text.match(/(?:a verification code was sent[^\n.]{0,180}\.?|enter the \d+-character code[^\n.]{0,140}\.?|verification code[^\n.]{0,120})/i);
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
        });

      await Promise.all([
        page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 12000 }).catch(() => { }),
        submitBtn.click({ timeout: 5000 }).catch(() => { }),
      ]);
      await page.waitForTimeout(1800);

      let verify = await inspectPostSubmit();

      // SELF-LEARNING REPAIR PASS: if submission wasn't confirmed and validation errors / missing fields remain,
      // re-run the adaptive combobox/checkbox/field filler to repair missed fields and retry Submit once!
      if (!verify.confirmed && !verify.duplicate && !verify.otpRequired && (verify.missing.length > 0 || verify.errors.length > 0)) {
        if (!(await detectChallenge())) {
          await fillCurrentStep();
          await checkAuthorizedConsents();
          const retrySubmit = await findSubmitBtn();
          if (retrySubmit) {
            await Promise.all([
              page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 12000 }).catch(() => { }),
              retrySubmit.click({ timeout: 5000 }).catch(() => { }),
            ]);
            await page.waitForTimeout(2500);
            verify = await inspectPostSubmit();
          }
        }
      }

      const postShot = await this.saveScreenshot(page, verify.otpRequired ? "otp_required" : "confirmation");

      // If the employer sent an email OTP / verification code (e.g. Greenhouse 8-char security code),
      // keep this live Playwright page open for up to 15 minutes so the user can enter their email code via Jobtex UI!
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
          filled_fields: filledFields,
          missing_fields: [],
          validation_errors: [],
          challenge_detected: false,
          legal_consent_required: false,
          steps_completed: stepsCompleted,
        };
      }

      const hasRealFormFill = filledFields.some((k) =>
        ["first_name", "last_name", "full_name", "cv_upload", "cover_letter_upload", "learned:first_name", "learned:full_name", "learned:email"].includes(k)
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
      this.learnedSkill.recordOutcome(formHost, verify.confirmed && !verify.duplicate, finalBlockers);

      return {
        ok: !verify.duplicate,
        submitted: true,
        confirmed: verify.confirmed && !verify.duplicate,
        reference_number: verify.ref,
        confirmation_text: verify.text,
        screenshot_path: postShot,
        filled_fields: filledFields,
        missing_fields: verify.missing,
        validation_errors: verify.duplicate ? ["Employer reported duplicate application"] : verify.errors,
        challenge_detected: false,
        legal_consent_required: false,
        steps_completed: stepsCompleted,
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

    const { page, cleanup, domain } = sess;
    try {
      // Case 1: Multi-box single-character OTP inputs (e.g. Greenhouse 8 boxes: input[id*="security-input"] or input[maxlength="1"])
      const multiBoxes = page.locator('input[id*="security-input" i]:visible, input[data-testid*="security" i]:visible, input[maxlength="1"]:visible');
      const boxCount = await multiBoxes.count().catch(() => 0);
      if (boxCount >= 4) {
        const chars = code.split("");
        for (let i = 0; i < Math.min(boxCount, chars.length); i++) {
          const box = multiBoxes.nth(i);
          await box.click({ force: true, timeout: 1500 }).catch(() => { });
          await box.fill(chars[i], { timeout: 1500 }).catch(async () => {
            await page.keyboard.type(chars[i]).catch(() => { });
          });
        }
      } else {
        // Case 2: Single OTP input field
        const singleOtp = page.locator('input[name*="security_code" i]:visible, input[autocomplete="one-time-code"]:visible, input[name*="otp" i]:visible, input[name*="code" i]:visible, input[placeholder*="code" i]:visible').first();
        if ((await singleOtp.count()) > 0) {
          await singleOtp.fill(code, { timeout: 2500 });
        } else {
          throw new Error("Could not locate OTP input field on the live browser page.");
        }
      }

      await page.waitForTimeout(300);

      // Click Submit button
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
      for (const sel of submitSelectors) {
        const loc = page.locator(sel).last();
        if ((await loc.count()) > 0 && (await loc.isVisible())) {
          await Promise.all([
            page.waitForNavigation({ waitUntil: "domcontentloaded", timeout: 15000 }).catch(() => { }),
            loc.click({ timeout: 5000 }).catch(() => { }),
          ]);
          clicked = true;
          break;
        }
      }
      if (!clicked) {
        await page.keyboard.press("Enter").catch(() => { });
      }
      await page.waitForTimeout(2500);

      const postShot = await this.saveScreenshot(page, "otp_confirmation");
      const verify = await page.evaluate(() => {
        const text = (document.body?.innerText || "").trim();
        let ref = "";
        const m = text.match(/(?:APP|REF|REQ|CONF)[-_][A-Z0-9-]{4,20}/i);
        if (m) ref = m[0];
        const confirmed = /successfully submitted|thank you for applying|thank you for your application|application received|application confirmed|we have received your application|application has been sent|we've received your application|your application has been submitted|eingangsbestätigung|vielen dank für ihre bewerbung/i.test(text);
        const invalidCode = /invalid.*code|incorrect.*code|expired.*code|try again/i.test(text);
        return { text: text.slice(0, 1500), ref, confirmed, invalidCode };
      });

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
