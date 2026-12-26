---
title: Given trading is off, when an approval is seven days old, then the core closes the fief
status: active
origin:
  kind: agent
  ref: Author decisions D-212 and D-239 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on approvals that lapse while trading is off, 2026-12-26
  recorded_at: '2026-12-26T15:06:00.000Z'
id: SCEN-core-approval-lapses-untraded
type: scenario
---
Given trading is off, when an approved fief's seven days are over, then the core closes it within a minute or two and its lease goes back to the sleeve. Given one whose stored records make no sense, then the others are closed all the same and the owner is told that its lease is still taken.