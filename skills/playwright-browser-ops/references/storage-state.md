# Browser Storage State & Cookie Security Reference

## Encrypted Storage State Schema
Playwright captures authenticated sessions as JSON containing `cookies` and per-origin `localStorage`:

```json
{
  "cookies": [
    {
      "name": "session_token",
      "value": "<redacted>",
      "domain": "jobs.example.com",
      "path": "/",
      "httpOnly": true,
      "secure": true,
      "sameSite": "Lax"
    }
  ],
  "origins": [
    {
      "origin": "https://jobs.example.com",
      "localStorage": [{ "name": "locale", "value": "en-GB" }]
    }
  ]
}
```

## Mandatory Security Rules
- **Encrypt at Rest**: Seal captured `storageState` JSON with AES-256-GCM (`browser_sessions.storage_state_enc`) before writing to PostgreSQL.
- **Never Commit or Log Cookies**: Redact session tokens from `browser_actions`, `worker_traces`, and backend logs.
- **Session Expiry Handling**: If a restored session redirects to `/login`, mark the session `expired`, transition the application to `pending_approval`, and prompt the operator to refresh login.
