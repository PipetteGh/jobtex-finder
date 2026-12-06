"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import React, { useEffect, useMemo, useState } from "react";
import {
  Activity,
  BellRing,
  Bot,
  Brain,
  Briefcase,
  ClipboardList,
  FileText,
  FolderOpen,
  Globe,
  LayoutDashboard,
  LogOut,
  MessageSquare,
  MonitorPlay,
  Moon,
  Network,
  PanelLeft,
  Plug,
  Radio,
  ScrollText,
  Search,
  Send,
  Settings2,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  Sun,
  Target,
  Terminal,
  UserCheck,
  Wrench,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import ToastCenter from "@/components/ToastCenter";
import NotificationBell from "@/components/NotificationBell";
import OnboardingWizard from "@/components/OnboardingWizard";
import LandingPage from "@/components/LandingPage";
import { apiFetch, setStoredToken } from "@/lib/api";

interface NavItem {
  href: string;
  label: string;
  icon: React.ComponentType<{ className?: string }>;
  badgeKey?: "approvals" | "tasksToday" | "jobs" | "submitted" | "notifications" | "portals";
}

interface NavGroup {
  label: string;
  items: NavItem[];
}

const NAV_GROUPS: NavGroup[] = [
  {
    label: "Functions",
    items: [
      { href: "/", label: "Dashboard", icon: LayoutDashboard },
      { href: "/chat", label: "Chat", icon: MessageSquare },
      { href: "/tasks", label: "Tasks", icon: Target, badgeKey: "tasksToday" },
      { href: "/jobs", label: "Job Opportunities", icon: Briefcase, badgeKey: "jobs" },
      { href: "/applications", label: "Applications", icon: Send, badgeKey: "submitted" },
      { href: "/candidate", label: "Candidate & LinkedIn", icon: UserCheck },
      { href: "/documents", label: "Documents", icon: FileText },
      { href: "/executions", label: "Tool Execution", icon: Terminal },
      { href: "/llm-records", label: "LLM Recording", icon: Radio },
      { href: "/graph", label: "Graph Explorer", icon: Network },
      { href: "/activity", label: "Live Activity", icon: Activity },
      { href: "/portals", label: "Job Portals", icon: Globe, badgeKey: "portals" },
      { href: "/browser", label: "Browser Sessions", icon: MonitorPlay },
      { href: "/workspace", label: "Workspace", icon: FolderOpen },
    ],
  },
  {
    label: "System",
    items: [
      { href: "/providers", label: "LLM", icon: Brain },
      { href: "/agents", label: "Agent", icon: Bot },
      { href: "/mcp", label: "MCP", icon: Plug },
      { href: "/skills", label: "Skill", icon: Sparkles },
      { href: "/tools", label: "Tools", icon: Wrench },
      { href: "/notifications", label: "Notifications", icon: BellRing, badgeKey: "notifications" },
      { href: "/guardrails", label: "Guardrail Rules", icon: ShieldAlert },
      { href: "/approvals", label: "Approval Records", icon: ClipboardList, badgeKey: "approvals" },
      { href: "/settings", label: "System Settings", icon: Settings2 },
    ],
  },
];

export default function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [user, setUser] = useState<{ email: string; full_name: string; role: string } | null>(null);
  const [authChecked, setAuthChecked] = useState(false);
  const [showLanding, setShowLanding] = useState(false);
  const [dark, setDark] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [pendingApprovals, setPendingApprovals] = useState(0);
  const [navCounts, setNavCounts] = useState<{
    tasksToday: number;
    jobs: number;
    submitted: number;
    notifications: number;
    portals: number;
  }>({ tasksToday: 0, jobs: 0, submitted: 0, notifications: 0, portals: 0 });
  const [cmdOpen, setCmdOpen] = useState(false);
  const [cmdQuery, setCmdQuery] = useState("");
  const [onboardingOpen, setOnboardingOpen] = useState(false);

  const isAuthPage = pathname === "/login" || pathname === "/setup" || pathname === "/register" || pathname === "/welcome";
  const visibleNavGroups = useMemo<NavGroup[]>(() => {
    if (user?.role === "superadmin") {
      return [
        {
          label: "Administration",
          items: [
            { href: "/superadmin", label: "Super Admin", icon: ShieldCheck },
            { href: "/logs", label: "System Logs", icon: ScrollText },
          ],
        },
        ...NAV_GROUPS,
      ];
    }
    return NAV_GROUPS;
  }, [user?.role]);
  const allItems = useMemo(() => visibleNavGroups.flatMap((g) => g.items), [visibleNavGroups]);

  // Set dynamic page-specific document.title with "|" separator on every route
  useEffect(() => {
    if (typeof document === "undefined") return;
    const ROUTE_TITLES: Record<string, string> = {
      "/welcome": "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform",
      "/login": "Sign In | Jobtex-Finder",
      "/register": "Create Account | Jobtex-Finder",
      "/setup": "Initial Setup | Jobtex-Finder",
      "/superadmin": "Super Admin | Jobtex-Finder",
      "/chat": "Chat | Jobtex-Finder",
      "/tasks": "Tasks | Jobtex-Finder",
      "/jobs": "Job Opportunities | Jobtex-Finder",
      "/applications": "Applications | Jobtex-Finder",
      "/candidate": "Candidate & LinkedIn | Jobtex-Finder",
      "/documents": "Documents | Jobtex-Finder",
      "/executions": "Tool Execution | Jobtex-Finder",
      "/llm-records": "LLM Recording | Jobtex-Finder",
      "/graph": "Graph Explorer | Jobtex-Finder",
      "/activity": "Live Activity | Jobtex-Finder",
      "/portals": "Job Portals | Jobtex-Finder",
      "/browser": "Browser Sessions | Jobtex-Finder",
      "/workspace": "Workspace | Jobtex-Finder",
      "/providers": "LLM Providers | Jobtex-Finder",
      "/agents": "Agents | Jobtex-Finder",
      "/mcp": "MCP Servers | Jobtex-Finder",
      "/skills": "Skills | Jobtex-Finder",
      "/tools": "Tools | Jobtex-Finder",
      "/notifications": "Notifications | Jobtex-Finder",
      "/guardrails": "Guardrail Rules | Jobtex-Finder",
      "/approvals": "Approval Records | Jobtex-Finder",
      "/logs": "Logs | Jobtex-Finder",
      "/settings": "System Settings | Jobtex-Finder",
    };
    const cleanPath = (pathname || "/").replace(/\/+$/, "") || "/";
    let nextTitle = "Dashboard | Jobtex-Finder";
    if (cleanPath === "/") {
      nextTitle =
        showLanding && !user
          ? "Jobtex-Finder | Autonomous AI Job Discovery & Application Platform"
          : "Dashboard | Jobtex-Finder";
    } else if (ROUTE_TITLES[cleanPath]) {
      nextTitle = ROUTE_TITLES[cleanPath];
    } else {
      const seg = cleanPath.replace(/^\//, "").split("/")[0] || "Dashboard";
      const pretty = seg.charAt(0).toUpperCase() + seg.slice(1).replace(/-/g, " ");
      nextTitle = `${pretty} | Jobtex-Finder`;
    }
    document.title = nextTitle;
    const t = window.setTimeout(() => {
      document.title = nextTitle;
    }, 50);
    return () => window.clearTimeout(t);
  }, [pathname, showLanding, user]);

  // Track EVERY page navigation & key UI interactions for Super Admin visitor analytics (enriched via ipwho.is)
  useEffect(() => {
    if (typeof window === "undefined") return;
    const currentPath = pathname || "/";
    apiFetch("/api/visitors/track", {
      method: "POST",
      body: JSON.stringify({
        path: currentPath,
        event_type: "page_view",
        action: `Viewed ${currentPath}`,
      }),
    }).catch(() => {});
  }, [pathname]);

  useEffect(() => {
    if (typeof window === "undefined") return;
    let lastSent = 0;
    const onClick = (e: MouseEvent) => {
      const now = Date.now();
      if (now - lastSent < 1200) return;
      const target = (e.target as HTMLElement | null)?.closest("button, a[href]");
      if (!target) return;
      const label = (target.getAttribute("title") || target.textContent || "").trim().replace(/\s+/g, " ").slice(0, 80);
      if (!label) return;
      lastSent = now;
      apiFetch("/api/visitors/track", {
        method: "POST",
        body: JSON.stringify({
          path: window.location.pathname || "/",
          event_type: target.tagName === "A" ? "navigation_click" : "button_click",
          action: `Clicked "${label}"`,
        }),
      }).catch(() => {});
    };
    window.addEventListener("click", onClick, { passive: true });
    return () => window.removeEventListener("click", onClick);
  }, []);

  // Default to crisp ARTEX Light Mode unless user explicitly chose Dark Mode
  useEffect(() => {
    const saved = window.localStorage.getItem("jobtex_theme");
    const isDark = saved === "dark";
    setDark(isDark);
    document.documentElement.classList.toggle("dark", isDark);
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCmdOpen((v) => !v);
      } else if (e.key === "Escape") {
        setCmdOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    const onOpenOnboarding = () => setOnboardingOpen(true);
    window.addEventListener("jobtex:open-onboarding", onOpenOnboarding);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("jobtex:open-onboarding", onOpenOnboarding);
    };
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
          setShowLanding(false);
          setUser(me.user);
          setAuthChecked(true);
        }
        apiFetch<{ onboarding_completed: boolean }>("/api/candidate/onboarding")
          .then((ob) => {
            if (!mounted) return;
            const forceParam = typeof window !== "undefined" && window.location.search.includes("onboarding=1");
            const deviceKey = `jobtex_device_onboarded_${me.user.email}`;
            const isNewDevice = typeof window !== "undefined" && !window.localStorage.getItem(deviceKey);
            const isSuperAdmin = me.user.role === "superadmin";
            if (forceParam || (!isSuperAdmin && (ob.onboarding_completed === false || isNewDevice))) {
              setOnboardingOpen(true);
            }
          })
          .catch(() => {});
        const refreshCounts = async () => {
          const [ap, ov, tasksRes, notifRes, portalsRes] = await Promise.all([
            apiFetch<{ approvals: any[] }>("/api/approvals?status=pending").catch(() => ({ approvals: [] })),
            apiFetch<any>("/api/overview").catch(() => null),
            apiFetch<{ tasks: any[] }>("/api/tasks?limit=100").catch(() => ({ tasks: [] })),
            apiFetch<{ notifications: any[] }>("/api/notifications").catch(() => ({ notifications: [] })),
            apiFetch<{ portals: any[] }>("/api/portals").catch(() => ({ portals: [] })),
          ]);
          if (!mounted) return;
          setPendingApprovals((ap.approvals || []).length);
          const todayKey = new Date().toISOString().slice(0, 10);
          const tasksToday = (tasksRes.tasks || []).filter((t: any) => String(t.created_at || "").slice(0, 10) === todayKey).length;
          const unreadNotifs = (notifRes.notifications || []).filter((n: any) => !n.is_read).length;
          setNavCounts({
            tasksToday,
            jobs: Number(ov?.kpis?.total_jobs_discovered || 0),
            submitted: Number(ov?.kpis?.applications_submitted || 0),
            notifications: unreadNotifs,
            portals: (portalsRes.portals || []).length,
          });
        };
        await refreshCounts();
        const timer = setInterval(refreshCounts, 12000);
        return () => clearInterval(timer);
      } catch {
        if (pathname === "/") {
          if (mounted) {
            setUser(null);
            setShowLanding(true);
            setAuthChecked(true);
          }
        } else {
          router.replace("/login");
        }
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
      <div className="min-h-screen flex items-center justify-center bg-background text-foreground">
        <div className="text-sm text-muted-foreground">Loading Jobtex-Finder…</div>
      </div>
    );
  }

  if (showLanding && !user && pathname === "/") {
    return <LandingPage />;
  }

  const filteredCmd = allItems.filter(
    (it) => it.label.toLowerCase().includes(cmdQuery.toLowerCase()) || it.href.toLowerCase().includes(cmdQuery.toLowerCase())
  );

  return (
    <div className="h-screen overflow-hidden flex bg-background text-foreground relative">
      {/* Mobile Sidebar Backdrop */}
      {mobileNavOpen && (
        <div
          className="fixed inset-0 z-30 bg-black/50 backdrop-blur-[1px] md:hidden"
          onClick={() => setMobileNavOpen(false)}
        />
      )}

      {/* Grouped Collapsible Sticky Sidebar (Slide-over Drawer on Mobile, Sticky on md+) */}
      <aside
        className={`${
          collapsed ? "md:w-16" : "md:w-60"
        } w-64 h-screen shrink-0 border-r border-sidebar-border bg-sidebar flex flex-col transition-all duration-150 fixed inset-y-0 left-0 z-40 md:static ${
          mobileNavOpen ? "translate-x-0" : "-translate-x-full md:translate-x-0"
        }`}
      >
        <div className="h-12 px-3.5 flex items-center gap-2.5 border-b border-sidebar-border">
          <Link href="/" className="flex items-center gap-2.5 min-w-0">
            <img src="/logo.svg" alt="Jobtex-Finder" className="w-7 h-7 rounded-md shrink-0" />
            {!collapsed && <span className="font-semibold text-[15px] tracking-tight truncate">JOBTEX</span>}
          </Link>
        </div>

        <nav className="flex-1 p-2 space-y-4 overflow-y-auto">
          {visibleNavGroups.map((group) => (
            <div key={group.label} className="space-y-0.5">
              {!collapsed && (
                <div className="px-2.5 py-1 text-[11px] font-medium text-muted-foreground">
                  {group.label}
                </div>
              )}
              {group.items.map(({ href, label, icon: Icon, badgeKey }) => {
                const active = pathname === href;
                return (
                  <Link
                    key={href}
                    href={href}
                    onClick={() => setMobileNavOpen(false)}
                    title={collapsed ? label : undefined}
                    className={`flex items-center justify-between px-2.5 py-1.5 rounded-md text-[13px] transition-colors ${
                      active
                        ? "bg-sidebar-accent text-sidebar-accent-foreground font-medium"
                        : "text-sidebar-foreground/80 hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground"
                    }`}
                  >
                    <span className="flex items-center gap-2.5 min-w-0">
                      <Icon className="w-4 h-4 shrink-0 text-muted-foreground" />
                      {!collapsed && <span className="truncate">{label}</span>}
                    </span>
                    {!collapsed && badgeKey === "approvals" && pendingApprovals > 0 && (
                      <span className="inline-flex items-center justify-center min-w-4 h-4 px-1 rounded-full bg-amber-500 text-white text-[10px] font-bold">
                        {pendingApprovals}
                      </span>
                    )}
                    {!collapsed && badgeKey === "notifications" && navCounts.notifications > 0 && (
                      <span className="inline-flex items-center justify-center min-w-4 h-4 px-1 rounded-full bg-rose-500 text-white text-[10px] font-bold">
                        {navCounts.notifications > 99 ? "99+" : navCounts.notifications}
                      </span>
                    )}
                    {!collapsed && badgeKey === "tasksToday" && navCounts.tasksToday > 0 && (
                      <span
                        title={`${navCounts.tasksToday} task(s) today`}
                        className="inline-flex items-center justify-center min-w-4 h-4 px-1.5 rounded-full bg-teal-500/15 text-teal-600 dark:text-teal-400 text-[10px] font-semibold"
                      >
                        {navCounts.tasksToday}
                      </span>
                    )}
                    {!collapsed && badgeKey === "submitted" && navCounts.submitted > 0 && (
                      <span
                        title={`${navCounts.submitted} verified submitted`}
                        className="inline-flex items-center justify-center min-w-4 h-4 px-1.5 rounded-full bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 text-[10px] font-semibold"
                      >
                        {navCounts.submitted}
                      </span>
                    )}
                    {!collapsed && badgeKey === "jobs" && navCounts.jobs > 0 && (
                      <span className="inline-flex items-center justify-center min-w-4 h-4 px-1.5 rounded-full bg-muted text-muted-foreground text-[10px] font-medium">
                        {navCounts.jobs > 999 ? `${(navCounts.jobs / 1000).toFixed(1)}k` : navCounts.jobs}
                      </span>
                    )}
                    {!collapsed && badgeKey === "portals" && navCounts.portals > 0 && (
                      <span className="inline-flex items-center justify-center min-w-4 h-4 px-1.5 rounded-full bg-muted text-muted-foreground text-[10px] font-medium">
                        {navCounts.portals}
                      </span>
                    )}
                  </Link>
                );
              })}
            </div>
          ))}
        </nav>

        <div className="p-2.5 border-t border-sidebar-border flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <div className="w-7 h-7 rounded-full bg-muted border border-border flex items-center justify-center text-xs font-semibold shrink-0">
              {(user?.full_name || user?.email || "A")[0].toUpperCase()}
            </div>
            {!collapsed && (
              <div className="min-w-0">
                <div className="text-xs font-medium truncate">{user?.full_name || "Operator"}</div>
                <div className="text-[10px] text-muted-foreground truncate">{user?.email}</div>
              </div>
            )}
          </div>
          {!collapsed && (
            <Button variant="ghost" size="icon-sm" onClick={handleLogout} title="Sign out" className="shrink-0 text-muted-foreground hover:text-destructive">
              <LogOut className="w-3.5 h-3.5" />
            </Button>
          )}
        </div>
      </aside>

      {/* Main Content Area with Sticky Top Bar & Independent Scroll */}
      <div className="flex-1 min-w-0 h-screen overflow-y-auto flex flex-col">
        <header className="h-12 shrink-0 border-b border-border bg-background/95 backdrop-blur px-4 flex items-center justify-between gap-3 sticky top-0 z-20">
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              size="icon-sm"
              onClick={() => {
                if (typeof window !== "undefined" && window.innerWidth < 768) {
                  setMobileNavOpen((v) => !v);
                } else {
                  setCollapsed((v) => !v);
                }
              }}
              title="Toggle sidebar"
            >
              <PanelLeft className="w-4 h-4" />
            </Button>
            <div className="h-4 w-px bg-border" />
            <button
              type="button"
              onClick={() => setCmdOpen(true)}
              className="flex items-center gap-2 text-xs text-muted-foreground hover:text-foreground px-2.5 py-1 rounded-md border border-transparent hover:border-border hover:bg-muted/60 transition"
            >
              <Search className="w-3.5 h-3.5" />
              <span>Search</span>
              <kbd className="ml-2 px-1.5 py-0.5 text-[10px] font-mono rounded border border-border bg-muted">Ctrl K</kbd>
            </button>
          </div>

          <div className="flex items-center gap-1.5">
            <NotificationBell />
            <Link href="/settings">
              <Button variant="outline" size="icon-sm" title="System Settings">
                <Settings2 className="w-3.5 h-3.5" />
              </Button>
            </Link>
            <Button variant="outline" size="icon-sm" onClick={toggleTheme} title={dark ? "Switch to Light Mode" : "Switch to Dark Mode"}>
              {dark ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </Button>
            <Badge variant="secondary" className="uppercase text-[10px] ml-1">
              {user?.role || "admin"}
            </Badge>
          </div>
        </header>

        <main className="flex-1 min-w-0 overflow-x-hidden">
          <div className="max-w-[1440px] mx-auto p-3 sm:p-5 lg:p-6">{children}</div>
        </main>
      </div>

      {/* Quick Jump Command Palette (Ctrl+K) */}
      {cmdOpen && (
        <div
          className="fixed inset-0 z-50 bg-black/30 backdrop-blur-[1px] flex items-start justify-center pt-24 px-4"
          onClick={() => setCmdOpen(false)}
        >
          <div
            className="w-full max-w-md rounded-xl border border-border bg-card shadow-xl overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="p-3 border-b border-border flex items-center gap-2">
              <Search className="w-4 h-4 text-muted-foreground" />
              <Input
                autoFocus
                value={cmdQuery}
                onChange={(e) => setCmdQuery(e.target.value)}
                placeholder="Jump to page (Tasks, Chat, Agents, Skills, Guardrails, Logs…)"
                className="border-0 shadow-none focus-visible:ring-0 h-8 text-sm"
              />
            </div>
            <div className="max-h-72 overflow-y-auto p-1.5 space-y-0.5">
              {filteredCmd.map(({ href, label, icon: Icon }) => (
                <button
                  key={href}
                  type="button"
                  onClick={() => {
                    setCmdOpen(false);
                    setCmdQuery("");
                    router.push(href);
                  }}
                  className="w-full flex items-center justify-between px-3 py-2 rounded-md text-xs hover:bg-muted transition text-left"
                >
                  <span className="flex items-center gap-2.5 font-medium">
                    <Icon className="w-3.5 h-3.5 text-muted-foreground" />
                    {label}
                  </span>
                  <span className="font-mono text-[10px] text-muted-foreground">{href}</span>
                </button>
              ))}
            </div>
          </div>
        </div>
      )}
      <OnboardingWizard
        open={onboardingOpen}
        onClose={() => {
          if (typeof window !== "undefined" && user?.email) {
            window.localStorage.setItem(`jobtex_device_onboarded_${user.email}`, "1");
          }
          setOnboardingOpen(false);
        }}
        onCompleted={() => {
          if (typeof window !== "undefined" && user?.email) {
            window.localStorage.setItem(`jobtex_device_onboarded_${user.email}`, "1");
          }
          setOnboardingOpen(false);
        }}
      />
      <ToastCenter />
    </div>
  );
}
