"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useEffect, useState } from "react";
import { ArrowLeft, KeyRound, Lock, MailCheck, RefreshCw, UserPlus } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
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
import { apiFetch, setStoredToken } from "@/lib/api";

export default function RegisterPage() {
  const router = useRouter();
  const [allowRegistration, setAllowRegistration] = useState<boolean | null>(null);
  const [step, setStep] = useState<"details" | "otp">("details");
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [otpCode, setOtpCode] = useState("");
  const [infoMessage, setInfoMessage] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    apiFetch<{ allow_registration: boolean; needs_setup: boolean }>("/api/auth/registration-status")
      .then((res) => {
        if (res.needs_setup) {
          router.replace("/setup");
          return;
        }
        setAllowRegistration(Boolean(res.allow_registration));
      })
      .catch(() => setAllowRegistration(false));
  }, [router]);

  const isStrongPassword = (pw: string) =>
    pw.length >= 8 && /[A-Za-z]/.test(pw) && /[0-9]/.test(pw) && /[^A-Za-z0-9\s]/.test(pw);

  const sendOtp = async (e?: React.FormEvent) => {
    if (e) e.preventDefault();
    setError("");
    setInfoMessage("");
    if (password !== confirmPassword) {
      setError("Passwords do not match. Please re-enter matching passwords.");
      return;
    }
    if (!isStrongPassword(password)) {
      setError("Password must be at least 8 characters and include a mixture of letters, numbers, and special characters (e.g. !@#$%).");
      return;
    }
    setLoading(true);
    try {
      const res = await apiFetch<{ message: string }>("/api/auth/register/send-otp", {
        method: "POST",
        body: JSON.stringify({
          full_name: fullName.trim(),
          email: email.trim(),
          password,
          confirm_password: confirmPassword,
        }),
      });
      setInfoMessage(res.message || `We sent a 6-digit verification code to ${email.trim()}.`);
      setStep("otp");
    } catch (err: any) {
      setError(err.message || "Could not send verification code");
    } finally {
      setLoading(false);
    }
  };

  const verifyAndRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    const cleanedOtp = otpCode.replace(/\s+/g, "").trim();
    if (cleanedOtp.length !== 6) {
      setError("Please enter the 6-digit verification code sent to your email.");
      return;
    }
    if (password !== confirmPassword) {
      setError("Passwords do not match. Please go back and enter matching passwords.");
      return;
    }
    if (!isStrongPassword(password)) {
      setError("Password must be at least 8 characters and include letters, numbers, and special characters.");
      return;
    }
    setLoading(true);
    try {
      const res = await apiFetch<{ token: string }>("/api/auth/register/verify-otp", {
        method: "POST",
        body: JSON.stringify({
          full_name: fullName.trim(),
          email: email.trim(),
          password,
          confirm_password: confirmPassword,
          otp_code: cleanedOtp,
        }),
      });
      setStoredToken(res.token);
      router.replace("/?onboarding=1");
    } catch (err: any) {
      setError(err.message || "Verification failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4">
      <Card className="w-full max-w-md shadow-xl border border-[var(--border)] bg-[var(--surface)]">
        <CardHeader className="pb-2">
          <div className="w-full flex flex-col items-center text-center space-y-2">
            <Link href="/" title="Back to Home" className="inline-flex justify-center">
              <img src="/logo.svg" alt="Jobtex-Finder" className="w-12 h-12 rounded-xl shadow-sm" />
            </Link>
            <CardTitle className="text-xl flex items-center justify-center gap-2 text-center">
              {step === "details" ? (
                <>
                  <UserPlus className="w-5 h-5 text-teal-500 shrink-0" /> Create Your Jobtex-Finder Account
                </>
              ) : (
                <>
                  <MailCheck className="w-5 h-5 text-teal-500 shrink-0" /> Verify Your Email Address
                </>
              )}
            </CardTitle>
            <CardDescription className="text-center max-w-sm mx-auto">
              {step === "details"
                ? "Create your private workspace for autonomous AI job discovery, CV tailoring, and email OTP verification."
                : `Enter the 6-digit OTP code sent to ${email} to activate your private workspace.`}
            </CardDescription>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          {allowRegistration === null ? (
            <div className="text-sm text-[var(--fg-muted)] py-4 text-center">
              Checking registration availability…
            </div>
          ) : !allowRegistration ? (
            <Alert variant="destructive">
              <Lock className="w-4 h-4" />
              <AlertTitle>Registration Disabled</AlertTitle>
              <AlertDescription>
                Public self-registration is currently turned off by the system administrator. Ask an admin to enable <strong>Allow Registration</strong> in System Settings or provision your account directly.
              </AlertDescription>
            </Alert>
          ) : (
            <>
              {error && (
                <Alert variant="destructive">
                  <AlertTitle>Unable to continue</AlertTitle>
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              {infoMessage && (
                <Alert>
                  <MailCheck className="w-4 h-4 text-teal-500" />
                  <AlertTitle>Verification Code Sent</AlertTitle>
                  <AlertDescription>{infoMessage}</AlertDescription>
                </Alert>
              )}

              {step === "details" ? (
                <form onSubmit={sendOtp} className="space-y-3">
                  <div className="space-y-1">
                    <label className="text-xs font-medium">Full Name</label>
                    <Input
                      value={fullName}
                      onChange={(e) => setFullName(e.target.value)}
                      placeholder="e.g. Alex Morgan"
                      required
                    />
                  </div>
                  <div className="space-y-1">
                    <label className="text-xs font-medium">Email Address</label>
                    <Input
                      type="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      placeholder="you@example.com"
                      required
                    />
                  </div>
                  <div className="space-y-1">
                    <label className="text-xs font-medium">Password (min 8 characters)</label>
                    <Input
                      type="password"
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      minLength={8}
                      required
                    />
                  </div>
                  <div className="space-y-1">
                    <label className="text-xs font-medium">Confirm Password</label>
                    <Input
                      type="password"
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                      minLength={8}
                      required
                    />
                  </div>
                  <Button type="submit" disabled={loading} className="w-full bg-teal-600 hover:bg-teal-700 text-white">
                    {loading ? "Sending 6-digit OTP code…" : "Send Verification OTP Code"}
                  </Button>
                </form>
              ) : (
                <form onSubmit={verifyAndRegister} className="space-y-3">
                  <div className="space-y-1">
                    <label className="text-xs font-medium flex items-center gap-1.5">
                      <KeyRound className="w-3.5 h-3.5 text-teal-500" /> 6-Digit Email OTP Code
                    </label>
                    <Input
                      value={otpCode}
                      onChange={(e) => setOtpCode(e.target.value.replace(/[^\d]/g, "").slice(0, 6))}
                      placeholder="123456"
                      inputMode="numeric"
                      maxLength={6}
                      className="text-center font-mono text-lg tracking-[0.4em]"
                      required
                    />
                  </div>
                  <Button type="submit" disabled={loading} className="w-full bg-teal-600 hover:bg-teal-700 text-white">
                    {loading ? "Verifying & Creating Account…" : "Verify Code & Start Onboarding"}
                  </Button>
                  <div className="flex items-center justify-between pt-1">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      disabled={loading}
                      onClick={() => {
                        setStep("details");
                        setOtpCode("");
                        setError("");
                      }}
                    >
                      Edit Email
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={loading}
                      onClick={() => sendOtp()}
                    >
                      <RefreshCw className="w-3.5 h-3.5 mr-1.5" /> Resend Code
                    </Button>
                  </div>
                </form>
              )}
            </>
          )}
        </CardContent>

        <CardFooter className="border-t border-[var(--border)] py-3 px-4 flex items-center justify-between text-xs text-[var(--fg-muted)]">
          <span>Already have an account?</span>
          <Link
            href="/login"
            className="inline-flex items-center gap-1 font-medium text-teal-600 dark:text-teal-400 hover:underline"
          >
            <ArrowLeft className="w-3.5 h-3.5" /> Back to Sign In
          </Link>
        </CardFooter>
      </Card>
    </div>
  );
}
