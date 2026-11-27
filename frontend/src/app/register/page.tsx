"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useEffect, useState } from "react";
import { ArrowLeft, Lock, UserPlus } from "lucide-react";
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
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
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

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (password.length < 8) {
      setError("Password must be at least 8 characters long.");
      return;
    }
    if (password !== confirmPassword) {
      setError("Passwords do not match.");
      return;
    }
    setLoading(true);
    try {
      const res = await apiFetch<{ token: string }>("/api/auth/register", {
        method: "POST",
        body: JSON.stringify({
          full_name: fullName.trim(),
          email: email.trim(),
          password,
        }),
      });
      setStoredToken(res.token);
      router.replace("/?onboarding=1");
    } catch (err: any) {
      setError(err.message || "Registration failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4">
      <Card className="w-full max-w-md shadow-xl border border-[var(--border)] bg-[var(--surface)]">
        <CardHeader className="space-y-2">
          <div className="w-10 h-10 rounded-lg bg-teal-600 text-white font-bold flex items-center justify-center">
            JF
          </div>
          <CardTitle className="text-xl flex items-center gap-2">
            <UserPlus className="w-5 h-5 text-teal-500" /> Create Your Jobtex-Finder Account
          </CardTitle>
          <CardDescription>
            Each registered account gets its own isolated candidate profile, dynamic CV/cover letter naming, and autonomous job search workspace.
          </CardDescription>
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
                  <AlertTitle>Unable to register</AlertTitle>
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              <form onSubmit={submit} className="space-y-3">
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
                  {loading ? "Creating account…" : "Create Account & Start Onboarding"}
                </Button>
              </form>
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
