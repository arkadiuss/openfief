---
title: Settings' Audit log page shows the audit chain's head to the owner
status: active
sourceFile: internal/views/ui/audit_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:45:31.351Z'
id: TEST-ui-audit-head
type: test
---
Through the UI's handler and a fake core: the Audit head card holds the number and hash of the whole log's newest entry in the form core audit verify takes, on a filtered page too; no card without a head or while the core can't be read. task ui:browser checks the card in Chromium at phone and desktop width.