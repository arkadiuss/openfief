---
title: Given an approval that was used and a change that undid it, when the approval is used again, then nothing changes and the caller is told that it no longer holds
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:13.828Z'
id: SCEN-fiefs-approval-used-once
type: scenario
---
Given an approval of a fief, a lease, a mode, settings or a reactivation, when it is sent again, then it succeeds and nothing changes, and when its change was undone first, it fails as spent and nothing changes; when it is used for another change or another fief, then it is refused; given an approval a kill or a removed passkey voided, when it is used again, also after the fief was approved on another one, then it fails as spent and the fief stays as it is; given the clear of a kill, when it is sent again while a later kill stands, then it fails as spent; and given two intents approved at the same moment on one approval, then one is routed.

Amounts and instruments are synthetic.