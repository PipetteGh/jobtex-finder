import assert from "node:assert/strict";
import { describe, it } from "node:test";
import fs from "node:fs";
import path from "node:path";

describe("Jobtex-Finder Frontend Integrity Checks", () => {
  const requiredPages = [
    "src/app/page.tsx",
    "src/app/login/page.tsx",
    "src/app/setup/page.tsx",
    "src/app/tasks/page.tsx",
    "src/app/agents/page.tsx",
    "src/app/activity/page.tsx",
    "src/app/jobs/page.tsx",
    "src/app/applications/page.tsx",
    "src/app/candidate/page.tsx",
    "src/app/documents/page.tsx",
    "src/app/portals/page.tsx",
    "src/app/providers/page.tsx",
    "src/app/graph/page.tsx",
    "src/app/browser/page.tsx",
    "src/app/skills/page.tsx",
    "src/app/settings/page.tsx",
    "src/app/chat/page.tsx",
    "src/app/executions/page.tsx",
    "src/app/llm-records/page.tsx",
    "src/app/workspace/page.tsx",
    "src/app/mcp/page.tsx",
    "src/app/tools/page.tsx",
    "src/app/notifications/page.tsx",
    "src/app/guardrails/page.tsx",
    "src/app/approvals/page.tsx",
    "src/app/logs/page.tsx",
  ];

  it("includes every mandatory dashboard route from Section 17 & 9A", () => {
    for (const rel of requiredPages) {
      assert.ok(fs.existsSync(path.resolve(rel)), `missing required page: ${rel}`);
    }
  });

  it("installs and uses @shadcn/helpers/ai-sdk, @ai-sdk/react, and shadcn/ui AI Elements", () => {
    const pkg = JSON.parse(fs.readFileSync(path.resolve("package.json"), "utf8"));
    assert.ok(pkg.dependencies["@shadcn/helpers"], "@shadcn/helpers must be installed");
    assert.ok(pkg.dependencies["@ai-sdk/react"], "@ai-sdk/react must be installed");
    assert.ok(pkg.dependencies["ai"], "ai SDK must be installed");

    for (const comp of ["message.tsx", "message-scroller.tsx", "trace.tsx", "card.tsx", "button.tsx", "badge.tsx", "tabs.tsx"]) {
      assert.ok(fs.existsSync(path.resolve("src/components/ui", comp)), `missing shadcn/ui component ${comp}`);
    }

    const consoleCode = fs.readFileSync(path.resolve("src/components/AgentCopilotConsole.tsx"), "utf8");
    assert.ok(consoleCode.includes("@shadcn/helpers/ai-sdk"), "AgentCopilotConsole must import @shadcn/helpers/ai-sdk");
    assert.ok(consoleCode.includes("createChat"), "AgentCopilotConsole must use createChat");
    assert.ok(consoleCode.includes("useChat"), "AgentCopilotConsole must use useChat");
    assert.ok(consoleCode.includes("addToolApprovalResponse"), "AgentCopilotConsole must wire human-in-the-loop approval");
  });

  it("wires live backend API routes without hardcoded mock application success", () => {
    const appsCode = fs.readFileSync(path.resolve("src/app/applications/page.tsx"), "utf8");
    assert.ok(appsCode.includes("/api/applications"), "applications page must call /api/applications");
    assert.ok(appsCode.includes("/api/approvals"), "applications page must call /api/approvals");

    const candCode = fs.readFileSync(path.resolve("src/app/candidate/page.tsx"), "utf8");
    assert.ok(candCode.includes("/api/candidate/linkedin/connect"), "candidate page must wire LinkedIn connect");
    assert.ok(candCode.includes("/api/candidate/linkedin/import"), "candidate page must wire LinkedIn PDF import");
    assert.ok(candCode.includes("/api/candidate/reconciliation/"), "candidate page must wire reconciliation approval");

    const actCode = fs.readFileSync(path.resolve("src/app/activity/page.tsx"), "utf8");
    assert.ok(actCode.includes("EventSource"), "live activity must use real SSE EventSource");
  });

  it("includes branded SVG logo and ARTEX-parity operational controls", () => {
    assert.ok(fs.existsSync(path.resolve("public/logo.svg")), "missing branded public/logo.svg");

    const tasksCode = fs.readFileSync(path.resolve("src/app/tasks/page.tsx"), "utf8");
    assert.ok(tasksCode.includes("/api/task-templates"), "tasks page must wire campaign templates");
    assert.ok(tasksCode.includes("/side-questions"), "tasks page must wire /btw side questions");
    assert.ok(tasksCode.includes("/intents/"), "tasks page must wire per-intent intervention");

    const provCode = fs.readFileSync(path.resolve("src/app/providers/page.tsx"), "utf8");
    assert.ok(provCode.includes("/api/llm/records"), "providers page must wire wire-level LLM records");

    const setCode = fs.readFileSync(path.resolve("src/app/settings/page.tsx"), "utf8");
    assert.ok(setCode.includes("/api/egress/profile"), "settings page must wire egress governor");
    assert.ok(setCode.includes("logStreamURL"), "settings page must wire SSE log stream");

    const apiCode = fs.readFileSync(path.resolve("src/lib/api.ts"), "utf8");
    assert.ok(apiCode.includes("/api/reports/export"), "api helper must wire verification report exports");

    const skillsCode = fs.readFileSync(path.resolve("src/app/skills/page.tsx"), "utf8");
    assert.ok(skillsCode.includes("/api/skills/stats"), "skills page must wire runtime usage stats");
    assert.ok(skillsCode.includes("/api/skills/gaps"), "skills page must wire skill gaps analytics");
    assert.ok(skillsCode.includes("/api/skills/upload"), "skills page must wire .md/.zip upload");
    assert.ok(skillsCode.includes("/api/skills/create"), "skills page must wire skill authoring");
    assert.ok(skillsCode.includes("/visibility"), "skills page must wire per-agent visibility toggles");
    assert.ok(skillsCode.includes("/invoke"), "skills page must wire live skill test invocation");

    const layoutCode = fs.readFileSync(path.resolve("src/app/layout.tsx"), "utf8");
    assert.ok(!layoutCode.includes('"dark"'), "layout must default to ARTEX Light Mode theme");

    const agentsCode = fs.readFileSync(path.resolve("src/app/agents/page.tsx"), "utf8");
    assert.ok(agentsCode.includes("/api/agent-definitions"), "agents page must wire Built-in/Custom/Auto-Spawned Agent Directory");
    assert.ok(tasksCode.includes("/approaches"), "tasks page must wire Adaptive Multi-Approach Pivots");
    assert.ok(tasksCode.includes("/spawn-worker"), "tasks page must wire dynamic specialist worker spawning");

    const tokPanelCode = fs.readFileSync(path.resolve("src/components/TokenUsagePanel.tsx"), "utf8");
    assert.ok(tokPanelCode.includes("/api/llm/usage/analytics"), "TokenUsagePanel must fetch /api/llm/usage/analytics");
    const overviewCode = fs.readFileSync(path.resolve("src/app/page.tsx"), "utf8");
    assert.ok(overviewCode.includes("TokenUsagePanel"), "Overview Dashboard must display TokenUsagePanel");
  });
});
