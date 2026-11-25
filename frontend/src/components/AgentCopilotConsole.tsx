"use client";

import React, { useMemo, useState } from "react";
import type { UIMessage } from "ai";
import { useChat } from "@ai-sdk/react";
import { createChat } from "@shadcn/helpers/ai-sdk";
import {
  Bot,
  Brain,
  CheckCircle2,
  Play,
  RotateCcw,
  Send,
  ShieldAlert,
  Sparkles,
  User,
  Wrench,
  XCircle,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Message,
  MessageAvatar,
  MessageContent,
  MessageFooter,
  MessageGroup,
  MessageHeader,
} from "@/components/ui/message";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceDescription,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "@/components/ui/trace";
import { apiFetch, formatTime, statusColor } from "@/lib/api";

type JobtexTools = {
  goal_decompose: {
    input: { instruction: string; portals: string[] };
    output: { categories: string[]; countries: string[]; min_match: number; target_apps: number };
  };
  discover_vacancies: {
    input: { portal: string; keywords: string[] };
    output: { vacancies_found: number; deduplicated: number; top_match: string };
  };
  tailor_documents: {
    input: { vacancy: string; candidate_sources: string[]; language: string };
    output: { cv_pdf: string; cover_letter_pdf: string; truthful_audit: string };
  };
  playwright_submit_application: {
    input: { employer: string; position: string; url: string; legal_declarations: string[] };
    output: { status: string; reference_number: string; auditor_verdict: string };
  };
};

type AgentUIMessage = UIMessage<unknown, Record<string, never>, JobtexTools>;

function buildMissionShowcaseChat() {
  return createChat<AgentUIMessage>({ messageIdPrefix: "jt-msg", toolCallIdPrefix: "jt-tool" })
    .user(
      "Find Cybersecurity Engineer & Cloud Security positions in Germany and Austria using my uploaded CV and LinkedIn profile, tailor truthful PDF/DOCX documents, and stage forms for my authorization."
    )
    .assistant(({ writer }) => {
      writer.reasoning(
        "Reading approved Candidate Profile & LinkedIn provenance (CISSP, AWS, Kubernetes, Zero Trust, SIEM). Dispatching Goal Agent and Planner intents across active portals."
      );
      writer
        .tool("goal_decompose", {
          title: "Goal Agent · Structured Search Constraints",
          input: {
            instruction: "Cybersecurity & Cloud Security in Germany & Austria",
            portals: ["Arbeitnow", "Greenhouse", "Remotive", "Mock Employer Lab"],
          },
        })
        .sleep(450)
        .output({
          categories: ["Cloud Security Engineer", "DevSecOps Engineer", "Security Architect"],
          countries: ["Germany", "Austria"],
          min_match: 70,
          target_apps: 15,
        });
      writer
        .tool("discover_vacancies", {
          title: "Job Discovery Worker · Multi-Portal Search",
          input: { portal: "Greenhouse + Arbeitnow + Mock Lab", keywords: ["Cloud Security", "Zero Trust", "SIEM"] },
        })
        .sleep(500)
        .output({
          vacancies_found: 18,
          deduplicated: 14,
          top_match: "Senior Cloud Security Engineer @ AlpineSec GmbH (91% match)",
        });
      writer
        .tool("tailor_documents", {
          title: "CV & Cover Letter Workers · Truthfulness Audit",
          input: {
            vacancy: "Senior Cloud Security Engineer @ AlpineSec GmbH",
            candidate_sources: ["uploaded_cv", "linkedin_pdf"],
            language: "en",
          },
        })
        .sleep(450)
        .output({
          cv_pdf: "cv_en_tailored_alpinesec.pdf",
          cover_letter_pdf: "cover_letter_en_alpinesec.pdf",
          truthful_audit: "PASSED — zero fabricated employers, dates, or certifications",
        });
      writer.text(
        "Discovered 14 unique vacancies and shortlisted AlpineSec GmbH (91% match). Tailored CV & cover letter passed QA truthfulness checks. Ready to stage the Playwright application form and request your submission approval."
      );
    })
    .user("Stage the AlpineSec GmbH multi-step form via Playwright and pause before submitting legal declarations.")
    .assistant(({ writer }) => {
      writer.reasoning(
        "Launching Playwright Browser Automation Worker under SSRF egress policy. Completing Step 1 fields, uploading CV & Cover Letter PDFs, and pausing at Step 2 legal & GDPR consent declarations for explicit human approval."
      );
      writer
        .tool("playwright_submit_application", {
          title: "Browser Worker · Multi-Step Form & Legal Consent Gate",
          needsApproval: true,
          input: {
            employer: "AlpineSec GmbH",
            position: "Senior Cloud Security Engineer (AWS / Zero Trust)",
            url: "http://127.0.0.1:9388/mock-employer/apply/sec-munich-01",
            legal_declarations: [
              "Confirm work authorization & candidate accuracy",
              "GDPR recruitment processing consent",
            ],
          },
          output: {
            status: "submitted",
            reference_number: "APP-2026-9F4C2A",
            auditor_verdict: "VERIFIED — Confirmation receipt & screenshot archived",
          },
        });
      writer.text(
        "Independent Auditor verified the confirmation receipt and archived evidence in PostgreSQL and the Exploration Graph."
      );
    });
}

const SUGGESTED_PROMPTS = [
  "Find Cloud Security Engineer & DevSecOps positions in Germany with visa sponsorship",
  "Visit http://127.0.0.1:9388/mock-employer and prepare applications for matching cybersecurity roles",
  "Search Remotive and Arbeitnow for Remote Security Architect positions (>=75% match)",
];

export default function AgentCopilotConsole({
  liveTraces = [],
  onTaskDispatched,
}: {
  liveTraces?: any[];
  onTaskDispatched?: (taskId: string) => void;
}) {
  const [seedKey, setSeedKey] = useState(0);
  const { chat, initialMessages, transport } = useMemo(() => {
    const c = buildMissionShowcaseChat();
    return { chat: c, initialMessages: c.get(2), transport: c.transport({ delayMs: 18 }) };
  }, [seedKey]);

  const { messages, sendMessage, status, addToolApprovalResponse } = useChat<AgentUIMessage>({
    id: `jobtex-ai-sdk-${seedKey}`,
    messages: initialMessages,
    transport,
  });

  const [livePrompt, setLivePrompt] = useState("");
  const [liveLog, setLiveLog] = useState<Array<{ id: string; role: "user" | "assistant"; text: string; taskId?: string; time: string }>>([]);
  const [dispatching, setDispatching] = useState(false);

  const nextDemoMsg = chat.next(messages);
  const isStreaming = status === "submitted" || status === "streaming";

  const dispatchRealTask = async (promptText: string) => {
    const clean = promptText.trim();
    if (!clean) return;
    setDispatching(true);
    const now = new Date().toISOString();
    setLiveLog((prev) => [...prev, { id: `u-${Date.now()}`, role: "user", text: clean, time: now }]);
    setLivePrompt("");
    try {
      const res = await apiFetch<{ id: string; goal: any }>("/api/tasks", {
        method: "POST",
        body: JSON.stringify({
          name: `AI Mission · ${clean.slice(0, 42)}`,
          instruction: clean,
          worker_concurrency: 3,
          submission_policy: "fill_and_approve",
          auto_start: true,
        }),
      });
      const goalSummary = `Main Brain initialized Task ${res.id.slice(0, 8)} and dispatched the Goal Agent & Planner.\nCategories: ${(res.goal?.job_categories || []).join(", ") || "Auto"}\nCountries: ${(res.goal?.countries || []).join(", ") || "Global"}\nTarget Applications: ${res.goal?.application_target ?? 20} (Approval Gate: fill_and_approve)`;
      setLiveLog((prev) => [
        ...prev,
        { id: `a-${Date.now()}`, role: "assistant", text: goalSummary, taskId: res.id, time: new Date().toISOString() },
      ]);
      onTaskDispatched?.(res.id);
    } catch (err: any) {
      setLiveLog((prev) => [
        ...prev,
        { id: `e-${Date.now()}`, role: "assistant", text: `Failed to dispatch task: ${err.message}`, time: new Date().toISOString() },
      ]);
    } finally {
      setDispatching(false);
    }
  };

  return (
    <Card className="border-border/80 shadow-sm">
      <CardHeader className="border-b border-border/60 pb-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <CardTitle className="flex items-center gap-2 text-base">
              <Sparkles className="size-4 text-teal-500" />
              Autonomous Agent Studio
              <Badge variant="secondary" className="text-[11px] font-mono">
                @shadcn/helpers/ai-sdk + AI Elements
              </Badge>
            </CardTitle>
            <CardDescription className="text-xs mt-0.5">
              Dispatch live missions to the Go Main Brain or step through streaming AI SDK reasoning, tool traces, and human-in-the-loop approval gates.
            </CardDescription>
          </div>
        </div>
      </CardHeader>

      <CardContent className="pt-4">
        <Tabs defaultValue="live" className="w-full">
          <TabsList className="mb-4">
            <TabsTrigger value="live">Live Main Brain Dispatch</TabsTrigger>
            <TabsTrigger value="interactive">Interactive AI SDK Trace & Approval Flow</TabsTrigger>
          </TabsList>

          {/* TAB 1: REAL BACKEND MISSION DISPATCH USING SHADCN MESSAGE + TRACE */}
          <TabsContent value="live" className="space-y-4">
            <div className="h-[360px] rounded-xl border border-border bg-background/60 p-3">
              <MessageScrollerProvider>
                <MessageScroller>
                  <MessageScrollerViewport>
                    <MessageScrollerContent className="gap-4 p-1">
                      {liveLog.length === 0 && (
                        <MessageScrollerItem>
                          <Message align="start">
                            <MessageAvatar className="size-8 bg-teal-600/15 text-teal-500">
                              <Bot className="size-4" />
                            </MessageAvatar>
                            <MessageContent>
                              <MessageHeader>Main Brain Coordinator · Ready</MessageHeader>
                              <div className="rounded-xl border border-border bg-card p-3 text-xs leading-relaxed">
                                Describe your employment objective below (including optional target websites like{" "}
                                <code className="text-teal-500">https://www.stellenanzeigen.de/</code> or the local mock
                                test portal). The Goal Agent, Planner, Workers, and Auditor will execute autonomously in the
                                background.
                              </div>
                            </MessageContent>
                          </Message>
                        </MessageScrollerItem>
                      )}

                      {liveLog.map((entry) => (
                        <MessageScrollerItem key={entry.id} scrollAnchor>
                          <Message align={entry.role === "user" ? "end" : "start"}>
                            <MessageAvatar
                              className={
                                entry.role === "user"
                                  ? "size-8 bg-secondary text-foreground"
                                  : "size-8 bg-teal-600/15 text-teal-500"
                              }
                            >
                              {entry.role === "user" ? <User className="size-4" /> : <Bot className="size-4" />}
                            </MessageAvatar>
                            <MessageContent>
                              <MessageHeader>
                                {entry.role === "user" ? "Operator" : "Main Brain Coordinator"} · {formatTime(entry.time)}
                              </MessageHeader>
                              <div
                                className={`rounded-xl px-3.5 py-2.5 text-xs whitespace-pre-wrap leading-relaxed ${
                                  entry.role === "user"
                                    ? "bg-teal-600 text-white"
                                    : "border border-border bg-card text-card-foreground"
                                }`}
                              >
                                {entry.text}
                              </div>
                              {entry.taskId && liveTraces.length > 0 && (
                                <Trace className="mt-1">
                                  <TraceCollapsible defaultOpen>
                                    <TraceCollapsibleTrigger>
                                      <TraceLine>
                                        <TraceIcon>
                                          <Wrench className="size-3.5 text-teal-500" />
                                        </TraceIcon>
                                        <TraceTitle>Live Worker Execution Traces ({liveTraces.length})</TraceTitle>
                                      </TraceLine>
                                    </TraceCollapsibleTrigger>
                                    <TraceCollapsibleContent>
                                      <div className="space-y-1.5 font-mono text-[11px]">
                                        {liveTraces.slice(0, 6).map((tr: any) => (
                                          <div key={tr.id} className="flex items-center gap-2">
                                            <span className={`badge ${statusColor(tr.event_type)}`}>{tr.agent_role}</span>
                                            <span className="truncate">{tr.message}</span>
                                          </div>
                                        ))}
                                      </div>
                                    </TraceCollapsibleContent>
                                  </TraceCollapsible>
                                </Trace>
                              )}
                            </MessageContent>
                          </Message>
                        </MessageScrollerItem>
                      ))}
                    </MessageScrollerContent>
                  </MessageScrollerViewport>
                  <MessageScrollerButton />
                </MessageScroller>
              </MessageScrollerProvider>
            </div>

            {/* Prompt suggestions */}
            <div className="flex flex-wrap gap-1.5">
              {SUGGESTED_PROMPTS.map((s) => (
                <Button
                  key={s}
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => setLivePrompt(s)}
                  className="text-[11px] max-w-full truncate"
                >
                  {s}
                </Button>
              ))}
            </div>

            <form
              onSubmit={(e) => {
                e.preventDefault();
                void dispatchRealTask(livePrompt);
              }}
              className="flex gap-2 items-end"
            >
              <Textarea
                value={livePrompt}
                onChange={(e) => setLivePrompt(e.target.value)}
                placeholder="Tell Main Brain what jobs to discover, analyze, and prepare…"
                className="min-h-[56px] text-xs"
              />
              <Button type="submit" disabled={dispatching || !livePrompt.trim()} className="h-10 px-4">
                <Send className="size-3.5 mr-1.5" />
                {dispatching ? "Dispatching…" : "Dispatch"}
              </Button>
            </form>
          </TabsContent>

          {/* TAB 2: @SHADCN/HELPERS/AI-SDK STREAMING USECHAT + HUMAN-IN-THE-LOOP APPROVAL */}
          <TabsContent value="interactive" className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="text-xs text-muted-foreground">
                Powered by <code className="text-teal-500">createChat()</code> from <code>@shadcn/helpers/ai-sdk</code>{" "}
                streaming typed reasoning, tool calls, and human-in-the-loop approval gates via <code>useChat()</code>.
              </div>
              <div className="flex gap-2">
                <Button
                  type="button"
                  size="sm"
                  disabled={!nextDemoMsg || isStreaming}
                  onClick={() => {
                    if (nextDemoMsg && !isStreaming) void sendMessage(nextDemoMsg);
                  }}
                >
                  <Play className="size-3.5 mr-1" />
                  {nextDemoMsg ? "Stream Next Agent Turn" : "All Turns Streamed"}
                </Button>
                <Button type="button" size="sm" variant="outline" onClick={() => setSeedKey((k) => k + 1)}>
                  <RotateCcw className="size-3.5 mr-1" /> Reset Stream
                </Button>
              </div>
            </div>

            <div className="h-[400px] rounded-xl border border-border bg-background/60 p-3">
              <MessageScrollerProvider>
                <MessageScroller>
                  <MessageScrollerViewport>
                    <MessageScrollerContent className="gap-4 p-1">
                      <MessageGroup>
                        {messages.map((m) => (
                          <MessageScrollerItem key={m.id} scrollAnchor>
                            <Message align={m.role === "user" ? "end" : "start"}>
                              <MessageAvatar
                                className={
                                  m.role === "user"
                                    ? "size-8 bg-secondary text-foreground"
                                    : "size-8 bg-teal-600/15 text-teal-500"
                                }
                              >
                                {m.role === "user" ? <User className="size-4" /> : <Bot className="size-4" />}
                              </MessageAvatar>
                              <MessageContent>
                                <MessageHeader>
                                  {m.role === "user" ? "Operator Objective" : "Jobtex-Finder Multi-Agent Pipeline"}
                                </MessageHeader>

                                {m.parts.map((part: any, idx: number) => {
                                  if (part.type === "reasoning") {
                                    return (
                                      <Trace key={idx}>
                                        <TraceCollapsible defaultOpen>
                                          <TraceCollapsibleTrigger>
                                            <TraceLine status={part.state === "streaming" ? "running" : undefined}>
                                              <TraceIcon>
                                                <Brain className="size-3.5 text-indigo-400" />
                                              </TraceIcon>
                                              <TraceTitle>Planner & Main Brain Reasoning</TraceTitle>
                                              <TraceDescription>
                                                {part.state === "streaming" ? "thinking…" : "complete"}
                                              </TraceDescription>
                                            </TraceLine>
                                          </TraceCollapsibleTrigger>
                                          <TraceCollapsibleContent className="text-xs italic">
                                            {part.text}
                                          </TraceCollapsibleContent>
                                        </TraceCollapsible>
                                      </Trace>
                                    );
                                  }

                                  if (typeof part.type === "string" && part.type.startsWith("tool-")) {
                                    const toolName = part.type.replace(/^tool-/, "");
                                    const needsUserApproval = part.state === "approval-requested";
                                    const isRunning = part.state === "input-streaming" || part.state === "input-available";
                                    const isDenied = part.state === "output-denied";
                                    const isError = part.state === "output-error";
                                    return (
                                      <Trace key={part.toolCallId || idx}>
                                        <TraceCollapsible defaultOpen={needsUserApproval || isRunning}>
                                          <TraceCollapsibleTrigger>
                                            <TraceLine
                                              status={
                                                isRunning
                                                  ? "running"
                                                  : isError || isDenied
                                                  ? "error"
                                                  : needsUserApproval
                                                  ? "pending"
                                                  : undefined
                                              }
                                            >
                                              <TraceIcon>
                                                {needsUserApproval ? (
                                                  <ShieldAlert className="size-3.5 text-amber-500" />
                                                ) : (
                                                  <Wrench className="size-3.5 text-teal-500" />
                                                )}
                                              </TraceIcon>
                                              <TraceTitle>{part.title || toolName}</TraceTitle>
                                              <TraceDescription>{part.state}</TraceDescription>
                                            </TraceLine>
                                          </TraceCollapsibleTrigger>
                                          <TraceCollapsibleContent className="space-y-2 text-xs">
                                            <pre className="rounded-lg bg-muted p-2.5 text-[11px] overflow-x-auto">
                                              {JSON.stringify(
                                                { input: part.input, ...(part.output ? { output: part.output } : {}) },
                                                null,
                                                2
                                              )}
                                            </pre>

                                            {needsUserApproval && part.approval?.id && (
                                              <div className="flex flex-wrap items-center gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 p-2.5">
                                                <span className="text-amber-500 font-medium text-xs">
                                                  Human Approval Gate: Authorize legal declarations & live form submission?
                                                </span>
                                                <div className="flex gap-2 ml-auto">
                                                  <Button
                                                    type="button"
                                                    size="xs"
                                                    onClick={() =>
                                                      void addToolApprovalResponse({
                                                        id: part.approval.id,
                                                        approved: true,
                                                        reason: "Operator verified CV, Cover Letter, and legal declarations",
                                                      })
                                                    }
                                                  >
                                                    <CheckCircle2 className="size-3 mr-1" /> Approve & Submit
                                                  </Button>
                                                  <Button
                                                    type="button"
                                                    size="xs"
                                                    variant="destructive"
                                                    onClick={() =>
                                                      void addToolApprovalResponse({
                                                        id: part.approval.id,
                                                        approved: false,
                                                        reason: "Operator withheld submission",
                                                      })
                                                    }
                                                  >
                                                    <XCircle className="size-3 mr-1" /> Deny
                                                  </Button>
                                                </div>
                                              </div>
                                            )}
                                          </TraceCollapsibleContent>
                                        </TraceCollapsible>
                                      </Trace>
                                    );
                                  }

                                  if (part.type === "text" && part.text) {
                                    return (
                                      <div
                                        key={idx}
                                        className={`rounded-xl px-3.5 py-2.5 text-xs leading-relaxed ${
                                          m.role === "user"
                                            ? "bg-teal-600 text-white"
                                            : "border border-border bg-card text-card-foreground"
                                        }`}
                                      >
                                        {part.text}
                                      </div>
                                    );
                                  }
                                  return null;
                                })}

                                <MessageFooter>
                                  {m.role === "assistant" ? "Audited · Grounded in verified candidate data" : "User Instruction"}
                                </MessageFooter>
                              </MessageContent>
                            </Message>
                          </MessageScrollerItem>
                        ))}
                      </MessageGroup>
                    </MessageScrollerContent>
                  </MessageScrollerViewport>
                  <MessageScrollerButton />
                </MessageScroller>
              </MessageScrollerProvider>
            </div>
          </TabsContent>
        </Tabs>
      </CardContent>
    </Card>
  );
}
