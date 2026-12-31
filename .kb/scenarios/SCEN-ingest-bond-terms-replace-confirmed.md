---
title: Given terms the owner entered, when they add a lot of that series without terms, then nothing changes until they confirm it
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:37:05.118Z'
id: SCEN-ingest-bond-terms-replace-confirmed
type: scenario
---
Given a margin of 2% the owner entered and a published one of 1%, when a lot of the series comes without terms, then it is refused with both margins. When the owner confirms, then the lot is booked and the published terms hold. Given equal terms, then it passes.

Amounts and instruments are synthetic.