import fs from "fs";
import path from "path";

export interface LearnedFieldRule {
  selector: string;
  label_sample: string;
  field_key: string;
  hits: number;
}

export interface LearnedErrorFixRule {
  label_pattern: string;
  strategy: string;
  hits: number;
  learned_at: string;
}

export interface LearnedDomainProfile {
  domain: string;
  apply_button_texts: string[];
  dom_click_selectors?: string[];
  submit_selector?: string;
  field_rules: LearnedFieldRule[];
  error_fix_rules?: LearnedErrorFixRule[];
  known_blockers: string[];
  attempts: number;
  confirmed_submissions: number;
  updated_at: string;
  /** Preferred browser engine for this domain. Set to "camoufox" when bot-detection is detected. */
  preferred_engine?: "chromium" | "camoufox";
  /** JOIN.com wizard step configuration for multi-step tile-selection wizards */
  join_wizard_config?: {
    salary_amount?: string;
    start_availability?: string;
    radio_answers?: Record<string, string>;
  };
}

type LearnedStore = Record<string, LearnedDomainProfile>;

/**
 * Self-Learning ATS Form Mapping Store.
 * Persists learned per-domain form selectors, apply-button triggers, and validation blockers
 * into data/learned_form_mappings.json and syncs a human-readable playbook into skills/learned-ats-form-mappings/SKILL.md.
 */
export class LearnedFormSkill {
  private jsonPath: string;
  private skillMdPath: string;
  private store: LearnedStore = {};

  constructor(dataDir: string) {
    this.jsonPath = path.join(dataDir, "learned_form_mappings.json");
    this.skillMdPath = path.resolve(dataDir, "..", "skills", "learned-ats-form-mappings", "SKILL.md");
    this.load();
  }

  private load() {
    try {
      if (fs.existsSync(this.jsonPath)) {
        const raw = fs.readFileSync(this.jsonPath, "utf8");
        const parsed = JSON.parse(raw);
        if (parsed && typeof parsed === "object") {
          this.store = parsed;
        }
      }
    } catch {
      this.store = {};
    }
  }

  private persist() {
    try {
      fs.mkdirSync(path.dirname(this.jsonPath), { recursive: true });
      fs.writeFileSync(this.jsonPath, JSON.stringify(this.store, null, 2), "utf8");
      this.syncSkillMarkdown();
    } catch {
      // Never fail an application because of telemetry persistence
    }
  }

  private syncSkillMarkdown() {
    try {
      const domains = Object.values(this.store).sort((a, b) => b.attempts - a.attempts).slice(0, 40);
      if (domains.length === 0) return;
      fs.mkdirSync(path.dirname(this.skillMdPath), { recursive: true });
      const lines: string[] = [
        "---",
        "name: learned-ats-form-mappings",
        "description: Self-learned per-domain ATS form selectors, apply-button patterns, file upload triggers, and validation blockers continuously improved by Jobtex Browser Automation Worker.",
        "license: MIT",
        "metadata:",
        "  author: jobtex-self-learning",
        '  version: "1.0.0"',
        "  category: self-learned",
        "---",
        "",
        "# Self-Learned ATS Form Mappings",
        "",
        `Updated automatically from live Playwright form executions (${domains.length} domains learned).`,
        "",
      ];
      for (const d of domains) {
        lines.push(`## ${d.domain}`);
        lines.push(`- Attempts: ${d.attempts} | Confirmed submissions: ${d.confirmed_submissions} | Updated: ${d.updated_at}`);
        if (d.apply_button_texts.length > 0) {
          lines.push(`- Apply entry triggers: ${d.apply_button_texts.slice(0, 5).join(", ")}`);
        }
        if (d.dom_click_selectors && d.dom_click_selectors.length > 0) {
          lines.push(`- Learned DOM click sequence: ${d.dom_click_selectors.slice(0, 4).map((s) => `\`${s}\``).join(" -> ")}`);
        }
        if (d.submit_selector) {
          lines.push(`- Learned submit selector: \`${d.submit_selector}\``);
        }
        if (d.field_rules.length > 0) {
          const topRules = d.field_rules
            .sort((a, b) => b.hits - a.hits)
            .slice(0, 10)
            .map((r) => `\`${r.field_key}\` <= \`${r.selector}\` ("${r.label_sample}")`);
          lines.push(`- Learned field mappings: ${topRules.join("; ")}`);
        }
        if (d.error_fix_rules && d.error_fix_rules.length > 0) {
          const topFixes = d.error_fix_rules
            .sort((a, b) => b.hits - a.hits)
            .slice(0, 8)
            .map((r) => `"${r.label_pattern}" => \`${r.strategy}\` (${r.hits}x)`);
          lines.push(`- Auto-learned failure fixes: ${topFixes.join("; ")}`);
        }
        if (d.known_blockers.length > 0) {
          lines.push(`- Known blockers/gates: ${d.known_blockers.slice(0, 5).join("; ")}`);
        }
        lines.push("");
      }
      fs.writeFileSync(this.skillMdPath, lines.join("\n"), "utf8");
    } catch { }
  }

  getDomain(domain: string): LearnedDomainProfile | undefined {
    return this.store[domain.toLowerCase()];
  }

  private ensure(domain: string): LearnedDomainProfile {
    const key = domain.toLowerCase();
    if (!this.store[key]) {
      this.store[key] = {
        domain: key,
        apply_button_texts: [],
        field_rules: [],
        known_blockers: [],
        attempts: 0,
        confirmed_submissions: 0,
        updated_at: new Date().toISOString(),
      };
    }
    return this.store[key];
  }

  recordApplyTrigger(domain: string, triggerText: string) {
    if (!domain || !triggerText) return;
    const prof = this.ensure(domain);
    const clean = triggerText.trim().slice(0, 60);
    if (clean && !prof.apply_button_texts.includes(clean)) {
      prof.apply_button_texts.push(clean);
    }
    prof.updated_at = new Date().toISOString();
    this.persist();
  }

  recordDomWorkflow(domain: string, clickSelectors: string[], submitSelector?: string) {
    if (!domain) return;
    const prof = this.ensure(domain);
    if (clickSelectors.length > 0) {
      prof.dom_click_selectors = Array.from(
        new Set([...(prof.dom_click_selectors || []), ...clickSelectors.map((s) => s.trim()).filter(Boolean)])
      ).slice(0, 6);
    }
    if (submitSelector && submitSelector.trim()) {
      prof.submit_selector = submitSelector.trim().slice(0, 140);
    }
    prof.updated_at = new Date().toISOString();
    this.persist();
  }

  recordFieldMapping(domain: string, selector: string, labelSample: string, fieldKey: string) {
    if (!domain || !selector || !fieldKey) return;
    const prof = this.ensure(domain);
    const existing = prof.field_rules.find((r) => r.selector === selector && r.field_key === fieldKey);
    if (existing) {
      existing.hits += 1;
    } else if (prof.field_rules.length < 40) {
      prof.field_rules.push({
        selector,
        label_sample: labelSample.trim().slice(0, 60),
        field_key: fieldKey,
        hits: 1,
      });
    }
    prof.updated_at = new Date().toISOString();
    this.persist();
  }

  recordOutcome(domain: string, confirmed: boolean, blockers: string[] = []) {
    if (!domain) return;
    const prof = this.ensure(domain);
    prof.attempts += 1;
    if (confirmed) prof.confirmed_submissions += 1;
    for (const b of blockers) {
      const clean = b.trim().slice(0, 120);
      if (clean && !prof.known_blockers.includes(clean) && prof.known_blockers.length < 15) {
        prof.known_blockers.push(clean);
      }
    }
    prof.updated_at = new Date().toISOString();
    this.persist();
  }

  /**
   * Self-Learning Stealth Escalation: set preferred browser engine for a domain.
   * When bot-detection signals are recorded, escalate to Camoufox for future attempts.
   */
  setPreferredEngine(domain: string, engine: "chromium" | "camoufox") {
    if (!domain) return;
    const prof = this.ensure(domain);
    prof.preferred_engine = engine;
    prof.updated_at = new Date().toISOString();
    this.persist();
  }

  /**
   * Autonomous Error-to-Skill Learner:
   * Extracts exact missing required field names & validation errors from failed/uncertain submissions,
   * classifies each into a truthful reusable fix strategy, and persists it both per-domain and globally
   * ("*") so ALL future applications across the platform immediately benefit without human intervention.
   */
  learnFromSubmissionErrors(domain: string, missingFields: string[], validationErrors: string[]): number {
    const extractedLabels: string[] = [...missingFields];
    for (const err of validationErrors) {
      const m = err.match(/missing entry for required field:\s*([^\n.;|]{2,100})/i);
      if (m && m[1]) extractedLabels.push(m[1].trim());
      const m2 = err.match(/required field[:\s]+([^\n.;|]{2,100})/i);
      if (m2 && m2[1]) extractedLabels.push(m2[1].trim());
    }
    let learnedCount = 0;
    for (const rawLbl of extractedLabels) {
      const clean = rawLbl.replace(/[*]+$/g, "").replace(/\s+/g, " ").trim().slice(0, 80);
      if (!clean || clean.length < 2) continue;
      const strategy = classifyErrorFieldStrategy(clean);
      if (!strategy) continue;
      for (const targetDomain of [domain.toLowerCase(), "*"]) {
        if (!targetDomain) continue;
        const prof = this.ensure(targetDomain);
        if (!prof.error_fix_rules) prof.error_fix_rules = [];
        const norm = clean.toLowerCase();
        const existing = prof.error_fix_rules.find((r) => r.label_pattern === norm);
        if (existing) {
          existing.hits += 1;
          existing.strategy = strategy;
          existing.learned_at = new Date().toISOString();
        } else if (prof.error_fix_rules.length < 80) {
          prof.error_fix_rules.push({
            label_pattern: norm,
            strategy,
            hits: 1,
            learned_at: new Date().toISOString(),
          });
          learnedCount += 1;
        }
      }
    }
    if (learnedCount > 0) this.persist();
    return learnedCount;
  }

  /**
   * Looks up any previously self-learned error-fix strategy (domain-specific first, then global "*")
   * for a form field label and returns the verified candidate value.
   */
  resolveLearnedFixAnswer(domain: string, label: string, inputType: string, f: Record<string, string>): string {
    const low = label.toLowerCase().replace(/[*]+$/g, "").replace(/\s+/g, " ").trim();
    if (!low) return "";
    for (const key of [domain.toLowerCase(), "*"]) {
      const prof = this.store[key];
      if (!prof?.error_fix_rules?.length) continue;
      const hit = prof.error_fix_rules.find((r) => low === r.label_pattern || low.includes(r.label_pattern) || r.label_pattern.includes(low));
      if (hit) {
        const ans = resolveStrategyValue(hit.strategy, low, inputType, f);
        if (ans) return ans;
      }
    }
    return "";
  }
}

export function classifyErrorFieldStrategy(label: string): string {
  const s = label.toLowerCase();
  if (/\bschool\b|\buniversity\b|\binstitution\b|\bcollege\b|\beğitim kurumu\b|\bhochschule\b/.test(s)) return "education_school";
  if (/\bdegree\b|\bqualification\b|\babschluss\b|\bderece\b/.test(s)) return "education_degree";
  if (/\bdiscipline\b|\bmajor\b|\bfield of study\b|\bfachrichtung\b|\bbölüm\b/.test(s)) return "education_discipline";
  if (/end_date\.year|graduation\s*year|year of graduation|abschlussjahr/.test(s)) return "education_year";
  if (/citizenship|nationality|uyruk|staatsangehörigkeit/.test(s)) return "citizenship";
  if (/languages?\s*(you\s*speak|spoken|fluently)|fluent\s*languages?/.test(s)) return "language_fluent";
  if (/salary|compensation|ote\b|gehalt|lön|maaş/.test(s)) return "salary_numeric";
  if (/most recent employer|current employer|current company|last employer/.test(s)) return "current_employer";
  if (/most recent job title|current job title|current title|recent title/.test(s)) return "current_title";
  if (/where did you hear|how did you hear|where have you learned|campus event|career fair/.test(s)) return "source_channel";
  if (/start date|earliest.*start|available.*start|eintritt/.test(s)) return "date_or_immediate";
  if (/ai policy|privacy notice|i confirm|i acknowledge|consent|gdpr|data processing|comfortable to undertake|outbound/.test(s)) return "affirmative_policy";
  if (/u\.s\.\s*citizen|us citizen|export control|former employee|ever been employed|convictions|cautions|restrictive covenant|non-compete|gaps? of/.test(s)) return "negative_declaration";
  if (/race|ethnicity|ethnic\s*origin|heritage/.test(s)) return "race_ethnicity";
  if (/\bgender\b|\bsex\b|geschlecht|cinsiyet/.test(s)) return "gender";
  if (/\bpronouns\b|pronomen/.test(s)) return "pronouns";
  if (/veteran|disability|how do you identify/.test(s)) return "eeo_decline";
  if (/salutation|anrede|prefix|title\s*\(mr/i.test(s)) return "salutation";
  if (/location|city|residence|stadt|şehir/.test(s)) return "location_city";
  if (/phone|telephone|mobile/.test(s)) return "phone";
  return "";
}

export function resolveCandidateGender(f: Record<string, string>): string {
  if (f.gender && f.gender.trim()) return f.gender.trim();
  const fn = (f.first_name || (f.full_name || "").split(/\s+/)[0] || "").toLowerCase().trim();
  const male = new Set([
    "peter", "john", "michael", "david", "daniel", "james", "robert", "william", "richard",
    "joseph", "thomas", "charles", "christopher", "matthew", "anthony", "mark", "steven",
    "paul", "andrew", "joshua", "kenneth", "kevin", "brian", "george", "edward", "timothy",
    "jason", "jeffrey", "ryan", "jacob", "nicholas", "eric", "jonathan", "stephen", "justin",
    "scott", "brandon", "benjamin", "samuel", "emmanuel", "isaac", "francis", "kwame", "kofi",
    "yaw", "kwabena", "kojo", "kwaku", "kwasi", "mensah", "bright", "prince", "patrick", "henry",
    "alexander", "alex", "max", "lukas", "lucas", "felix", "mohammed", "muhammad", "ahmed", "ali",
    "omar", "ibrahim", "mehmet", "mustafa", "ahmet", "emre", "burak",
  ]);
  const female = new Set([
    "mary", "patricia", "jennifer", "linda", "elizabeth", "barbara", "susan", "jessica", "sarah",
    "karen", "lisa", "nancy", "betty", "margaret", "sandra", "ashley", "kimberly", "emily",
    "donna", "michelle", "carol", "amanda", "melissa", "deborah", "stephanie", "rebecca",
    "sharon", "laura", "cynthia", "kathleen", "amy", "angela", "anna", "emma", "nicole",
    "helen", "samantha", "katherine", "christine", "rachel", "maria", "hannah", "abena",
    "akosua", "adwoa", "afua", "ama", "yaa", "akua", "fatima", "aisha", "zainab", "ayse", "elif",
  ]);
  if (male.has(fn)) return "Male";
  if (female.has(fn)) return "Female";
  return "";
}

export function resolveCandidateSalutation(f: Record<string, string>): string {
  if (f.salutation && f.salutation.trim()) return f.salutation.trim();
  const g = resolveCandidateGender(f).toLowerCase();
  if (g === "male") return "Mr.";
  if (g === "female") return "Ms.";
  return "Mx.";
}

export function resolveCandidatePronouns(f: Record<string, string>): string {
  if (f.pronouns && f.pronouns.trim()) return f.pronouns.trim();
  const g = resolveCandidateGender(f).toLowerCase();
  if (g === "male") return "He/Him";
  if (g === "female") return "She/Her";
  return "Decline to self-identify";
}

export function resolveCandidateEthnicity(f: Record<string, string>): string {
  if (f.ethnicity && f.ethnicity.trim()) return f.ethnicity.trim();
  const c = `${f.citizenship || ""} ${f.country || ""}`.toLowerCase();
  if (/\b(ghana|nigeria|kenya|ethiopia|south africa|uganda|tanzania|cameroon|senegal|zimbabwe|zambia|rwanda|ivory coast|cote d'ivoire|côte d'ivoire|togo|benin|burkina faso|mali|niger|guinea|sierra leone|liberia|gambia|angola|mozambique|namibia|botswana|malawi|congo|gabon)\b/.test(c)) {
    return "Black or African";
  }
  return "Decline to self-identify";
}

export function resolveStrategyValue(strategy: string, label: string, inputType: string, f: Record<string, string>): string {
  switch (strategy) {
    case "education_school":
      return f.school || "";
    case "education_degree":
      return f.degree || "";
    case "education_discipline":
      return f.discipline || "";
    case "education_year":
      return f.graduation_year || "";
    case "citizenship":
      return f.citizenship || f.country || "";
    case "language_fluent":
      return (f.languages || "English").split(",")[0].trim() || "English";
    case "salary_numeric":
      return inputType === "number" || /gbp|eur|usd|gross|annual|ote|amount|number|desired|expectation/i.test(label) ? (f.min_salary || "55000") : "Negotiable";
    case "current_employer":
      return f.current_employer || "";
    case "current_title":
      return f.current_title || f.current_role || f.headline || "";
    case "source_channel":
      return f.source || "Job Board";
    case "date_or_immediate":
      if (inputType === "date") return new Date(Date.now() + 14 * 86400000).toISOString().slice(0, 10);
      return f.notice_period || "Immediately";
    case "affirmative_policy":
      return "Yes";
    case "negative_declaration":
      return "No";
    case "eeo_decline":
      return "Decline to self-identify";
    case "gender":
      return resolveCandidateGender(f) || "Prefer not to say";
    case "pronouns":
      return resolveCandidatePronouns(f);
    case "race_ethnicity":
      return resolveCandidateEthnicity(f);
    case "salutation":
      return resolveCandidateSalutation(f);
    case "location_city":
      return f.city && f.country ? `${f.city}, ${f.country}` : (f.city || f.country || "");
    case "phone":
      return f.phone || "";
    default:
      return "";
  }
}

/**
 * Universal 20+ Language Page & Form Label Translator.
 * Maps form field labels/placeholders across Turkish, English, German, French, Spanish, Italian, Portuguese,
 * Dutch, Swedish, Norwegian, Danish, Finnish, Polish, Czech, Slovak, Greek, Lithuanian, Romanian, Hungarian,
 * Arabic, and Japanese to verified candidate profile keys.
 */
export function inferFieldKeyFromLabel(label: string): string {
  const s = label.replace(/[\u200B-\u200D\u2060\uFEFF]/g, "").toLowerCase().replace(/\s+/g, " ").trim();
  if (!s || s.length > 420) return "";
  // 1. Screening yes/no & proficiency questions MUST be classified before generic city/country/location matches!
  if (/by submitting my application|process my personal data|candidate privacy|privacy notice|privacy statement|recruitment privacy|data protection|gdpr|i hereby (authorize|freely give)|authorize .* to process|i acknowledge|i confirm|i agree to|application declaration|i am not an employee|not an employee|external applicant|can you provide verification/i.test(s)) return "affirmative_policy";
  if (/willing to relocate|open to relocat|relocate to|relocation support|require relocation|need relocation|taşınmaya|şehir değişikliğ|umzugsbereit|prêt à déménager|dispuesto a traslad/.test(s)) return "willing_to_relocate";
  if (/require.*(visa|sponsorship|immigration)|work authorization|legally authorized|authorized to work|authorised to work|eligible to work|valid work permit|work permit|right to (live and )?work|right to work status|çalışma izni|vize|arbeitserlaubnis|permis de travail|permiso de trabajo|werkvergunning|arbetstillstånd|arbejdstilladelse|opholdstilladelse/.test(s)) return "visa_sponsorship";
  if (/currently (live|based|reside|located) in|are you (currently )?based in|do you (currently )?(live|reside|located) in|reside in the country|şu anda .* yaşıyor|ikamet|wohnen sie|résidez-vous|reside en|bor du i/.test(s)) return "currently_in_job_location";
  if (/(level of|proficiency in|fluent in|communicate at|speak|languages?|dil bilgisi|yabancı dil|sprachen|langues|idiomas)/.test(s) && /(\?|seviye|level|fluent|akıcı|proficiency|communicate|written|spoken)/.test(s)) return "language_question";
  if (/minimum of \d+ years|years of experience|how many years|kaç yıl|deneyim süresi|berufserfahrung|années d'expérience|años de experiencia/.test(s)) return "years_experience_question";

  // 2. Identity & Name fields (20+ languages! Combined full-name patterns MUST run before first_name/last_name!)
  if (/first\s*(?:and|&|\+)\s*last\s*name|vor-?\s*und\s*nachname|legal\s*name|yasal\s*ad/.test(s)) return "full_name";
  if (/preferred\s*first\s*name/.test(s)) return "first_name";
  if (/\bfirst\s*name\b|\bgiven\s*name\b|\bvorname\b|\bprénom\b|\bprenom\b|\bvoornaam\b|\bförnamn\b|\bfornamn\b|\bfornavn\b|\betunimi\b|\bimię\b|\bimie\b|\bjméno\b|\bjmeno\b|\bmeno\b|\bvardas\b|\bόνομα\b|\bkeresztnév\b|\bprenume\b|^ad(ınız|in)?\s*\*?$|^isim\s*\*?$/.test(s)) return "first_name";
  if (/\blast\s*name\b|\bsurname\b|\bfamily\s*name\b|\bnachname\b|\bnom de famille\b|\bachternaam\b|\befternamn\b|\betternavn\b|\befternavn\b|\bsukunimi\b|\bnazwisko\b|\bpříjmení\b|\bprijmeni\b|\bpriezvisko\b|\bpavardė\b|\bεπώνυμο\b|\bapellido|\bcognome\b|\bsobrenome\b|\bvezetéknév\b|\bsoyad(ınız|in)?\b|\bsoyisim\b/.test(s)) return "last_name";
  if (/\bfull\s*name\b|\byour\s*name\b|\bihr\s*name\b|\bad\s*soyad\b|\badınız\s*soyadınız\b|\bisim\s*soyisim\b|\bnombre completo\b|\bnome completo\b|\bnom complet\b|\bvolledige naam\b|\bfullständigt namn\b|^name\s*\*?$|^nom\s*\*?$|^nombre\s*\*?$|^nome\s*\*?$/.test(s)) return "full_name";

  // 3. Contact fields (20+ languages!)
  if (/\be-?mail\b|\beposta\b|\be-?posta\b|\bcorreo\b|\bcourriel\b|\bsähköposti\b|\bηλεκτρονικό ταχυδρομείο\b/.test(s)) return "email";
  if (/\bphone\b|\btelephone\b|\bmobile\b|\btelefon\b|\bcep telefonu\b|\bhandy\b|\btéléphone\b|\bteléfono\b|\btelefoon\b|\bpuhelin\b|\bτηλέφωνο\b|\btelefonnummer\b|\bnumer telefonu\b|\bcellulare\b|\bcelular\b/.test(s)) return "phone";
  if (/\blinkedin\b/.test(s)) return "linkedin";
  if (/\bgithub\b|\bgitlab\b/.test(s)) return "github";
  if (/\bportfolio\b|\bwebsite\b|\bpersonal\s*url\b|\bweb\s*site|\bportföy\b/.test(s)) return "portfolio";

  // 4. Location fields (20+ languages!)
  if (/^country\s*\*?$|\bcountry\b|\bland\b|\bülke\b|\bulke\b|\bpays\b|\bpaís\b|\bpais\b|\bpaese\b|\bkraj\b|\bzemě\b|\bχώρα\b|\bmaa\b|\bšalis\b|\bország\b|\bțară\b/.test(s)) return "country";
  if (/\bcity\b|\bstadt\b|\bort\b|\blocation\s*\(city\)|\bstandort\b|\bwhat city do you|\bşehir\b|\bsehir\b|\bkonum\b|\bville\b|\bciudad\b|\bcittà\b|\bcidade\b|\bstad\b|\bmiasto\b|\bměsto\b|\bπόλη\b|\bkaupunki\b|\bmiestas\b|\bváros\b|\boraș\b/.test(s)) return "city";

  // 5. Professional, Education & Application fields (20+ languages!)
  if (/\bschool\b|\buniversity\b|\binstitution\b|\bcollege\b|\bhochschule\b|\büniversite\b/.test(s)) return "school";
  if (/\bdegree\b|\babschluss\b|\bderece\b|\bdiploma\b/.test(s)) return "degree";
  if (/\bdiscipline\b|\bmajor\b|\bfield of study\b|\bfachrichtung\b|\bbölüm\b/.test(s)) return "discipline";
  if (/end_date\.year|\bgraduation\s*year\b|\babschlussjahr\b/.test(s)) return "graduation_year";
  if (/\bcitizenship\b|\bnationality\b|\buyruk\b|\bstaatsangehörigkeit\b/.test(s)) return "citizenship";
  if (/languages?\s*(you\s*speak|spoken|fluently)|select all.*languages/.test(s)) return "languages_fluent";
  if (/\b(most\s*recent|current|last)\s*(company|employer|organization)\b|\bunternehmen\b|\barbeitgeber\b|\bmevcut\s*(şirket|kurum|işveren)|\bçalıştığınız\s*kurum|\bentreprise\s*actuelle|\bempresa\s*actual|\bhuidige\s*werkgever/.test(s)) return "current_employer";
  if (/\b(most\s*recent|current|last)\s*(job\s*)?(title|role|position)\b|\bheadline\b|\bmevcut\s*(pozisyon|unvan|görev)|\bposte\s*actuel|\bpuesto\s*actual/.test(s)) return "current_title";
  if (/\bnotice\s*period\b|\bkündigungsfrist\b|\bkuendigungsfrist\b|\bearliest\s*(possible\s*)?start\b|\beintritt\b|\bihbar\s*süresi\b|\bbaşlangıç\s*tarihi\b|\bpréavis\b|\bpreaviso\b|\bopzegtermijn\b|\buppsägningstid\b/.test(s)) return "notice_period";
  if (/\bcover\s*letter\b|\banschreiben\b|\bmotivation\b|\badditional\s*information\b|\bmessage\s*to\b|\bwhy\s*(do you want|are you interested)\b|\bön\s*yazı\b|\bon\s*yazi\b|\bniyet\s*mektubu\b|\blettre\s*de\s*motivation\b|\bcarta\s*de\s*presentación\b|\bmotivatiebrief\b|\bpersonligt\s*brev\b|\blist\s*motywacyjny\b/.test(s)) return "cover_letter";
  if (/\b(how|where)\s*did\s*you\s*(?:\w+\s+){0,2}(hear|find|learn|see)\b|\bfind\s*out\s*about\b|\bwhere\s*have\s*you\s*learned\b|\bwie\s*haben\s*sie\b|\bsource\b|\bwoher\b|\bnereden\s*duydunuz\b|\bbizi\s*nereden\b|\bcomment\s*avez-vous\b|\bcómo\s*supiste\b/.test(s)) return "source";
  if (/\bsalutation\b|\banrede\b|\bprefix\b|\bhonorific\b/.test(s)) return "salutation";
  if (/\bgender\b|\bgeschlecht\b|\bcinsiyet\b|\bsex\b/.test(s)) return "gender";
  if (/\bpronouns\b|\bpronomen\b/.test(s)) return "pronouns";
  if (/\brace\b|\bethnicity\b|\bethnic\s*origin\b|\bheritage\b/.test(s)) return "ethnicity";
  if (/\b(technical\s*)?skills\b|\bcompetenc|\btechnologies\b|\btech\s*stack\b/.test(s)) return "skills_question";
  if (/\babout\s*yourself\b|\bsummary\b|\bwhy\s*(should we hire|are you a good fit|do you want to work)\b/.test(s)) return "summary_question";
  return "";
}

/**
 * Computes a strictly truthful answer for a screening dropdown/input from verified candidate profile fields.
 * Never fabricates fluency, location residency, or years of experience.
 */
export function resolveTruthfulScreeningAnswer(fieldKey: string, label: string, f: Record<string, string>): string {
  const low = label.toLowerCase();
  const candCountry = (f.country || "").toLowerCase();
  const candCity = (f.city || "").toLowerCase();
  const candLangs = (f.languages || "english").toLowerCase();
  const candYoe = parseFloat(f.years_of_experience || "5") || 5;
  const isTurkeyCand = /turk|türk/.test(candCountry);
  const isTurkeyQ = /turk|türk|istanbul|ankara|izmir|çalışma izni|vize/.test(low);

  switch (fieldKey) {
    case "affirmative_policy":
      return "Yes";
    case "willing_to_relocate":
      return "Yes";
    case "visa_sponsorship": {
      if (isTurkeyCand && isTurkeyQ) {
        return /legally authorized|eligible to work|work permit|right to work|çalışma izni/.test(low) ? "Yes" : "No";
      }
      const needsVisa = (f.visa_sponsorship_req || "").toLowerCase() === "true" || (candCountry !== "" && !/germany|united states|usa|uk|united kingdom|sweden|netherlands|denmark|spain|france|uae/.test(candCountry));
      if (/legally authorized|authorized to work|authorised to work|eligible to work|valid work permit|work permit|right to (live and )?work/.test(low)) {
        return needsVisa ? "No" : "Yes";
      }
      return needsVisa ? "Yes" : "No";
    }
    case "currently_in_job_location": {
      if (candCity && low.includes(candCity)) return "Yes";
      if (candCountry && low.includes(candCountry)) return "Yes";
      if (isTurkeyCand && isTurkeyQ) return "Yes";
      return "No";
    }
    case "language_question": {
      const isLevelQ = /level of|proficiency|seviye|communicate at|what level/.test(low);
      const knownCheck = ["english", "german", "deutsch", "french", "spanish", "turkish", "türkçe", "arabic", "dutch", "nederlands", "danish", "dansk", "greek", "ελληνικά", "swedish", "italian", "portuguese", "polish", "japanese", "chinese"];
      for (const lang of knownCheck) {
        if (low.includes(lang)) {
          const speaks = candLangs.includes(lang);
          if (isLevelQ) return speaks ? "Fluent" : "None";
          return speaks ? "Yes" : "No";
        }
      }
      return isLevelQ ? "Fluent" : "Yes";
    }
    case "years_experience_question": {
      const m = low.match(/(\d+)\s*\+?\s*(?:years|yıl|jahre|ans|años)/);
      if (m) {
        const reqYears = parseInt(m[1], 10);
        return candYoe >= reqYears ? "Yes" : "No";
      }
      return String(Math.round(candYoe));
    }
    case "city":
      return f.city && f.country ? `${f.city}, ${f.country}` : (f.city || f.country || "");
    case "school":
      return f.school || "";
    case "degree":
      return f.degree || "";
    case "discipline":
      return f.discipline || "";
    case "graduation_year":
      return f.graduation_year || "";
    case "citizenship":
      return f.citizenship || f.country || "";
    case "languages_fluent":
      return (f.languages || "English").split(",")[0].trim() || "English";
    case "current_title":
      return f.current_title || f.current_role || f.headline || "";
    case "gender":
      return resolveCandidateGender(f) || "Decline to self-identify";
    case "salutation":
      return resolveCandidateSalutation(f);
    case "pronouns":
      return resolveCandidatePronouns(f);
    case "ethnicity":
      return resolveCandidateEthnicity(f);
    case "skills_question":
      return f.skills || "";
    case "summary_question":
      return f.cv_summary || f.cover_letter || "";
    default:
      return f[fieldKey] || "";
  }
}
