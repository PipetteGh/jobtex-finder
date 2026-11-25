"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import React, { useEffect, useState } from "react";
import {
  Activity,
  Bot,
  Briefcase,
  Cpu,
  FileText,
  Globe,
  LayoutDashboard,
  ListTodo,
  LogOut,
  MonitorPlay,
  Moon,
  Network,
  Puzzle,
  Send,
  Settings,
  Sun,
  UserCheck,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { apiFetch, setStoredToken } from "@/lib/api";

const NAV_ITEMS = [
  { href: "/", label: "Overview", icon: LayoutDashboard },
  { href: "/tasks", label: "Tasks", icon: ListTodo },
  { href: "/agents", label: "AI Agents Studio", icon: Bot },
  { href: "/activity", label: "Live Activity", icon: Activity },
  { href: "/jobs", label: "Job Opportunities", icon: Briefcase },
  { href: "/applications", label: "Applications", icon: Send },
  { href: "/candidate", label: "Candidate & LinkedIn", icon: UserCheck },
  { href: "/documents", label: "Documents", icon: FileText },
  { href: "/portals", label: "Job Portals", icon: Globe },
  { href: "/providers", label: "AI Providers", icon: Cpu },
  { href: "/graph", label: "Graph Explorer", icon: Network },
  { href: "/browser", label: "Browser Sessions", icon: MonitorPlay },
  { href: "/skills", label: "Skills & MCP", icon: Puzzle },
  { href: "/settings", label: "Settings", icon: Settings },
];

export default function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [user, setUser] = useState<{ email: string; full_name: string; role: string } | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [dark, setDark] = useState(true);
  const [pendingApprovals, setPendingApprovals] = useState(0);

  const isAuthPage = pathname === "/login" || pathname === "/setup";

  useEffect(() => {
    const saved = window.localStorage.getItem("jobtex_theme");
    const isDark = saved ? saved === "dark" : true;
    setDark(isDark);
    document.documentElement.classList.toggle("dark", isDark);
  }, []);

  useEffect(() => {
    if (isAuthPage) {
      setAuthChecked(true);
      return;
    }
    let mounted = true;
    (async () => {
      try {
        const setup = await apiFetch<{ needs_setup: boolean }>("/api/setup/status");
        if (setup.needs_setup) {
          router.replace("/setup");
          return;
        }
        const me = await apiFetch<{ user: { email: string; full_name: string; role: string } }>("/api/auth/me");
        if (mounted) {
          setUser(me.user);
          setAuthChecked(true);
        }
        const ap = await apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] }));
        if (mounted) setPendingApprovals((ap.approvals || []).length);
      } catch {
        router.replace("/login");
      }
    })();
    return () => {
      mounted = false;
    };
  }, [isAuthPage, pathname, router]);

  const toggleTheme = () => {
    const next = !dark;
    setDark(next);
    document.documentElement.classList.toggle("dark", next);
    window.localStorage.setItem("jobtex_theme", next ? "dark" : "light");
  };

  const handleLogout = async () => {
    await apiFetch("/api/auth/logout", { method: "POST" }).catch(() => {});
    setStoredToken("");
    router.replace("/login");
  };

  if (isAuthPage) {
    return <>{children}</>;
  }

  if (!authChecked) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-sm text-muted-foreground">Connecting to Jobtex-Finder Orchestration Engine…</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex bg-background text-foreground">
      <aside className="w-64 shrink-0 border-r border-sidebar-border bg-sidebar flex flex-col">
        <div className="h-14 px-4 flex items-center gap-2.5 border-b border-sidebar-border">
          <div className="w-8 h-8 rounded-lg bg-teal-600 flex items-center justify-center text-white font-bold text-sm shadow-sm">
            JF
          </div>
          <div>
            <div className="font-semibold text-sm leading-tight">Jobtex-Finder</div>
            <div className="text-[11px] text-muted-foreground">Autonomous AI Recruiter</div>
          </div>
        </div>

        <nav className="flex-1 p-2.5 space-y-0.5 overflow-y-auto">
          {NAV_ITEMS.map(({ href, label, icon: Icon }) => {
            const active = pathname === href;
            return (
              <Link
                key={href}
                href={href}
                className={`flex items-center justify-between px-3 py-2 rounded-lg text-sm transition-colors ${
                  active
                    ? "bg-teal-500/15 text-teal-600 dark:text-teal-400 font-semibold border border-teal-500/20"
                    : "text-muted-foreground hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
                }`}
              >
                <span className="flex items-center gap-2.5">
                  <Icon className="w-4 h-4" />
                  {label}
                </span>
                {href === "/applications" && pendingApprovals > 0 && (
                  <Badge className="bg-amber-500 text-slate-950 h-5 px-1.5 text-[10px] font-bold">
                    {pendingApprovals}
                  </Badge>
                )}
              </Link>
            );
          })}
        </nav>

        <Separator />

        <div className="p-3 space-y-2.5">
          <div className="flex items-center justify-between text-xs text-muted-foreground px-1">
            <span className="truncate">{user?.email}</span>
            <Badge variant="secondary" className="uppercase text-[10px]">
              {user?.role}
            </Badge>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={toggleTheme} className="flex-1 text-xs">
              {dark ? <Sun className="w-3.5 h-3.5 mr-1.5" /> : <Moon className="w-3.5 h-3.5 mr-1.5" />}
              {dark ? "Light" : "Dark"}
            </Button>
            <Button variant="outline" size="sm" onClick={handleLogout} className="text-xs text-destructive">
              <LogOut className="w-3.5 h-3.5 mr-1" />
              Exit
            </Button>
          </div>
        </div>
      </aside>

      <main className="flex-1 min-w-0 overflow-x-hidden">
        <div className="max-w-7xl mx-auto p-6">{children}</div>
      </main>
    </div>
  );
}
