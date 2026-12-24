---
title: Given a policy with a price band, when it decides on an intent, then the decision has the price the band used, what it was and how old
status: active
origin:
  kind: agent
  ref: Proposal P-71 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:37:51.897Z'
id: SCEN-execution-band-quote-recorded
type: scenario
---
Given a policy with a price band, when it allows or denies an intent from a quote of the open session, from the last close, or from the last close during a session with no quote, then the decision has that quote with its price, what it is and its age in trading days, also when it denies because the price is six trading days old, and in a decision at the owner's approval as in one when the intent is sent; when there is no quote, or the policy has no price band, then the decision has none.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.