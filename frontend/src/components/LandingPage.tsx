"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  Activity,
  ArrowRight,
  Bot,
  Bug,
  CheckCircle2,
  Cpu,
  ExternalLink,
  FileCheck2,
  Github,
  Globe2,
  Layers,
  Lock,
  LogIn,
  Mail,
  MailCheck,
  Menu,
  Play,
  Radio,
  ShieldCheck,
  Sparkles,
  Terminal,
  UserPlus,
  X,
  Zap,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { apiFetch } from "@/lib/api";

const AGUI_SCENARIOS = [
  {
    id: "gh-ca",
    label: "Ghana & Canada (<=72h)",
    command:
      "Apply for all on-site, hybrid, and remote IT & software jobs in Ghana and Canada posted within the last 72 hours",
    metrics: { discovered: 184, tailored: 76, submitted: 42, tokens: "0 tokens" },
    events: [
      { type: "RUN_STARTED", actor: "Main Brain", text: "Session initialized · policy=auto_low_risk · unlimited=true" },
      { type: "TOOL_CALL_START", actor: "Prompt-Goal-Refiner", text: "countries=[Ghana, Canada], recency=72h, modes=[on-site, hybrid, remote]" },
      { type: "TOOL_CALL_RESULT", actor: "Discovery Workers ×8", text: "Scanned 651+ portals + Open Web Search → 184 fresh openings (0 tokens)" },
      { type: "STATE_DELTA", actor: "CV & Cover Letter", text: "Generated 76 grounded PDF/DOCX CVs & tailored cover letters" },
      { type: "TOOL_CALL_RESULT", actor: "Playwright + Camoufox", text: "Filled ATS forms + resolved Greenhouse & JOIN.com Gmail OTPs" },
      { type: "RUN_FINISHED", actor: "Verification Auditor", text: "42 applications verified with concrete employer receipts" },
    ],
  },
  {
    id: "de-nl",
    label: "Germany & EU Visa",
    command:
      "Find and apply to all cybersecurity & cloud roles in Germany and Netherlands with visa sponsorship",
    metrics: { discovered: 96, tailored: 58, submitted: 31, tokens: "0 tokens" },
    events: [
      { type: "RUN_STARTED", actor: "Main Brain", text: "Session initialized · visa_sponsorship=true · lang=[EN, DE]" },
      { type: "TOOL_CALL_START", actor: "Goal Agent", text: "regions=[Germany, Netherlands], adapters=[de_direct, nl_direct, greenhouse, ashby]" },
      { type: "TOOL_CALL_RESULT", actor: "8-Factor Scorer", text: "Ranked 96 openings → 58 high-fit roles (>=70% weighted match)" },
      { type: "STATE_DELTA", actor: "DACH Cover Letter", text: "Tailored localized EN/DE Anschreiben & Master CV per role" },
      { type: "TOOL_CALL_RESULT", actor: "Self-Healing Worker", text: "Completed multi-step forms & follow-up continuation emails" },
      { type: "RUN_FINISHED", actor: "Verification Auditor", text: "31 applications verified submitted · CAPTCHAs paused cleanly" },
    ],
  },
  {
    id: "global",
    label: "Global Multi-Continent",
    command:
      "Discover healthcare, operations, and engineering openings across UK, USA, UAE & Africa and submit tailored CVs",
    metrics: { discovered: 240, tailored: 112, submitted: 68, tokens: "0 tokens" },
    events: [
      { type: "RUN_STARTED", actor: "Main Brain", text: "Multi-continent autonomous campaign started across 4 regions" },
      { type: "TOOL_CALL_START", actor: "Web Portal Discovery", text: "Discovered direct employer career sites across UK, USA, UAE & Africa" },
      { type: "TOOL_CALL_RESULT", actor: "Learned ATS Cache", text: "Reused learned-ats-form-mappings playbooks with 0 LLM calls" },
      { type: "STATE_DELTA", actor: "Screen Intelligence", text: "Adapted 2 unseen employer layouts & persisted new SKILL.md rules" },
      { type: "TOOL_CALL_RESULT", actor: "Gmail Follow-Up", text: "Completed pending 'Complete your application' inbox links" },
      { type: "RUN_FINISHED", actor: "Verification Auditor", text: "68 concrete confirmation receipts stored in PostgreSQL" },
    ],
  },
];

const SHOWCASE_SHOTS = [
  {
    key: "overview",
    label: "Live Dashboard",
    title: "Real-Time Overview Dashboard",
    desc: "Track discovered roles, verified submitted applications, match score distribution, and live worker telemetry in one crisp view.",
    src: "/showcase/overview.png",
  },
  {
    key: "applications",
    label: "Verified Applications",
    title: "Applications Tracker & Concrete Proof Receipts",
    desc: "Every application is independently audited before being marked submitted, with bulk retry/withdraw/delete and downloadable tailored CVs.",
    src: "/showcase/applications.png",
  },
  {
    key: "tasks",
    label: "Autonomous Tasks",
    title: "Streamlined Task Creation & Open-Web Discovery",
    desc: "Enter a task name, description, and natural-language job search goal—Jobtex refines it automatically and runs unlimited applications.",
    src: "/showcase/tasks.png",
  },
  {
    key: "candidate",
    label: "Candidate & CVs",
    title: "Grounded Candidate Profile, Master CV & LinkedIn",
    desc: "Upload your Master CV or LinkedIn export once; Jobtex generates truthful, ATS-ready PDF & DOCX CVs per job without inventing facts.",
    src: "/showcase/candidate-linkedin.png",
  },
  {
    key: "chat",
    label: "Action Chat",
    title: "Command-Driven Multi-Agent Chat",
    desc: "Type natural-language job directives directly in Chat to launch autonomous discovery & application campaigns on the spot.",
    src: "/showcase/chat.png",
  },
  {
    key: "onboarding",
    label: "Guided Onboarding",
    title: "5-Step Onboarding with Gmail Auto-OTP Setup",
    desc: "Welcomes new users and new devices with a clear setup walkthrough including why connecting Gmail enables automatic OTP & follow-up completion.",
    src: "/showcase/onboarding.png",
  },
];

const CONTINENTS = [
  { name: "Africa", countries: "Ghana, Nigeria, Kenya, South Africa, Egypt, Morocco, Rwanda & all African nations" },
  { name: "Europe", countries: "Germany, UK, Netherlands, France, Spain, Italy, Ireland, Sweden, Denmark, Switzerland, Greece & all EU" },
  { name: "North America", countries: "United States, Canada, Mexico — on-site, hybrid & remote enterprise boards" },
  { name: "South America", countries: "Brazil, Argentina, Colombia, Chile, Peru & LATAM regional portals" },
  { name: "Asia & Middle East", countries: "UAE, Saudi Arabia, Jordan, Türkiye, India, Singapore, Japan, South Korea & APAC" },
  { name: "Oceania & Worldwide", countries: "Australia, New Zealand & global international hiring boards" },
];

const FEATURES = [
  {
    icon: Terminal,
    title: "One Command, End-to-End Execution",
    desc: "Type what you want in plain English via Chat or Tasks. Jobtex refines your goal, searches 651+ portals and the open web, scores matches, tailors documents, and submits automatically.",
  },
  {
    icon: Zap,
    title: "Ultra-Low AI Token Engine",
    desc: "Deterministic Go + Playwright/Camoufox handles discovery, 8-factor scoring, learned ATS form filling, PDF/DOCX rendering, and OTP matching at 0 tokens—with full local Ollama support.",
  },
  {
    icon: Bot,
    title: "30+ Self-Learning & Self-Healing Skills",
    desc: "Includes Camoufox stealth browsing, Screen Intelligence, Self-Healing Error Recovery, and AI Self-Improvement that persists learned ATS layouts into reusable SKILL.md playbooks.",
  },
  {
    icon: MailCheck,
    title: "Gmail Auto-OTP & Follow-Up Completion",
    desc: "Automatically retrieves employer security codes over TLS IMAP and completes 'Complete your application' continuation emails (such as JOIN.com & Greenhouse) hands-free.",
  },
  {
    icon: FileCheck2,
    title: "Truthful Per-Job CV & Cover Letter Tailoring",
    desc: "Generates ATS-ready PDF & DOCX CVs and localized cover letters strictly grounded in your verified career facts—never fabricating skills, dates, or credentials.",
  },
  {
    icon: Lock,
    title: "Strict Multi-Tenant Privacy & Proof Auditing",
    desc: "Every account is strictly isolated with AES-256-GCM encryption for API keys & Gmail credentials. An independent Verification Auditor requires concrete receipts before marking submitted.",
  },
];

function eventBadgeColor(type: string) {
  switch (type) {
    case "RUN_STARTED":
      return "bg-teal-500/15 text-teal-700 dark:text-teal-300 border-teal-500/30";
    case "TOOL_CALL_START":
      return "bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-500/30";
    case "TOOL_CALL_RESULT":
      return "bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-500/30";
    case "STATE_DELTA":
      return "bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/30";
    case "RUN_FINISHED":
      return "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30";
    default:
      return "bg-muted text-muted-foreground border-border";
  }
}

export default function LandingPage({ allowRegistration: initialAllowReg }: { allowRegistration?: boolean }) {
  const [allowRegistration, setAllowRegistration] = useState(Boolean(initialAllowReg));
  const [scenarioIdx, setScenarioIdx] = useState(0);
  const [visibleSteps, setVisibleSteps] = useState(6);
  const [activeShotIdx, setActiveShotIdx] = useState(0);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  useEffect(() => {
    apiFetch("/api/visitors/track", {
      method: "POST",
      body: JSON.stringify({ path: "/", event_type: "page_view", action: "Viewed Landing Page" }),
    }).catch(() => {});

    if (initialAllowReg === undefined) {
      apiFetch<{ allow_registration: boolean }>("/api/auth/registration-status")
        .then((res) => setAllowRegistration(Boolean(res.allow_registration)))
        .catch(() => {});
    }
  }, [initialAllowReg]);

  // Animate AG-UI event stream step-by-step whenever scenario changes
  useEffect(() => {
    setVisibleSteps(1);
    const interval = setInterval(() => {
      setVisibleSteps((n) => (n < 6 ? n + 1 : 6));
    }, 650);
    return () => clearInterval(interval);
  }, [scenarioIdx]);

  const joinHref = allowRegistration ? "/register" : "/login";
  const scenario = AGUI_SCENARIOS[scenarioIdx];
  const activeShot = SHOWCASE_SHOTS[activeShotIdx];

  return (
    <div className="min-h-screen w-full overflow-x-clip bg-background text-foreground flex flex-col pt-14 sm:pt-16">
      {/* Fixed Always-Sticky Top Navigation */}
      <header className="fixed top-0 inset-x-0 z-40 border-b border-border/80 bg-background/95 backdrop-blur">
        <div className="max-w-7xl mx-auto px-3 sm:px-6 h-14 sm:h-16 flex items-center justify-between gap-2">
          <Link href="/" className="flex items-center gap-2 min-w-0 shrink-0">
            <img src="/logo.svg" alt="Jobtex-Finder" className="w-7 h-7 sm:w-8 sm:h-8 rounded-lg shadow-sm shrink-0" />
            <div className="leading-tight">
              <span className="font-extrabold text-sm sm:text-base tracking-tight whitespace-nowrap">JOBTEX</span>
              <span className="hidden xs:inline sm:inline font-extrabold text-sm sm:text-base tracking-tight whitespace-nowrap">-FINDER</span>
              <span className="hidden md:block text-[10px] text-muted-foreground font-medium">
                Autonomous Recruitment Platform
              </span>
            </div>
          </Link>

          <nav className="hidden lg:flex items-center gap-5 text-xs font-medium text-muted-foreground">
            <a href="#demo" className="hover:text-foreground transition">Live Demo</a>
            <a href="#screenshots" className="hover:text-foreground transition">Screenshots</a>
            <a href="#capabilities" className="hover:text-foreground transition">Capabilities</a>
            <a href="#global" className="hover:text-foreground transition">Global Coverage</a>
            <a href="#contact" className="hover:text-foreground transition">Contact</a>
            <a
              href="https://github.com/PipetteGh/jobtex-finder/issues/new"
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-foreground transition"
            >
              <Bug className="w-3.5 h-3.5" /> Report Issue
            </a>
            <a
              href="https://github.com/PipetteGh/jobtex-finder"
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-foreground transition"
            >
              <Github className="w-3.5 h-3.5" /> GitHub
            </a>
          </nav>

          <div className="flex items-center gap-1.5 sm:gap-2 shrink-0">
            <Link href="/login">
              <Button variant="ghost" size="sm" className="text-xs px-2 sm:px-3 h-8">
                <LogIn className="hidden sm:inline w-3.5 h-3.5 mr-1.5" /> Login
              </Button>
            </Link>
            <Link href={joinHref}>
              <Button size="sm" className="bg-teal-600 hover:bg-teal-700 text-white text-xs px-2.5 sm:px-3.5 h-8 shadow-sm whitespace-nowrap">
                <UserPlus className="hidden sm:inline w-3.5 h-3.5 mr-1.5" /> {allowRegistration ? "Join" : "Start"}
                <span className="hidden sm:inline">{allowRegistration ? " Now" : ""}</span>
              </Button>
            </Link>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              className="lg:hidden h-8 w-8"
              onClick={() => setMobileMenuOpen((v) => !v)}
              aria-label="Toggle navigation menu"
            >
              {mobileMenuOpen ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
            </Button>
          </div>
        </div>

        {/* Mobile / Tablet Dropdown Menu */}
        {mobileMenuOpen && (
          <div className="lg:hidden border-t border-border bg-background px-4 py-3 space-y-2 text-xs font-medium">
            <div className="grid grid-cols-2 gap-2">
              <a href="#demo" onClick={() => setMobileMenuOpen(false)} className="py-1.5 text-muted-foreground hover:text-foreground">Live Demo</a>
              <a href="#screenshots" onClick={() => setMobileMenuOpen(false)} className="py-1.5 text-muted-foreground hover:text-foreground">Screenshots</a>
              <a href="#capabilities" onClick={() => setMobileMenuOpen(false)} className="py-1.5 text-muted-foreground hover:text-foreground">Capabilities</a>
              <a href="#global" onClick={() => setMobileMenuOpen(false)} className="py-1.5 text-muted-foreground hover:text-foreground">Global Coverage</a>
              <a href="#contact" onClick={() => setMobileMenuOpen(false)} className="py-1.5 text-muted-foreground hover:text-foreground">Contact</a>
              <a
                href="https://github.com/PipetteGh/jobtex-finder/issues/new"
                target="_blank"
                rel="noopener noreferrer"
                className="py-1.5 inline-flex items-center gap-1 text-amber-600 dark:text-amber-400"
              >
                <Bug className="w-3.5 h-3.5" /> Report Issue
              </a>
              <a
                href="https://github.com/PipetteGh/jobtex-finder"
                target="_blank"
                rel="noopener noreferrer"
                className="py-1.5 inline-flex items-center gap-1 text-muted-foreground hover:text-foreground"
              >
                <Github className="w-3.5 h-3.5" /> GitHub Repo
              </a>
            </div>
          </div>
        )}
      </header>

      {/* Split AG-UI Hero Section with Modern Global-Careers Background */}
      <section className="relative overflow-hidden border-b border-border/60">
        {/* Background photography depicting global careers & modern workplaces */}
        <div
          aria-hidden="true"
          className="absolute inset-0 bg-cover bg-center bg-no-repeat opacity-25 dark:opacity-20 scale-105 pointer-events-none"
          style={{ backgroundImage: "url('/showcase/hero-jobs-bg.jpg')" }}
        />
        <div
          aria-hidden="true"
          className="absolute inset-0 bg-gradient-to-b from-background/85 via-background/75 to-background/95 pointer-events-none"
        />
        <div
          aria-hidden="true"
          className="absolute inset-0 bg-[radial-gradient(ellipse_at_top_left,_rgba(13,148,136,0.16),_transparent_55%),radial-gradient(ellipse_at_bottom_right,_rgba(59,130,246,0.12),_transparent_55%)] pointer-events-none"
        />
        <div className="max-w-7xl mx-auto px-3 sm:px-6 py-12 sm:py-16 lg:py-20 relative">
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-center">
            {/* Left: Pitch + CTAs */}
            <div className="lg:col-span-6 min-w-0 space-y-5 sm:space-y-6 text-center lg:text-left">
              <div className="inline-flex max-w-full flex-wrap items-center justify-center lg:justify-start gap-2 rounded-full border border-teal-500/30 bg-background/80 backdrop-blur px-3.5 py-1 text-[11px] sm:text-xs font-medium text-teal-700 dark:text-teal-300 shadow-xs">
                <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse shrink-0" />
                <span>On-Site · Hybrid · Remote · All Continents · Near-Zero AI Tokens</span>
              </div>

              <h1 className="text-2xl sm:text-4xl lg:text-5xl font-extrabold tracking-tight leading-[1.12] break-words">
                Give One Command.{" "}
                <span className="bg-gradient-to-r from-teal-600 to-cyan-500 dark:from-teal-400 dark:to-cyan-300 bg-clip-text text-transparent">
                  Autonomous Agents
                </span>{" "}
                Discover, Tailor &amp; Apply Worldwide.
              </h1>

              <p className="text-sm sm:text-base text-muted-foreground leading-relaxed max-w-xl mx-auto lg:mx-0">
                Stop spending hours filling repetitive ATS forms. Jobtex-Finder searches 651+ job portals and the open web, tailors truthful PDF/DOCX CVs &amp; cover letters, resolves Gmail OTPs &amp; follow-up emails, and verifies every submission receipt—while keeping AI token usage near zero.
              </p>

              <div className="flex flex-wrap items-center justify-center lg:justify-start gap-2.5 sm:gap-3">
                <Link href={joinHref}>
                  <Button size="lg" className="bg-teal-600 hover:bg-teal-700 text-white px-5 sm:px-7 h-10 sm:h-11 text-xs sm:text-sm font-semibold shadow-md">
                    {allowRegistration ? "Join Jobtex-Finder Free" : "Launch Workspace"}
                    <ArrowRight className="w-4 h-4 ml-2" />
                  </Button>
                </Link>
                <Link href="/login">
                  <Button size="lg" variant="outline" className="bg-background/85 backdrop-blur px-5 sm:px-6 h-10 sm:h-11 text-xs sm:text-sm font-semibold">
                    <LogIn className="w-4 h-4 mr-2" /> Sign In
                  </Button>
                </Link>
                <a href="#demo">
                  <Button size="lg" variant="ghost" className="h-10 sm:h-11 text-xs sm:text-sm font-medium">
                    <Play className="w-4 h-4 mr-1.5 text-teal-500" /> Watch Walkthrough
                  </Button>
                </a>
              </div>

              {/* Compact Proof Metrics */}
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5 sm:gap-3 pt-2">
                {[
                  { value: "651+ & Web", label: "Portals + Open Web" },
                  { value: "30+ Skills", label: "Self-Healing Agents" },
                  { value: "0 Tokens", label: "Routine ATS Runs" },
                  { value: "100%", label: "Isolated Accounts" },
                ].map((m) => (
                  <div key={m.label} className="min-w-0 rounded-xl border border-border/80 bg-card/90 backdrop-blur p-2.5 sm:p-3 text-center lg:text-left shadow-xs">
                    <div className="text-sm sm:text-base font-bold text-teal-600 dark:text-teal-400 truncate">{m.value}</div>
                    <div className="text-[11px] text-muted-foreground leading-tight mt-0.5">{m.label}</div>
                  </div>
                ))}
              </div>
            </div>

            {/* Right: Live AG-UI Protocol Event Stream Console */}
            <div className="lg:col-span-6 min-w-0">
              <Card className="w-full min-w-0 border-border/90 shadow-2xl overflow-hidden bg-card/95 backdrop-blur">
                {/* Window Chrome */}
                <div className="px-4 py-3 border-b border-border bg-muted/40 flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <div className="flex items-center gap-1.5">
                      <span className="w-2.5 h-2.5 rounded-full bg-rose-400" />
                      <span className="w-2.5 h-2.5 rounded-full bg-amber-400" />
                      <span className="w-2.5 h-2.5 rounded-full bg-emerald-400" />
                    </div>
                    <span className="ml-2 text-xs font-semibold flex items-center gap-1.5">
                      <Radio className="w-3.5 h-3.5 text-emerald-500 animate-pulse" />
                      AG-UI Live Agent Stream
                    </span>
                  </div>
                  <div className="flex flex-wrap gap-1">
                    {AGUI_SCENARIOS.map((sc, idx) => (
                      <button
                        key={sc.id}
                        type="button"
                        onClick={() => setScenarioIdx(idx)}
                        className={`px-2 py-0.5 rounded text-[11px] font-medium transition ${
                          idx === scenarioIdx
                            ? "bg-teal-600 text-white"
                            : "bg-muted text-muted-foreground hover:text-foreground"
                        }`}
                      >
                        {sc.label}
                      </button>
                    ))}
                  </div>
                </div>

                <CardContent className="p-4 space-y-3.5">
                  {/* Command Input Bubble */}
                  <div className="rounded-xl border border-teal-500/30 bg-teal-500/10 p-3">
                    <div className="text-[10px] font-mono uppercase tracking-wider text-teal-700 dark:text-teal-300 mb-1">
                      Operator Command
                    </div>
                    <div className="text-xs sm:text-sm font-medium text-foreground">
                      &ldquo;{scenario.command}&rdquo;
                    </div>
                  </div>

                  {/* AG-UI Protocol Streaming Events */}
                  <div className="space-y-2 font-mono text-[11px]">
                    {scenario.events.slice(0, visibleSteps).map((ev, i) => (
                      <div
                        key={ev.text}
                        className="rounded-lg border border-border/70 bg-muted/25 px-3 py-2 flex items-start gap-2.5 transition-all"
                      >
                        <CheckCircle2
                          className={`w-3.5 h-3.5 shrink-0 mt-0.5 ${
                            i === visibleSteps - 1 && visibleSteps < 6
                              ? "text-teal-500 animate-pulse"
                              : "text-emerald-500"
                          }`}
                        />
                        <div className="min-w-0 flex-1 space-y-0.5">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <span className={`px-1.5 py-0.2 rounded border text-[9px] font-semibold ${eventBadgeColor(ev.type)}`}>
                              {ev.type}
                            </span>
                            <span className="text-[11px] font-sans font-semibold text-foreground">{ev.actor}</span>
                          </div>
                          <div className="text-[11px] font-sans text-muted-foreground leading-snug break-words">{ev.text}</div>
                        </div>
                      </div>
                    ))}
                  </div>

                  {/* Live State Snapshot Bar */}
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 pt-1 border-t border-border/70 text-center">
                    <div className="rounded-lg bg-muted/40 py-2 px-1">
                      <div className="text-sm font-bold">{scenario.metrics.discovered}</div>
                      <div className="text-[10px] text-muted-foreground">Discovered</div>
                    </div>
                    <div className="rounded-lg bg-muted/40 py-2 px-1">
                      <div className="text-sm font-bold">{scenario.metrics.tailored}</div>
                      <div className="text-[10px] text-muted-foreground">Tailored CVs</div>
                    </div>
                    <div className="rounded-lg bg-emerald-500/10 py-2 px-1">
                      <div className="text-sm font-bold text-emerald-600 dark:text-emerald-400">{scenario.metrics.submitted}</div>
                      <div className="text-[10px] text-muted-foreground">Verified</div>
                    </div>
                    <div className="rounded-lg bg-teal-500/10 py-2 px-1">
                      <div className="text-sm font-bold text-teal-600 dark:text-teal-400">{scenario.metrics.tokens}</div>
                      <div className="text-[10px] text-muted-foreground">AI Spend</div>
                    </div>
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>
        </div>
      </section>

      {/* Animated Product Walkthrough GIF Section */}
      <section id="demo" className="max-w-7xl mx-auto px-4 sm:px-6 py-16 space-y-8">
        <div className="text-center max-w-2xl mx-auto space-y-2">
          <Badge variant="outline" className="text-teal-600 dark:text-teal-400 border-teal-500/30">
            <Activity className="w-3 h-3 mr-1" /> Live Platform Walkthrough
          </Badge>
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">See Jobtex-Finder Automate the Entire Job Hunt</h2>
          <p className="text-sm text-muted-foreground">
            From natural-language task creation and CV tailoring to verified ATS receipts and live KPI analytics.
          </p>
        </div>

        <div className="max-w-5xl mx-auto rounded-2xl border border-border bg-card shadow-xl overflow-hidden">
          <div className="px-4 py-2.5 border-b border-border bg-muted/40 flex items-center justify-between">
            <div className="flex items-center gap-1.5">
              <span className="w-2.5 h-2.5 rounded-full bg-rose-400" />
              <span className="w-2.5 h-2.5 rounded-full bg-amber-400" />
              <span className="w-2.5 h-2.5 rounded-full bg-emerald-400" />
            </div>
            <span className="text-[11px] font-mono text-muted-foreground">
              jobtex-finder — autonomous multi-agent workflow
            </span>
            <Badge variant="secondary" className="text-[10px]">LIVE PREVIEW</Badge>
          </div>
          <img
            src="/showcase/jobtex-demo.gif"
            alt="Jobtex-Finder animated autonomous job discovery, CV tailoring, and verified application submission walkthrough"
            className="w-full h-auto block"
          />
        </div>
      </section>

      {/* Interactive Screenshots Gallery */}
      <section id="screenshots" className="border-y border-border/60 bg-muted/20">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 py-16 space-y-8">
          <div className="text-center max-w-2xl mx-auto space-y-2">
            <Badge variant="outline" className="text-teal-600 dark:text-teal-400 border-teal-500/30">
              <Layers className="w-3 h-3 mr-1" /> Real Platform Screenshots
            </Badge>
            <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">Explore the Control Center Before You Join</h2>
            <p className="text-sm text-muted-foreground">
              Click any view below to inspect the real multi-agent dashboard, verified application receipts, candidate CV engine, and guided onboarding.
            </p>
          </div>

          {/* Screenshot Selector Pills */}
          <div className="flex flex-wrap items-center justify-center gap-2">
            {SHOWCASE_SHOTS.map((shot, idx) => (
              <button
                key={shot.key}
                type="button"
                onClick={() => setActiveShotIdx(idx)}
                className={`px-3.5 py-1.5 rounded-full text-xs font-medium border transition ${
                  idx === activeShotIdx
                    ? "bg-teal-600 text-white border-teal-600 shadow-sm"
                    : "bg-card text-muted-foreground border-border hover:text-foreground hover:border-teal-500/40"
                }`}
              >
                {shot.label}
              </button>
            ))}
          </div>

          {/* Active Screenshot Frame */}
          <div className="max-w-5xl mx-auto rounded-2xl border border-border bg-card shadow-xl overflow-hidden">
            <div className="px-5 py-3.5 border-b border-border bg-muted/30 flex flex-wrap items-center justify-between gap-2">
              <div>
                <div className="font-semibold text-sm">{activeShot.title}</div>
                <div className="text-xs text-muted-foreground">{activeShot.desc}</div>
              </div>
              <Link href={joinHref}>
                <Button size="xs" className="bg-teal-600 hover:bg-teal-700 text-white">
                  Try It Now <ArrowRight className="w-3 h-3 ml-1" />
                </Button>
              </Link>
            </div>
            <img
              src={activeShot.src}
              alt={activeShot.title}
              className="w-full h-auto block"
            />
          </div>
        </div>
      </section>

      {/* Core Capabilities Grid */}
      <section id="capabilities" className="max-w-7xl mx-auto px-4 sm:px-6 py-16 space-y-10">
        <div className="text-center max-w-2xl mx-auto space-y-2">
          <Badge variant="outline" className="text-teal-600 dark:text-teal-400 border-teal-500/30">
            <Sparkles className="w-3 h-3 mr-1" /> Built for Speed, Truthfulness &amp; Low Cost
          </Badge>
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">Everything Needed to Automate Job Search Responsibly</h2>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
          {FEATURES.map(({ icon: Icon, title, desc }) => (
            <div key={title} className="min-w-0 rounded-xl border border-border bg-card p-4 sm:p-5 space-y-2.5 sm:space-y-3 hover:border-teal-500/40 transition shadow-xs">
              <div className="w-9 h-9 rounded-lg bg-teal-500/10 text-teal-600 dark:text-teal-400 flex items-center justify-center shrink-0">
                <Icon className="w-4 h-4" />
              </div>
              <h3 className="font-semibold text-sm break-words">{title}</h3>
              <p className="text-xs text-muted-foreground leading-relaxed break-words">{desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Global Coverage Section */}
      <section id="global" className="border-t border-border/60 bg-muted/20">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 py-16 space-y-8">
          <div className="text-center max-w-2xl mx-auto space-y-2">
            <div className="inline-flex items-center gap-1.5 text-xs font-medium text-teal-600 dark:text-teal-400">
              <Globe2 className="w-4 h-4" /> Every Continent · On-Site, Hybrid &amp; Remote
            </div>
            <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">Built for Job Seekers Everywhere</h2>
            <p className="text-sm text-muted-foreground">
              Targeting local on-site roles, hybrid teams, visa-sponsored relocation, or remote positions? Jobtex searches seeded directories and the open web across every continent.
            </p>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5 sm:gap-4">
            {CONTINENTS.map((c) => (
              <div key={c.name} className="min-w-0 rounded-xl border border-border bg-card p-4 space-y-1.5">
                <div className="font-semibold text-sm flex items-center gap-2">
                  <Cpu className="w-3.5 h-3.5 text-teal-500 shrink-0" /> <span className="truncate">{c.name}</span>
                </div>
                <p className="text-xs text-muted-foreground leading-relaxed break-words">{c.countries}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Final Call to Action, Contact Us, Report Issue & GitHub */}
      <section id="contact" className="max-w-7xl mx-auto px-4 sm:px-6 py-16">
        <div className="rounded-2xl border border-teal-500/30 bg-gradient-to-r from-teal-600/10 via-cyan-500/5 to-transparent p-8 sm:p-10 flex flex-col md:flex-row items-center justify-between gap-6">
          <div className="space-y-2 text-center md:text-left">
            <h2 className="text-xl sm:text-2xl font-bold tracking-tight">Ready to Automate Your Next Career Move?</h2>
            <p className="text-xs sm:text-sm text-muted-foreground max-w-xl">
              Create your isolated workspace, upload your Master CV, and launch your first autonomous job discovery campaign in under 2 minutes.
            </p>
            <div className="pt-2 flex flex-wrap items-center justify-center md:justify-start gap-4 text-xs">
              <a
                href="mailto:info@soluotech.com"
                className="inline-flex items-center gap-1.5 font-medium text-teal-700 dark:text-teal-300 hover:underline"
              >
                <Mail className="w-3.5 h-3.5" /> Contact Us: info@soluotech.com
              </a>
              <a
                href="https://github.com/PipetteGh/jobtex-finder/issues/new"
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 font-medium text-amber-600 dark:text-amber-400 hover:underline"
              >
                <Bug className="w-3.5 h-3.5" /> Report an Issue (Windows · macOS · Linux · Web) <ExternalLink className="w-3 h-3" />
              </a>
              <a
                href="https://github.com/PipetteGh/jobtex-finder"
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 font-medium text-muted-foreground hover:text-foreground hover:underline"
              >
                <Github className="w-3.5 h-3.5" /> GitHub Repository <ExternalLink className="w-3 h-3" />
              </a>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-3 shrink-0">
            <Link href={joinHref}>
              <Button size="lg" className="bg-teal-600 hover:bg-teal-700 text-white text-sm font-semibold">
                <UserPlus className="w-4 h-4 mr-2" /> {allowRegistration ? "Join Now" : "Get Started"}
              </Button>
            </Link>
            <Link href="/login">
              <Button size="lg" variant="outline" className="text-sm font-semibold">
                <LogIn className="w-4 h-4 mr-2" /> Login
              </Button>
            </Link>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="mt-auto border-t border-border/80 bg-muted/20">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-muted-foreground">
          <div className="flex flex-wrap items-center justify-center sm:justify-start gap-x-4 gap-y-1">
            <span className="inline-flex items-center gap-1.5">
              <ShieldCheck className="w-4 h-4 text-teal-500" />
              <strong>Jobtex-Finder</strong> · Developed by{" "}
              <a
                href="https://github.com/PipetteGh"
                target="_blank"
                rel="noopener noreferrer"
                className="underline hover:text-foreground"
              >
                Peter Borngreat-Mensah
              </a>
            </span>
            <a href="mailto:info@soluotech.com" className="inline-flex items-center gap-1 hover:text-foreground">
              <Mail className="w-3.5 h-3.5" /> info@soluotech.com
            </a>
            <a
              href="https://github.com/PipetteGh/jobtex-finder/issues/new"
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-foreground"
            >
              <Bug className="w-3.5 h-3.5" /> Report Issue
            </a>
            <a
              href="https://github.com/PipetteGh/jobtex-finder"
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 hover:text-foreground"
            >
              <Github className="w-3.5 h-3.5" /> GitHub
            </a>
          </div>
          <div className="text-[11px] text-center sm:text-right">
            Provided for personal use only — use responsibly in compliance with applicable laws and portal terms.
          </div>
        </div>
      </footer>
    </div>
  );
}
