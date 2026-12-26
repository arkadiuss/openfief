---
title: Browser checks of the owner's fiefs without JavaScript
status: active
sourceFile: scripts/ui-browser.mjs
verification_scope: end_to_end
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-26T05:25:23.979Z'
id: TEST-ui-fiefs-browser
type: test
---
Opens the list and a suspended fief in Chromium with scripts off, at 360 and 1280 px in both themes, measures the meters, reads what waits for the owner on two fiefs, and tries the pages as a viewer.