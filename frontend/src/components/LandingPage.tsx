"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  Bot,
  Bug,
  CheckCircle2,
  Cpu,
  ExternalLink,
  FileCheck2,
  Github,
  Globe2,
  Lock,
  LogIn,
  Mail,
  MailCheck,
  ShieldCheck,
  Sparkles,
  Terminal,
  User,
  UserPlus,
  Zap,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Message,
  MessageAvatar,
  MessageContent,
  MessageGroup,
  MessageHeader,
} from "@/components/ui/message";
import {
  Trace,
  TraceDescription,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "@/components/ui/trace";
import { apiFetch } from "@/lib/api";

const AGENTIC_SCENARIOS = [
  {
    label: "Ghana & Canada (<=72h)",
    command:
      "Apply for all on-site, hybrid, and remote IT & software jobs in Ghana and Canada posted within the last 72 hours",
    traces: [
      { title: "Prompt-Goal-Refiner structured countries=[Ghana, Canada], recency=72h, unlimited=true", meta: "0.4s · compact" },
      { title: "Job Discovery Workers scanned 651+ portals + Open Web Search → 184 matching openings", meta: "0 AI tokens" },
      { title: "CV & Cover Letter Workers tailored truthful PDF/DOCX per role (dynamic naming)", meta: "grounded facts" },
      { title: "Playwright + Camoufox submitted forms & resolved Greenhouse/JOIN Gmail OTPs", meta: "0 AI tokens" },
      { title: "Verification Auditor confirmed concrete employer receipts → marked submitted", meta: "verified proof" },
    ],
    reply:
      "Autonomous campaign active across Ghana & Canada (on-site, hybrid, and remote). Discovered 184 fresh roles (<=72h), tailored grounded CVs & cover letters, and verified submissions with employer receipt proofs.",
  },
  {
    label: "Germany Visa Sponsorship",
    command:
      "Find and apply to all cybersecurity & cloud roles in Germany and Netherlands with visa sponsorship",
    traces: [
      { title: "Goal Agent extracted visa_sponsorship=true, regions=[Germany, Netherlands]", meta: "0.3s · compact" },
      { title: "Direct ATS feeds (de_direct, nl_direct, Greenhouse, Ashby, Workable) discovered 96 roles", meta: "0 AI tokens" },
      { title: "8-Factor Weighted Scorer ranked top 72 high-fit roles (>=70% match)", meta: "0 AI tokens" },
      { title: "Localized EN/DE Anschreiben & Master CV tailored via verified career profile", meta: "grounded facts" },
      { title: "Self-Healing Worker + Gmail Follow-Up completed multi-step forms & verified receipts", meta: "verified proof" },
    ],
    reply:
      "Targeted Germany & Netherlands visa-sponsored cybersecurity campaign running with localized EN/DE cover letters and strict employer receipt verification.",
  },
  {
    label: "Global Multi-Continent",
    command:
      "Discover healthcare, operations, and engineering openings across the UK, USA, and UAE and submit tailored CVs",
    traces: [
      { title: "Prompt-Goal-Refiner decomposed multi-continent search across Europe, North America & MENA", meta: "0.5s · compact" },
      { title: "Open-Web Portal Discovery + seeded boards surfaced 215 on-site, hybrid & remote jobs", meta: "0 AI tokens" },
      { title: "Learned ATS Form Mappings filled recurring Greenhouse/Lever/Ashby fields directly", meta: "0 AI tokens" },
      { title: "Screen Intelligence adapted unseen employer form fields & saved new SKILL.md mapping", meta: "self-learning" },
      { title: "Verification Auditor logged confirmation receipts & paused cleanly on CAPTCHAs", meta: "safe guardrails" },
    ],
    reply:
      "Global campaign running across UK, USA & UAE with reusable learned ATS form mappings, zero CAPTCHA bypass, and near-zero AI token spend.",
  },
];

const CONTINENTS = [
  {
    name: "Africa",
    countries: "Ghana, Nigeria, Kenya, South Africa, Egypt, Morocco, Rwanda & all African nations",
  },
  {
    name: "Europe",
    countries: "Germany, UK, Netherlands, France, Spain, Italy, Ireland, Sweden, Denmark, Switzerland, Greece & all EU",
  },
  {
    name: "North America",
    countries: "United States, Canada, Mexico — on-site, hybrid & remote enterprise boards",
  },
  {
    name: "South America",
    countries: "Brazil, Argentina, Colombia, Chile, Peru & LATAM regional portals",
  },
  {
    name: "Asia & Middle East",
    countries: "UAE, Saudi Arabia, Jordan, Türkiye, India, Singapore, Japan, South Korea & APAC",
  },
  {
    name: "Oceania & Global",
    countries: "Australia, New Zealand & worldwide international hiring boards",
  },
];

const FEATURES = [
  {
    icon: Terminal,
    title: "One Command, End-to-End Execution",
    desc: "Type what you want in plain English via Chat or Tasks. Jobtex refines your goal, searches 651+ portals and the open web, scores matches, tailors documents, and submits automatically.",
  },
  {
    icon: Zap,
    title: "Ultra-Low AI Token Consumption",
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

export default function LandingPage({ allowRegistration: initialAllowReg }: { allowRegistration?: boolean }) {
  const [allowRegistration, setAllowRegistration] = useState(Boolean(initialAllowReg));
  const [cmdIdx, setCmdIdx] = useState(0);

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

  useEffect(() => {
    const t = setInterval(() => setCmdIdx((i) => (i + 1) % AGENTIC_SCENARIOS.length), 6500);
    return () => clearInterval(t);
  }, []);

  const joinHref = allowRegistration ? "/register" : "/login";
  const activeScenario = AGENTIC_SCENARIOS[cmdIdx];

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      {/* Sticky Top Navigation */}
      <header className="sticky top-0 z-30 border-b border-border/80 bg-background/90 backdrop-blur">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-4">
          <Link href="/" className="flex items-center gap-2.5">
            <img src="/logo.svg" alt="Jobtex-Finder" className="w-8 h-8 rounded-lg" />
            <div>
              <span className="font-bold text-base tracking-tight">JOBTEX-FINDER</span>
              <span className="hidden sm:inline-block ml-2 text-[11px] text-muted-foreground font-medium">
                Autonomous Recruitment Engine
              </span>
            </div>
          </Link>

          <nav className="hidden md:flex items-center gap-5 text-xs font-medium text-muted-foreground">
            <a href="#how-it-works" className="hover:text-foreground transition">How It Works</a>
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

          <div className="flex items-center gap-2">
            <Link href="/login">
              <Button variant="ghost" size="sm" className="text-xs">
                <LogIn className="w-3.5 h-3.5 mr-1.5" /> Login
              </Button>
            </Link>
            <Link href={joinHref}>
              <Button size="sm" className="bg-teal-600 hover:bg-teal-700 text-white text-xs">
                <UserPlus className="w-3.5 h-3.5 mr-1.5" /> {allowRegistration ? "Join Now" : "Get Started"}
              </Button>
            </Link>
          </div>
        </div>
      </header>

      {/* Hero Section */}
      <section className="relative overflow-hidden border-b border-border/60">
        <div className="absolute inset-0 bg-gradient-to-b from-teal-500/[0.06] via-transparent to-transparent pointer-events-none" />
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-16 sm:py-24 relative">
          <div className="max-w-3xl mx-auto text-center space-y-6">
            <div className="inline-flex items-center gap-2 rounded-full border border-teal-500/30 bg-teal-500/10 px-3.5 py-1 text-xs font-medium text-teal-700 dark:text-teal-300">
              <Sparkles className="w-3.5 h-3.5" />
              On-Site · Hybrid · Remote · Every Continent · Ultra-Low AI Token Engine
            </div>

            <h1 className="text-4xl sm:text-5xl font-extrabold tracking-tight leading-[1.12]">
              Type One Command.{" "}
              <span className="text-teal-600 dark:text-teal-400">
                Let Autonomous Agents
              </span>{" "}
              Discover, Tailor &amp; Apply Worldwide.
            </h1>

            <p className="text-base sm:text-lg text-muted-foreground max-w-2xl mx-auto leading-relaxed">
              Jobtex-Finder is a self-hosted multi-agent recruitment platform that searches 651+ curated portals and the open web, scores every role, tailors truthful PDF/DOCX CVs and cover letters, handles Gmail OTPs &amp; follow-up emails, and verifies every submission receipt—using near-zero AI tokens.
            </p>

            {/* Primary CTA Buttons */}
            <div className="flex flex-wrap items-center justify-center gap-3 pt-2">
              <Link href={joinHref}>
                <Button size="lg" className="bg-teal-600 hover:bg-teal-700 text-white px-7 h-11 text-sm font-semibold shadow-sm">
                  {allowRegistration ? "Join Jobtex-Finder" : "Launch Workspace"}
                  <ArrowRight className="w-4 h-4 ml-2" />
                </Button>
              </Link>
              <Link href="/login">
                <Button size="lg" variant="outline" className="px-7 h-11 text-sm font-semibold">
                  <LogIn className="w-4 h-4 mr-2" /> Sign In to Your Account
                </Button>
              </Link>
            </div>

            {/* Interactive shadcn/ui Agentic AI SDK Execution Preview */}
            <Card className="mt-8 max-w-3xl mx-auto text-left border-border/80 shadow-md overflow-hidden">
              <CardHeader className="py-3 px-4 border-b border-border bg-muted/30 flex flex-row flex-wrap items-center justify-between gap-2">
                <CardTitle className="text-xs font-semibold flex items-center gap-2">
                  <Sparkles className="w-3.5 h-3.5 text-teal-500" />
                  Live Multi-Agent Execution Preview
                  <Badge variant="secondary" className="text-[10px] font-mono">shadcn/ui AI SDK</Badge>
                </CardTitle>
                <div className="flex flex-wrap gap-1.5">
                  {AGENTIC_SCENARIOS.map((sc, idx) => (
                    <button
                      key={sc.label}
                      type="button"
                      onClick={() => setCmdIdx(idx)}
                      className={`px-2 py-0.5 rounded-md text-[11px] font-medium transition ${
                        idx === cmdIdx
                          ? "bg-teal-600 text-white"
                          : "bg-muted text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      {sc.label}
                    </button>
                  ))}
                </div>
              </CardHeader>
              <CardContent className="p-4 space-y-4">
                <MessageGroup>
                  {/* User Command Message */}
                  <Message align="end">
                    <MessageAvatar className="size-7 bg-teal-600 text-white">
                      <User className="w-3.5 h-3.5" />
                    </MessageAvatar>
                    <MessageContent>
                      <MessageHeader className="justify-end">You · Natural-Language Command</MessageHeader>
                      <div className="rounded-xl bg-teal-600 text-white px-3.5 py-2 text-xs sm:text-sm max-w-xl">
                        &ldquo;{activeScenario.command}&rdquo;
                      </div>
                    </MessageContent>
                  </Message>

                  {/* Agentic Trace & Response */}
                  <Message align="start">
                    <MessageAvatar className="size-7 bg-muted border border-border">
                      <Bot className="w-3.5 h-3.5 text-teal-600 dark:text-teal-400" />
                    </MessageAvatar>
                    <MessageContent>
                      <MessageHeader>Jobtex Main Brain · Multi-Agent Orchestrator</MessageHeader>
                      <div className="rounded-xl border border-border bg-muted/30 p-3 space-y-3">
                        <Trace>
                          {activeScenario.traces.map((tr) => (
                            <TraceLine key={tr.title}>
                              <TraceIcon>
                                <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" />
                              </TraceIcon>
                              <TraceTitle className="text-xs text-foreground">{tr.title}</TraceTitle>
                              <TraceDescription className="text-[11px] font-mono">{tr.meta}</TraceDescription>
                            </TraceLine>
                          ))}
                        </Trace>
                        <div className="pt-2 border-t border-border/60 text-xs text-foreground leading-relaxed">
                          {activeScenario.reply}
                        </div>
                      </div>
                    </MessageContent>
                  </Message>
                </MessageGroup>
              </CardContent>
            </Card>
          </div>

          {/* Metrics Proof Strip */}
          <div className="mt-14 grid grid-cols-2 lg:grid-cols-4 gap-4 max-w-4xl mx-auto">
            {[
              { value: "651+ & Web", label: "Seeded Portals + Live Web Search" },
              { value: "30+ Skills", label: "Self-Healing & Stealth Playbooks" },
              { value: "Near-Zero", label: "AI Tokens (Deterministic-First)" },
              { value: "100% Isolated", label: "Per-User Data, CVs & LLM Keys" },
            ].map((m) => (
              <div key={m.label} className="rounded-xl border border-border bg-card p-4 text-center">
                <div className="text-xl sm:text-2xl font-bold text-teal-600 dark:text-teal-400">{m.value}</div>
                <div className="text-xs text-muted-foreground mt-1">{m.label}</div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section id="how-it-works" className="max-w-6xl mx-auto px-4 sm:px-6 py-16 space-y-10">
        <div className="text-center max-w-2xl mx-auto space-y-2">
          <Badge variant="outline" className="text-teal-600 dark:text-teal-400 border-teal-500/30">
            Closed-Loop Multi-Agent Workflow
          </Badge>
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">From Onboarding to Verified Applications in Minutes</h2>
          <p className="text-sm text-muted-foreground">
            Every step is orchestrated in PostgreSQL with durable checkpoints, concurrent workers, and independent proof auditing.
          </p>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {[
            {
              step: "01",
              title: "Guided Onboarding",
              desc: "Upload your Master CV (or LinkedIn export) and optionally connect Gmail for automatic OTP codes & follow-up completion.",
            },
            {
              step: "02",
              title: "Give One Command",
              desc: "Describe the roles, countries, work modes (on-site, hybrid, remote), and recency in Chat or Create Task.",
            },
            {
              step: "03",
              title: "Autonomous Execution",
              desc: "8 concurrent workers discover jobs, score 8 factors, tailor CVs & cover letters, and fill ATS forms via Playwright & Camoufox.",
            },
            {
              step: "04",
              title: "Verified Receipts",
              desc: "An independent Verification Auditor confirms employer proof before marking submitted—and pauses cleanly on CAPTCHAs.",
            },
          ].map((item) => (
            <div key={item.step} className="rounded-xl border border-border bg-card p-5 space-y-2.5">
              <div className="text-xs font-mono font-bold text-teal-600 dark:text-teal-400">STEP {item.step}</div>
              <h3 className="font-semibold text-sm">{item.title}</h3>
              <p className="text-xs text-muted-foreground leading-relaxed">{item.desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Capabilities Grid */}
      <section id="capabilities" className="border-y border-border/60 bg-muted/25">
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-16 space-y-10">
          <div className="text-center max-w-2xl mx-auto space-y-2">
            <Badge variant="outline" className="text-teal-600 dark:text-teal-400 border-teal-500/30">
              Engineered for Reliability &amp; Speed
            </Badge>
            <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">Everything Needed to Automate Job Search Responsibly</h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {FEATURES.map(({ icon: Icon, title, desc }) => (
              <div key={title} className="rounded-xl border border-border bg-card p-5 space-y-3 hover:border-teal-500/40 transition">
                <div className="w-9 h-9 rounded-lg bg-teal-500/10 text-teal-600 dark:text-teal-400 flex items-center justify-center">
                  <Icon className="w-4 h-4" />
                </div>
                <h3 className="font-semibold text-sm">{title}</h3>
                <p className="text-xs text-muted-foreground leading-relaxed">{desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Global Coverage Section */}
      <section id="global" className="max-w-6xl mx-auto px-4 sm:px-6 py-16 space-y-8">
        <div className="text-center max-w-2xl mx-auto space-y-2">
          <div className="inline-flex items-center gap-1.5 text-xs font-medium text-teal-600 dark:text-teal-400">
            <Globe2 className="w-4 h-4" /> Every Continent · On-Site, Hybrid &amp; Remote
          </div>
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight">Built for Job Seekers Everywhere</h2>
          <p className="text-sm text-muted-foreground">
            Whether you are targeting local on-site roles, hybrid teams, visa-sponsored relocation, or remote positions, Jobtex searches seeded directories and the open web worldwide.
          </p>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {CONTINENTS.map((c) => (
            <div key={c.name} className="rounded-xl border border-border bg-card p-4 space-y-1.5">
              <div className="font-semibold text-sm flex items-center gap-2">
                <Cpu className="w-3.5 h-3.5 text-teal-500" /> {c.name}
              </div>
              <p className="text-xs text-muted-foreground leading-relaxed">{c.countries}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Final Call to Action & Contact / Open-Source Links */}
      <section id="contact" className="max-w-6xl mx-auto px-4 sm:px-6 pb-16 space-y-6">
        <div className="rounded-2xl border border-teal-500/30 bg-gradient-to-r from-teal-600/10 via-teal-500/5 to-transparent p-8 sm:p-10 flex flex-col md:flex-row items-center justify-between gap-6">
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
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-muted-foreground">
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
