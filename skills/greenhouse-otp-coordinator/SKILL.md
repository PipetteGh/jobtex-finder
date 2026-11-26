---
name: greenhouse-otp-coordinator
description: Manages Greenhouse Job Board discovery, React-Select/privacy form completion, and a strictly serialized 1-at-a-time Email OTP queue so multiple workers never send conflicting verification codes simultaneously.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: greenhouse-otp
---

# Greenhouse Integration & Serialized Email OTP Coordinator

## Greenhouse API & ATS Behavior
1. **Public Job Board API**: Greenhouse boards expose structured JSON listings at `https://boards-api.greenhouse.io/v1/boards/{board_token}/jobs?content=true` (used by Cloudflare, Datadog, Stripe, GitLab, Coinbase, etc.).
2. **Application Form Controls**:
   - Contact & Identity inputs (`#first_name`, `#last_name`, `#preferred_name`, `#email`, `#phone`, `#country`).
   - React-Select / ARIA comboboxes (`role="combobox"`) for `Country*`, `Location (City)*`, and custom screening questions (`question_*`).
   - Hidden `<input type="file">` for Resume/CV plus `"Enter manually"` Cover Letter textarea.
   - Styled privacy policy acknowledgement checkbox (`Acknowledge/Confirm`) and bottom-of-page `Submit application` button (distinct from the top-of-page `Apply` jump button).
3. **Human Email Security Code (8-Character OTP)**:
   - After valid submission, Greenhouse displays `"A verification code was sent to <email>. To submit your application, enter the 8-character code to confirm you're a human."` with 8 single-character input boxes (`input[id*="security-input"]` / `input[maxlength="1"]`).

## Strictly Serialized Single-Active-OTP Protocol (Zero Conflicts!)
To prevent concurrent workers from triggering 2–4 overlapping OTP emails where the user cannot tell which code belongs to which job:
1. **Single-Slot Lock**: Before submitting any Greenhouse / OTP-gated application, Jobtex checks if another `request_type = 'email_otp'` approval is already `pending`.
2. **Automatic Queuing**: If an Email OTP is already active, other Greenhouse applications wait cleanly in `ready_for_review` (`Queued behind active Email OTP`) without sending any premature email!
3. **Timestamped Prompt + Live Kept-Alive Page**: The single active OTP approval is pinned to the top of `/approvals` with the exact Job Title, Employer, and exact time the code was sent — keeping the Playwright page open for 15 minutes.
4. **Auto-Advance on Verification**: The moment the user enters their 8-character email code and clicks **Verify & Submit OTP**, Jobtex submits the code, confirms the application receipt, marks it `submitted`, and automatically dispatches the next queued Greenhouse job one by one!
