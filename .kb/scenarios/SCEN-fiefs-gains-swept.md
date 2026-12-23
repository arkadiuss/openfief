---
title: Given a fief that sold its holdings at a gain or a loss, then proceeds return only up to the lease
status: active
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:29.579Z'
id: SCEN-fiefs-gains-swept
type: scenario
---
Given a fief with a 5,000 PLN lease that bought holdings for 1,000 PLN, when it sells them for 1,500 PLN, then 500 PLN is swept to the offensive sleeve and 5,000 PLN is available; when it sells them for 700 PLN instead, then 300 PLN of losses leave 4,700 PLN available until a later gain or a top-up wins them back.

The figures are synthetic; the gain is measured against the lots' cost, never against market value.