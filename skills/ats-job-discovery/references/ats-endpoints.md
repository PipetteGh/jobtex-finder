# Public ATS & Job Board Endpoint Reference

## Built-In Live JSON Adapters
| Adapter Key | Endpoint Pattern | Politeness Profile |
| --- | --- | --- |
| `arbeitnow` | `https://www.arbeitnow.com/api/job-board-api` | `balanced` |
| `remotive` | `https://remotive.com/api/remote-jobs?search={q}&limit={n}` | `balanced` |
| `remoteok` | `https://remoteok.com/api` | `quiet` / `balanced` |
| `greenhouse` | `https://boards-api.greenhouse.io/v1/boards/{slug}/jobs?content=true` | `balanced` |
| `lever` | `https://api.lever.co/v0/postings/{slug}?mode=json` | `balanced` |
| `smartrecruiters` | `https://api.smartrecruiters.com/v1/companies/{company}/postings?q={q}` | `balanced` |

## Mode A Custom Career Page Discovery
When targeting arbitrary employer career sites (e.g. `stellenanzeigen.de`, Personio, Workday, Ashby, company `/careers` pages):
1. Check `EgressGuard` allowlist first.
2. Prefer Playwright rendered DOM extraction for client-side SPA career boards.
3. Fallback cleanly to `application/ld+json` Schema.org `JobPosting` structured metadata parsing.
4. Respect HTTP `429` / `503` `Retry-After` via `egress.Governor`.
