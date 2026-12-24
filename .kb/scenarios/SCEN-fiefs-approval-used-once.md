---
title: Given an approval that was used and a change that undid it, when the approval is used again, then nothing changes
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:27.722Z'
id: SCEN-fiefs-approval-used-once
type: scenario
---
Given an approval of a fief, a lease, a mode, settings or a reactivation, when its change was undone and it is sent again, then it succeeds and nothing changes; when it is used for another change or another fief, then it is refused; given an approval a kill or a removed passkey voided, when it is used again, then the fief stays proposed; and given two intents approved at the same moment on one approval, then one is routed.

Amounts and instruments are synthetic.