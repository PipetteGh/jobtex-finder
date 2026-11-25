# Browser Session Isolation & Lifecycle Reference

## Isolation Boundaries
Each Jobtex-Finder browser session runs inside its own Playwright `BrowserContext` with isolated:
- HTTP cookies & session tokens
- `localStorage` and `sessionStorage`
- Cache and open page tabs
- SSRF egress route interceptor (`browser-service/src/egressGuard.ts`)

## Lifecycle Best Practices
1. **Named Portal Profiles**: Label sessions semantically by portal domain (e.g. `stepstone-de`, `greenhouse-eu`, `mock-employer-lab`).
2. **Never Share Unrelated Contexts**: Do not reuse an employer session across two different candidate profiles.
3. **Graceful Teardown**: Close pages and browser contexts inside `try / finally` blocks so errors or timeouts never leave orphaned Chromium processes running.
4. **Human-in-the-Loop Challenge Pause**: When an auth wall, MFA prompt, or CAPTCHA renders, stop automation immediately, snapshot the page, and surface the pending approval to the operator.
