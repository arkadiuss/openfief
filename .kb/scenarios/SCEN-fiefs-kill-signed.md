---
title: Given a kill without a signature, when each function that kills is asked for it, then nothing is recorded or stopped
status: active
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:11.827Z'
id: SCEN-fiefs-kill-signed
type: scenario
---
Given an active fief with an order open at the broker, when each function that kills is given a kill without a signature or with a part of it missing, then it is refused, no kill stands and the order stays open. Given a signed kill, when it is recorded twice, then one kill stands, whose stored signature verifies again and can't be changed. Given a kill cut short, when the core goes on with it, then it is finished without a signature. Given every kill of the test, then the log has no part of a signature.

Amounts and instruments are synthetic.