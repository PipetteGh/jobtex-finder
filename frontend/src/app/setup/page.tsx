"use client";

import { useRouter } from "next/navigation";
import React, { useState } from "react";
import { apiFetch, setStoredToken } from "@/lib/api";

export default function SetupPage() {
  const router = useRouter();
  const [setupToken, setSetupToken] = useState("");
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await apiFetch<{ token: string }>("/api/setup/complete", {
        method: "POST",
        body: JSON.stringify({ setup_token: setupToken, full_name: fullName, email, password }),
      });
      setStoredToken(res.token);
      router.replace("/");
    } catch (err: any) {
      setError(err.message || "Setup failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4">
      <div className="card w-full max-w-md p-6 space-y-5">
        <div>
          <div className="w-10 h-10 rounded-lg bg-teal-600 text-white font-bold flex items-center justify-center mb-3">JF</div>
          <h1 className="text-xl font-bold">Initialize Jobtex-Finder</h1>
          <p className="text-sm text-[var(--fg-muted)] mt-1">
            Enter the one-time Setup Token printed in backend startup logs to create the first administrator account.
          </p>
        </div>
        {error && <div className="p-3 rounded-lg bg-rose-500/15 text-rose-400 text-sm border border-rose-500/30">{error}</div>}
        <form onSubmit={submit} className="space-y-3">
          <div>
            <label className="text-xs font-medium block mb-1">One-Time Setup Token</label>
            <input className="input-field font-mono" value={setupToken} onChange={(e) => setSetupToken(e.target.value)} required />
          </div>
          <div>
            <label className="text-xs font-medium block mb-1">Full Name</label>
            <input className="input-field" value={fullName} onChange={(e) => setFullName(e.target.value)} placeholder="Alex Weber" required />
          </div>
          <div>
            <label className="text-xs font-medium block mb-1">Administrator Email</label>
            <input className="input-field" type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="admin@jobtex.local" required />
          </div>
          <div>
            <label className="text-xs font-medium block mb-1">Password (min 8 chars)</label>
            <input className="input-field" type="password" value={password} onChange={(e) => setPassword(e.target.value)} minLength={8} required />
          </div>
          <button type="submit" disabled={loading} className="btn-primary w-full">
            {loading ? "Initializing…" : "Complete First-Run Setup"}
          </button>
        </form>
      </div>
    </div>
  );
}
