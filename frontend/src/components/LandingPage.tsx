"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  Bot,
  CheckCircle2,
  Cpu,
  FileCheck2,
  Globe2,
  Lock,
  LogIn,
  MailCheck,
  ShieldCheck,
  Sparkles,
  Terminal,
  UserPlus,
  Zap,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { apiFetch } from "@/lib/api";

const EXAMPLE_COMMANDS = [
  "Apply for all on-site, hybrid, and remote IT & software jobs in Ghana and Canada posted within the last 72 hours",
  "Find and apply to all cybersecurity & cloud roles in Germany and Netherlands with visa sponsorship",
  "Discover healthcare, operations, and engineering openings across the UK, USA, and UAE and submit tailored CVs",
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
    const t = setInterval(() => setCmdIdx((i) => (i + 1) % EXAMPLE_COMMANDS.length), 4500);
    return () => clearInterval(t);
  }, []);

  const joinHref = allowRegistration ? "/register" : "/login";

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

          <nav className="hidden md:flex items-center gap-6 text-xs font-medium text-muted-foreground">
            <a href="#how-it-works" className="hover:text-foreground transition">How It Works</a>
            <a href="#capabilities" className="hover:text-foreground transition">Capabilities</a>
            <a href="#global" className="hover:text-foreground transition">Global Coverage</a>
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

            {/* Live Command Preview Bar */}
            <div className="mt-8 max-w-2xl mx-auto rounded-xl border border-border bg-card/90 shadow-sm p-4 text-left">
              <div className="flex items-center justify-between text-[11px] text-muted-foreground mb-2">
                <span className="flex items-center gap-1.5 font-medium text-teal-600 dark:text-teal-400">
                  <Terminal className="w-3.5 h-3.5" /> Natural-Language Autonomous Command
                </span>
                <Badge variant="secondary" className="text-[10px]">prompt-goal-refiner</Badge>
              </div>
              <div className="font-mono text-xs sm:text-sm text-foreground bg-muted/60 rounded-lg px-3.5 py-2.5 border border-border/60">
                &ldquo;{EXAMPLE_COMMANDS[cmdIdx]}&rdquo;
              </div>
              <div className="mt-2.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-muted-foreground">
                <span className="inline-flex items-center gap-1"><CheckCircle2 className="w-3 h-3 text-emerald-500" /> Auto-refines search goal</span>
                <span className="inline-flex items-center gap-1"><CheckCircle2 className="w-3 h-3 text-emerald-500" /> Unlimited applications</span>
                <span className="inline-flex items-center gap-1"><CheckCircle2 className="w-3 h-3 text-emerald-500" /> Verified submission receipts</span>
              </div>
            </div>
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

      {/* Final Call to Action */}
      <section className="max-w-6xl mx-auto px-4 sm:px-6 pb-16">
        <div className="rounded-2xl border border-teal-500/30 bg-gradient-to-r from-teal-600/10 via-teal-500/5 to-transparent p-8 sm:p-10 flex flex-col md:flex-row items-center justify-between gap-6">
          <div className="space-y-2 text-center md:text-left">
            <h2 className="text-xl sm:text-2xl font-bold tracking-tight">Ready to Automate Your Next Career Move?</h2>
            <p className="text-xs sm:text-sm text-muted-foreground max-w-xl">
              Create your isolated workspace, upload your Master CV, and launch your first autonomous job discovery campaign in under 2 minutes.
            </p>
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
          <div className="flex items-center gap-2">
            <ShieldCheck className="w-4 h-4 text-teal-500" />
            <span>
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
          </div>
          <div className="text-[11px] text-center sm:text-right">
            Provided for personal use only — use responsibly in compliance with applicable laws and portal terms.
          </div>
        </div>
      </footer>
    </div>
  );
}
