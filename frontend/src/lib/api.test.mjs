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
});
