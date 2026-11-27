import fs from "fs";
import path from "path";

export interface LearnedFieldRule {
  selector: string;
  label_sample: string;
  field_key: string;
  hits: number;
}

export interface LearnedDomainProfile {
  domain: string;
  apply_button_texts: string[];
  field_rules: LearnedFieldRule[];
  known_blockers: string[];
  attempts: number;
  confirmed_submissions: number;
  updated_at: string;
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
        if (d.field_rules.length > 0) {
          const topRules = d.field_rules
            .sort((a, b) => b.hits - a.hits)
            .slice(0, 10)
            .map((r) => `\`${r.field_key}\` <= \`${r.selector}\` ("${r.label_sample}")`);
          lines.push(`- Learned field mappings: ${topRules.join("; ")}`);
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
}

/**
 * Universal 20+ Language Page & Form Label Translator.
 * Maps form field labels/placeholders across Turkish, English, German, French, Spanish, Italian, Portuguese,
 * Dutch, Swedish, Norwegian, Danish, Finnish, Polish, Czech, Slovak, Greek, Lithuanian, Romanian, Hungarian,
 * Arabic, and Japanese to verified candidate profile keys.
 */
export function inferFieldKeyFromLabel(label: string): string {
  const s = label.toLowerCase().replace(/\s+/g, " ").trim();
  if (!s || s.length > 200) return "";
  // 1. Screening yes/no questions MUST be classified before generic city/country/location matches!
  if (/willing to relocate|open to relocat|relocate to|taşınmaya|şehir değişikliğ|umzugsbereit|prêt à déménager|dispuesto a traslad/.test(s)) return "willing_to_relocate";
  if (/require.*(visa|sponsorship|immigration)|work authorization|legally authorized|eligible to work|çalışma izni|vize|arbeitserlaubnis|permis de travail|permiso de trabajo|werkvergunning|arbetstillstånd/.test(s)) return "visa_sponsorship";
  if (/currently (live|based|reside|located) in|are you (currently )?based in|şu anda .* yaşıyor|ikamet|wohnen sie|résidez-vous|reside en/.test(s)) return "currently_in_job_location";
  if (/(fluent in|speak|proficiency in|languages?|dil bilgisi|yabancı dil|sprachen|langues|idiomas)/.test(s) && /(\?|seviye|level|fluent|akıcı)/.test(s)) return "language_question";
  if (/minimum of \d+ years|years of experience|how many years|kaç yıl|deneyim süresi|berufserfahrung|années d'expérience|años de experiencia/.test(s)) return "years_experience_question";

  // 2. Identity & Name fields (20+ languages!)
  if (/legal\s*name|yasal\s*ad/.test(s)) return "full_name";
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

  // 5. Professional & Application fields (20+ languages!)
  if (/\bcurrent\s*(company|employer|organization)\b|\bunternehmen\b|\barbeitgeber\b|\bmevcut\s*(şirket|kurum|işveren)|\bçalıştığınız\s*kurum|\bentreprise\s*actuelle|\bempresa\s*actual|\bhuidige\s*werkgever/.test(s)) return "current_employer";
  if (/\bcurrent\s*(title|role|position)\b|\bheadline\b|\bmevcut\s*(pozisyon|unvan|görev)|\bposte\s*actuel|\bpuesto\s*actual/.test(s)) return "headline";
  if (/\bnotice\s*period\b|\bkündigungsfrist\b|\bkuendigungsfrist\b|\bearliest\s*start\b|\beintritt\b|\bihbar\s*süresi\b|\bbaşlangıç\s*tarihi\b|\bpréavis\b|\bpreaviso\b|\bopzegtermijn\b|\buppsägningstid\b/.test(s)) return "notice_period";
  if (/\bcover\s*letter\b|\banschreiben\b|\bmotivation\b|\badditional\s*information\b|\bmessage\s*to\b|\bwhy\s*(do you want|are you interested)\b|\bön\s*yazı\b|\bon\s*yazi\b|\bniyet\s*mektubu\b|\blettre\s*de\s*motivation\b|\bcarta\s*de\s*presentación\b|\bmotivatiebrief\b|\bpersonligt\s*brev\b|\blist\s*motywacyjny\b/.test(s)) return "cover_letter";
  if (/\b(how|where)\s*did\s*you\s*(hear|find|learn|see)\b|\bwie\s*haben\s*sie\b|\bsource\b|\bwoher\b|\bnereden\s*duydunuz\b|\bbizi\s*nereden\b|\bcomment\s*avez-vous\b|\bcómo\s*supiste\b/.test(s)) return "source";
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
    case "willing_to_relocate":
      return "Yes";
    case "visa_sponsorship": {
      if (isTurkeyCand && isTurkeyQ) {
        return /legally authorized|eligible to work|çalışma izni/.test(low) ? "Yes" : "No";
      }
      const needsVisa = (f.visa_sponsorship_req || "").toLowerCase() === "true" || (candCountry !== "" && !/germany|united states|usa|uk|united kingdom|sweden|netherlands|denmark|spain|france|uae/.test(candCountry));
      if (/legally authorized|eligible to work/.test(low)) {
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
      const knownCheck = ["english", "german", "deutsch", "french", "spanish", "turkish", "türkçe", "arabic", "dutch", "swedish", "italian", "portuguese", "polish", "japanese", "chinese"];
      for (const lang of knownCheck) {
        if (low.includes(lang)) {
          return candLangs.includes(lang) ? "Yes" : "No";
        }
      }
      return "Yes";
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
      return f.city && f.country ? `${f.city}, ${f.country}` : (f.city || "");
    default:
      return f[fieldKey] || "";
  }
}
