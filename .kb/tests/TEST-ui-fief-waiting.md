---
title: Page tests of what waits on a fief and of its value in words
status: active
sourceFile: internal/views/ui/fiefwaiting_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T15:46:22.111Z'
id: TEST-ui-fief-waiting
type: test
---
Renders the pages of made-up fiefs with each thing that waits, with each of them alone, with parts that fail and with values of each kind, and checks that every reason of the contract has its own words. Sets every field of the core's answer in turn, an unknown one included, and gives every state of a readable and an unreadable fief. Gives a fief no value for every reason there is. Gives a fief a field that the UI doesn't know.