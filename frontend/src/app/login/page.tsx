"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useEffect, useState } from "react";
import { UserPlus } from "lucide-react";
import { apiFetch, setStoredToken } from "@/lib/api";

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [allowRegistration, setAllowRegistration] = useState(false);

  useEffect(() => {
    apiFetch("/api/visitors/track", {
      method: "POST",
      body: JSON.stringify({ path: "/login" }),
    }).catch(() => {});
    apiFetch<{ allow_registration: boolean; needs_setup: boolean }>("/api/auth/registration-status")
      .then((res) => {
        if (res.needs_setup) {
          router.replace("/setup");
          return;
        }
        setAllowRegistration(Boolean(res.allow_registration));
      })
      .catch(() => {
        apiFetch<{ needs_setup: boolean }>("/api/setup/status")
          .then((res) => {
            if (res.needs_setup) router.replace("/setup");
          })
          .catch(() => {});
      });
  }, [router]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await apiFetch<{ token: string }>("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      setStoredToken(res.token);
      router.replace("/");
    } catch (err: any) {
      setError(err.message || "Authentication failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4">
      <div className="card w-full max-w-md p-6 space-y-5">
        <div className="text-center flex flex-col items-center">
          <Link href="/" title="Back to Home" className="mb-3">
            <img src="/logo.svg" alt="Jobtex-Finder" className="w-12 h-12 rounded-xl shadow-sm" />
          </Link>
          <h1 className="text-xl font-bold">Sign in to Jobtex-Finder</h1>
          <p className="text-sm text-[var(--fg-muted)] mt-1 max-w-sm">
            Self-hosted autonomous AI job discovery and recruitment automation platform.
          </p>
        </div>
        {error && <div className="p-3 rounded-lg bg-rose-500/15 text-rose-400 text-sm border border-rose-500/30">{error}</div>}
        <form onSubmit={submit} className="space-y-3">
          <div>
            <label className="text-xs font-medium block mb-1">Email or Username</label>
            <input
              className="input-field"
              type="text"
              placeholder="you@example.com or admin"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </div>
          <div>
            <label className="text-xs font-medium block mb-1">Password</label>
            <input className="input-field" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          <button type="submit" disabled={loading} className="btn-primary w-full">
            {loading ? "Signing in…" : "Sign In"}
          </button>
        </form>
        {allowRegistration && (
          <div className="pt-3 border-t border-[var(--border)] flex items-center justify-between text-xs">
            <span className="text-[var(--fg-muted)]">Don&apos;t have an account yet?</span>
            <Link
              href="/register"
              className="inline-flex items-center gap-1.5 font-semibold text-teal-600 dark:text-teal-400 hover:underline"
            >
              <UserPlus className="w-3.5 h-3.5" /> Register
            </Link>
          </div>
        )}
      </div>
    </div>
  );
}
