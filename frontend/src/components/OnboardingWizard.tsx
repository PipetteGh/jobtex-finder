"use client";

import React, { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import {
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Cpu,
  FileText,
  Mail,
  Rocket,
  ShieldCheck,
  Sparkles,
  Upload,
  UserCheck,
  X,
} from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Progress } from "@/components/ui/progress";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { apiFetch, getStoredToken } from "@/lib/api";

interface OnboardingWizardProps {
  open: boolean;
  onClose: () => void;
  onCompleted: () => void;
}

const STEPS = [
  { id: 1, title: "Your Profile", icon: UserCheck },
  { id: 2, title: "Upload CV", icon: FileText },
  { id: 3, title: "Consent & Gmail OTP", icon: Mail },
  { id: 4, title: "AI & Portals", icon: Cpu },
  { id: 5, title: "Launch", icon: Rocket },
];

export default function OnboardingWizard({ open, onClose, onCompleted }: OnboardingWizardProps) {
  const router = useRouter();
  const [step, setStep] = useState(1);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Step 1: Dynamic Candidate Identity
  const [fullName, setFullName] = useState("");
  const [telephone, setTelephone] = useState("");
  const [city, setCity] = useState("");
  const [country, setCountry] = useState("");
  const [citizenship, setCitizenship] = useState("");
  const [headline, setHeadline] = useState("");

  // Step 2: CV Upload
  const [hasCV, setHasCV] = useState(false);
  const [uploadingCV, setUploadingCV] = useState(false);
  const [cvFileName, setCvFileName] = useState("");

  // Step 3: Consent Policy & Gmail Auto-OTP
  const [approvalMode, setApprovalMode] = useState<"manual_review" | "auto_consent_all">("manual_review");
  const [gmailEnabled, setGmailEnabled] = useState(false);
  const [gmailEmail, setGmailEmail] = useState("");
  const [gmailAppPassword, setGmailAppPassword] = useState("");
  const [gmailPassConfigured, setGmailPassConfigured] = useState(false);
  const [testingGmail, setTestingGmail] = useState(false);
  const [gmailTestResult, setGmailTestResult] = useState<{ ok: boolean; message: string } | null>(null);

  // Step 4: System Readiness
  const [activeProviders, setActiveProviders] = useState<number>(0);
  const [activePortals, setActivePortals] = useState<number>(0);

  useEffect(() => {
    if (!open) return;
    let active = true;
    (async () => {
      try {
        const [ob, prefs, provs, ports] = await Promise.all([
          apiFetch<any>("/api/candidate/onboarding").catch(() => null),
          apiFetch<any>("/api/settings/preferences").catch(() => null),
          apiFetch<{ providers: any[] }>("/api/llm/providers").catch(() => ({ providers: [] })),
          apiFetch<{ portals: any[] }>("/api/portals").catch(() => ({ portals: [] })),
        ]);
        if (!active) return;
        if (ob?.profile) {
          setFullName(ob.profile.full_name || "");
          setTelephone(ob.profile.telephone || "");
          setCity(ob.profile.city || "");
          setCountry(ob.profile.country || "");
          setCitizenship(ob.profile.citizenship || ob.profile.country || "");
          setHeadline(ob.profile.headline || "");
          setHasCV(Boolean(ob.has_cv));
        }
        if (prefs) {
          setApprovalMode(prefs.approval_mode === "auto_consent_all" ? "auto_consent_all" : "manual_review");
          setGmailEnabled(Boolean(prefs.gmail_otp_enabled));
          setGmailEmail(prefs.gmail_otp_email || ob?.profile?.email || "");
          setGmailPassConfigured(Boolean(prefs.gmail_otp_password_configured));
        }
        setActiveProviders((provs.providers || []).filter((p: any) => p.is_enabled).length);
        setActivePortals((ports.portals || []).filter((p: any) => p.is_enabled).length);
      } catch {}
    })();
    return () => {
      active = false;
    };
  }, [open]);

  if (!open) return null;

  const progressPct = Math.round((step / STEPS.length) * 100);
  const previewSlug = (fullName || "Your Name")
    .trim()
    .replace(/[^a-zA-Z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "") || "Candidate";

  const saveStep1 = async () => {
    setSaving(true);
    setError("");
    try {
      await apiFetch("/api/candidate/onboarding/complete", {
        method: "POST",
        body: JSON.stringify({
          completed: false,
          full_name: fullName,
          telephone,
          city,
          country,
          citizenship: citizenship || country,
          headline,
        }),
      });
      setStep(2);
    } catch (err: any) {
      setError(err.message || "Could not save profile details.");
    } finally {
      setSaving(false);
    }
  };

  const handleCVUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setUploadingCV(true);
    setError("");
    setNotice("");
    try {
      const fd = new FormData();
      fd.append("file", file);
      const token = getStoredToken();
      const headers: Record<string, string> = {};
      if (token) headers["Authorization"] = `Bearer ${token}`;
      const res = await fetch("/api/candidate/cv/upload", {
        method: "POST",
        headers,
        credentials: "include",
        body: fd,
      });
      if (!res.ok) {
        const txt = await res.text();
        throw new Error(txt || "CV upload failed");
      }
      setHasCV(true);
      setCvFileName(file.name);
      setNotice(`Uploaded "${file.name}" and extracted your verified career profile!`);
    } catch (err: any) {
      setError(err.message || "Failed to upload CV.");
    } finally {
      setUploadingCV(false);
    }
  };

  const testGmailConnection = async () => {
    setTestingGmail(true);
    setGmailTestResult(null);
    setError("");
    try {
      const res = await apiFetch<{ ok: boolean; message: string }>("/api/settings/gmail/test", {
        method: "POST",
        body: JSON.stringify({
          email: gmailEmail,
          app_password: gmailAppPassword,
        }),
      });
      setGmailTestResult(res);
    } catch (err: any) {
      setGmailTestResult({ ok: false, message: err.message || "Connection test failed" });
    } finally {
      setTestingGmail(false);
    }
  };

  const saveStep3 = async () => {
    setSaving(true);
    setError("");
    try {
      const payload: Record<string, any> = {
        approval_mode: approvalMode,
        gmail_otp_enabled: gmailEnabled,
        gmail_otp_email: gmailEmail,
      };
      if (gmailAppPassword.trim()) {
        payload.gmail_otp_app_password = gmailAppPassword.trim();
      }
      await apiFetch("/api/settings/preferences", {
        method: "PUT",
        body: JSON.stringify(payload),
      });
      setStep(4);
    } catch (err: any) {
      setError(err.message || "Could not save consent & Gmail preferences.");
    } finally {
      setSaving(false);
    }
  };

  const finishOnboarding = async (targetPath?: string) => {
    setSaving(true);
    setError("");
    try {
      await apiFetch("/api/candidate/onboarding/complete", {
        method: "POST",
        body: JSON.stringify({
          completed: true,
          full_name: fullName,
          telephone,
          city,
          country,
          citizenship: citizenship || country,
          headline,
        }),
      });
      onCompleted();
      if (targetPath) router.push(targetPath);
    } catch (err: any) {
      setError(err.message || "Failed to complete onboarding.");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 backdrop-blur-sm p-4 overflow-y-auto">
      <Card className="w-full max-w-2xl shadow-2xl border border-[var(--border)] bg-[var(--surface)]">
        <CardHeader className="border-b border-[var(--border)]">
          <div className="flex items-start justify-between gap-3">
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <Badge variant="secondary" className="bg-teal-500/15 text-teal-600 dark:text-teal-300">
                  <Sparkles className="w-3 h-3 mr-1" /> First-Time Setup · Step {step} of {STEPS.length}
                </Badge>
              </div>
              <CardTitle className="text-lg">Welcome to Jobtex-Finder</CardTitle>
              <CardDescription>
                Configure your personal candidate identity, CV, approval mode, and optional Gmail Auto-OTP in under 2 minutes.
              </CardDescription>
            </div>
            <Button variant="ghost" size="icon-sm" onClick={onClose} title="Skip for now">
              <X className="w-4 h-4" />
            </Button>
          </div>

          <div className="pt-3 space-y-2">
            <Progress value={progressPct} className="w-full" />
            <div className="grid grid-cols-5 gap-1.5 pt-1">
              {STEPS.map((s) => {
                const Icon = s.icon;
                const active = s.id === step;
                const done = s.id < step;
                return (
                  <button
                    key={s.id}
                    type="button"
                    onClick={() => setStep(s.id)}
                    className={`flex items-center justify-center gap-1 rounded-md px-2 py-1 text-[11px] font-medium transition ${
                      active
                        ? "bg-teal-600 text-white"
                        : done
                        ? "bg-teal-500/15 text-teal-600 dark:text-teal-300"
                        : "bg-[var(--surface-muted)] text-[var(--fg-muted)]"
                    }`}
                  >
                    {done ? <CheckCircle2 className="w-3 h-3" /> : <Icon className="w-3 h-3" />}
                    <span className="hidden sm:inline truncate">{s.title}</span>
                  </button>
                );
              })}
            </div>
          </div>
        </CardHeader>

        <CardContent className="space-y-4 py-4">
          {error && (
            <Alert variant="destructive">
              <AlertTitle>Attention</AlertTitle>
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}
          {notice && (
            <Alert className="border-teal-500/40 bg-teal-500/10">
              <CheckCircle2 className="w-4 h-4 text-teal-500" />
              <AlertTitle>Saved</AlertTitle>
              <AlertDescription>{notice}</AlertDescription>
            </Alert>
          )}

          {/* STEP 1: Dynamic Candidate Identity */}
          {step === 1 && (
            <div className="space-y-3">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div className="space-y-1">
                  <label className="text-xs font-medium">Full Name *</label>
                  <Input
                    value={fullName}
                    onChange={(e) => setFullName(e.target.value)}
                    placeholder="e.g. Jane Doe"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-medium">Target Role / Headline</label>
                  <Input
                    value={headline}
                    onChange={(e) => setHeadline(e.target.value)}
                    placeholder="e.g. Software Engineer / Warehouse Coordinator"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-medium">City</label>
                  <Input
                    value={city}
                    onChange={(e) => setCity(e.target.value)}
                    placeholder="e.g. Amsterdam"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-medium">Country of Residence</label>
                  <Input
                    value={country}
                    onChange={(e) => setCountry(e.target.value)}
                    placeholder="e.g. Netherlands"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-medium">Citizenship / Nationality</label>
                  <Input
                    value={citizenship}
                    onChange={(e) => setCitizenship(e.target.value)}
                    placeholder="e.g. Dutch, Ghanaian, Turkish"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-medium">Phone (E.164 format)</label>
                  <Input
                    value={telephone}
                    onChange={(e) => setTelephone(e.target.value)}
                    placeholder="e.g. +31612345678"
                  />
                </div>
              </div>
              <div className="rounded-lg border border-[var(--border)] bg-[var(--surface-muted)] p-3 text-xs space-y-1">
                <div className="font-medium text-[var(--fg)]">Dynamic Document Naming Preview</div>
                <div className="text-[var(--fg-muted)] font-mono">
                  CV: <span className="text-teal-500">CV_{previewSlug}.pdf</span> · Cover Letter:{" "}
                  <span className="text-teal-500">Cover_Letter_{previewSlug}.pdf</span>
                </div>
              </div>
            </div>
          )}

          {/* STEP 2: Upload CV */}
          {step === 2 && (
            <div className="space-y-4">
              <div className="rounded-xl border-2 border-dashed border-[var(--border)] bg-[var(--surface-muted)]/60 p-6 text-center space-y-3">
                <Upload className="w-8 h-8 mx-auto text-teal-500" />
                <div>
                  <div className="font-semibold text-sm">
                    {hasCV ? "Your CV is ready!" : "Upload your Master CV (PDF or DOCX)"}
                  </div>
                  <p className="text-xs text-[var(--fg-muted)] mt-1">
                    Jobtex extracts your real experience, education, skills, and languages automatically — every tailored CV & cover letter stays 100% grounded in your verified facts.
                  </p>
                </div>
                <label className="inline-flex cursor-pointer items-center gap-2 rounded-lg bg-teal-600 px-4 py-2 text-xs font-medium text-white hover:bg-teal-700 transition">
                  <Upload className="w-3.5 h-3.5" />
                  {uploadingCV ? "Uploading & Parsing…" : hasCV ? "Upload Another / Replace CV" : "Choose PDF or DOCX"}
                  <input
                    type="file"
                    accept=".pdf,.docx,.txt"
                    className="hidden"
                    onChange={handleCVUpload}
                    disabled={uploadingCV}
                  />
                </label>
                {cvFileName && (
                  <div className="text-xs text-teal-500 font-medium">Uploaded: {cvFileName}</div>
                )}
              </div>
              {hasCV && (
                <div className="flex items-center gap-2 text-xs text-emerald-500">
                  <CheckCircle2 className="w-4 h-4" /> CV detected on your profile — you can continue to the next step.
                </div>
              )}
            </div>
          )}

          {/* STEP 3: Approval Mode + Optional Gmail Auto-OTP */}
          {step === 3 && (
            <div className="space-y-4">
              <div className="space-y-2">
                <div className="text-xs font-semibold uppercase tracking-wide text-[var(--fg-muted)]">
                  Application Approval & Consent Preference
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <button
                    type="button"
                    onClick={() => setApprovalMode("manual_review")}
                    className={`rounded-xl border p-3 text-left transition ${
                      approvalMode === "manual_review"
                        ? "border-teal-500 bg-teal-500/10"
                        : "border-[var(--border)] bg-[var(--surface-muted)]"
                    }`}
                  >
                    <div className="flex items-center justify-between text-xs font-semibold">
                      <span className="flex items-center gap-1.5">
                        <ShieldCheck className="w-4 h-4 text-teal-500" /> Approve Before Submitting
                      </span>
                      {approvalMode === "manual_review" && <Badge variant="secondary">Selected</Badge>}
                    </div>
                    <p className="text-[11px] text-[var(--fg-muted)] mt-1">
                      Stage forms and pause for your review in Approvals before submitting legal declarations.
                    </p>
                  </button>
                  <button
                    type="button"
                    onClick={() => setApprovalMode("auto_consent_all")}
                    className={`rounded-xl border p-3 text-left transition ${
                      approvalMode === "auto_consent_all"
                        ? "border-teal-500 bg-teal-500/10"
                        : "border-[var(--border)] bg-[var(--surface-muted)]"
                    }`}
                  >
                    <div className="flex items-center justify-between text-xs font-semibold">
                      <span className="flex items-center gap-1.5">
                        <Rocket className="w-4 h-4 text-emerald-500" /> Auto-Consent Everything
                      </span>
                      {approvalMode === "auto_consent_all" && <Badge variant="secondary">Selected</Badge>}
                    </div>
                    <p className="text-[11px] text-[var(--fg-muted)] mt-1">
                      Automatically consent to standard GDPR/application checkboxes & submit (still pauses on CAPTCHAs/logins).
                    </p>
                  </button>
                </div>
              </div>

              <Separator />

              <div className="space-y-3">
                <div className="rounded-xl border border-teal-500/30 bg-teal-500/5 p-3.5 space-y-2">
                  <div className="flex items-center justify-between gap-3">
                    <div>
                      <div className="text-xs font-semibold flex items-center gap-1.5 text-teal-600 dark:text-teal-300">
                        <Mail className="w-4 h-4 text-teal-500" /> Connect Your Google / Gmail Account (Highly Recommended)
                      </div>
                      <p className="text-[11px] text-[var(--fg-muted)] mt-0.5">
                        Why you should connect your email before launching autonomous job applications:
                      </p>
                    </div>
                    <Switch checked={gmailEnabled} onCheckedChange={setGmailEnabled} />
                  </div>
                  <ul className="text-[11px] text-[var(--fg-muted)] space-y-1 pl-4 list-disc">
                    <li>
                      <strong className="text-[var(--fg)]">Automatic Email OTP Verification:</strong> Many employers (Greenhouse, Datadog, Cloudflare, Ashby) send a 6–8 character security code to your inbox before accepting your application. Jobtex reads it automatically so submissions never stall.
                    </li>
                    <li>
                      <strong className="text-[var(--fg)]">Auto-Complete Follow-Up Emails:</strong> Portals like JOIN.com email a &ldquo;Complete your application&rdquo; link after initial submit. Jobtex detects those emails and finishes the remaining steps automatically.
                    </li>
                    <li>
                      <strong className="text-[var(--fg)]">Strictly Private &amp; Encrypted:</strong> Uses read-only TLS IMAP with a Google 16-char App Password, sealed with AES-256-GCM encryption and isolated exclusively to your account.
                    </li>
                  </ul>
                </div>

                {gmailEnabled && (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-1">
                    <div className="space-y-1">
                      <label className="text-xs font-medium">Gmail Address</label>
                      <Input
                        type="email"
                        value={gmailEmail}
                        onChange={(e) => setGmailEmail(e.target.value)}
                        placeholder="you@gmail.com"
                      />
                    </div>
                    <div className="space-y-1">
                      <label className="text-xs font-medium">
                        Google 16-Char App Password {gmailPassConfigured && "(Saved)"}
                      </label>
                      <Input
                        type="password"
                        value={gmailAppPassword}
                        onChange={(e) => setGmailAppPassword(e.target.value)}
                        placeholder={gmailPassConfigured ? "••••••••••••••••" : "abcd efgh ijkl mnop"}
                      />
                    </div>
                    <div className="sm:col-span-2 flex flex-wrap items-center justify-between gap-2">
                      <span className="text-[11px] text-[var(--fg-muted)]">
                        Create an App Password at <span className="font-mono">myaccount.google.com/apppasswords</span> (requires Google 2-Step Verification).
                      </span>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={testingGmail || !gmailEmail}
                        onClick={testGmailConnection}
                      >
                        {testingGmail ? "Testing TLS IMAP…" : "Test Gmail Connection"}
                      </Button>
                    </div>
                    {gmailTestResult && (
                      <div
                        className={`sm:col-span-2 rounded-lg p-2.5 text-xs border ${
                          gmailTestResult.ok
                            ? "border-emerald-500/40 bg-emerald-500/10 text-emerald-500"
                            : "border-rose-500/40 bg-rose-500/10 text-rose-400"
                        }`}
                      >
                        {gmailTestResult.message}
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
          )}

          {/* STEP 4: AI & Portal Readiness */}
          {step === 4 && (
            <div className="space-y-3">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div className="rounded-xl border border-[var(--border)] bg-[var(--surface-muted)] p-4 space-y-1.5">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">AI Providers Ready</span>
                    <Badge variant="secondary">{activeProviders} enabled</Badge>
                  </div>
                  <p className="text-xs text-[var(--fg-muted)]">
                    Jobtex routes CV tailoring, vacancy scoring, and zero-shot form adaptation across your configured local Ollama or cloud LLM providers.
                  </p>
                  <Button
                    type="button"
                    variant="link"
                    size="xs"
                    className="px-0"
                    onClick={() => finishOnboarding("/providers")}
                  >
                    Manage AI Providers →
                  </Button>
                </div>
                <div className="rounded-xl border border-[var(--border)] bg-[var(--surface-muted)] p-4 space-y-1.5">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">Job Portals & Custom Sites</span>
                    <Badge variant="secondary">{activePortals} active</Badge>
                  </div>
                  <p className="text-xs text-[var(--fg-muted)]">
                    Includes Greenhouse, Ashby, Workable, Lever, Türkiye, Netherlands, Greece, and universal zero-shot adaptation for any custom employer URL.
                  </p>
                  <Button
                    type="button"
                    variant="link"
                    size="xs"
                    className="px-0"
                    onClick={() => finishOnboarding("/portals")}
                  >
                    Explore Job Portals →
                  </Button>
                </div>
              </div>
            </div>
          )}

          {/* STEP 5: Ready to Launch */}
          {step === 5 && (
            <div className="text-center py-4 space-y-3">
              <div className="w-12 h-12 rounded-2xl bg-teal-500/15 text-teal-500 flex items-center justify-center mx-auto">
                <Rocket className="w-6 h-6" />
              </div>
              <h3 className="text-base font-bold">You’re All Set, {fullName || "Candidate"}!</h3>
              <p className="text-xs text-[var(--fg-muted)] max-w-md mx-auto">
                Every tailored CV (<span className="font-mono">CV_{previewSlug}.pdf</span>), cover letter, and form field is now bound dynamically to your account. Launch your first autonomous job search task or head to the dashboard.
              </p>
              <div className="flex flex-wrap items-center justify-center gap-2 pt-2">
                <Button disabled={saving} onClick={() => finishOnboarding("/tasks")}>
                  <Rocket className="w-4 h-4" /> Create First Job Search Task
                </Button>
                <Button variant="outline" disabled={saving} onClick={() => finishOnboarding("/")}>
                  Go to Dashboard
                </Button>
              </div>
            </div>
          )}
        </CardContent>

        <CardFooter className="border-t border-[var(--border)] bg-[var(--surface-muted)]/40 py-3 px-4 flex items-center justify-between">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            disabled={step === 1 || saving}
            onClick={() => setStep((s) => Math.max(1, s - 1))}
          >
            <ChevronLeft className="w-4 h-4" /> Back
          </Button>
          <div className="flex items-center gap-2">
            {step < 5 && (
              <Button type="button" variant="ghost" size="sm" onClick={() => finishOnboarding()}>
                Skip Setup
              </Button>
            )}
            {step === 1 && (
              <Button type="button" size="sm" disabled={saving} onClick={saveStep1}>
                {saving ? "Saving…" : "Save & Continue"} <ChevronRight className="w-4 h-4" />
              </Button>
            )}
            {step === 2 && (
              <Button type="button" size="sm" onClick={() => setStep(3)}>
                Continue <ChevronRight className="w-4 h-4" />
              </Button>
            )}
            {step === 3 && (
              <Button type="button" size="sm" disabled={saving} onClick={saveStep3}>
                {saving ? "Saving…" : "Save Preferences"} <ChevronRight className="w-4 h-4" />
              </Button>
            )}
            {step === 4 && (
              <Button type="button" size="sm" onClick={() => setStep(5)}>
                Review & Finish <ChevronRight className="w-4 h-4" />
              </Button>
            )}
          </div>
        </CardFooter>
      </Card>
    </div>
  );
}
