---
title: Page tests of the owner's fiefs in the built-in UI
status: active
sourceFile: internal/views/ui/fiefs_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-26T05:25:22.208Z'
id: TEST-ui-fiefs
type: test
---
Renders the list and the pages of six made-up fiefs, one per state, one unreadable and one in manual mode, for the owner and for others, with parts that fail, and checks a word for every value of the contract.