---
title: The owner's approvals in Chromium
status: active
sourceFile: scripts/ui-browser.mjs
verification_scope: end_to_end
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:02.064Z'
id: TEST-ui-approvals-browser
type: test
---
At 360 px with a virtual authenticator: opening a request decides nothing, a page with another digest is refused before the prompt, one prompt approves, the approval is taken back, a request the UI can't read can only be denied, and a core that asks for none shows no link.