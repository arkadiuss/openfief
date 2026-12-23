---
title: Given a fief that sold its holdings at a gain or a loss, then the proceeds fill its shortfall first and what passes the lease is swept
status: active
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:12.971Z'
id: SCEN-fiefs-gains-swept
type: scenario
---
Given a fief with a 5,000 PLN lease that bought holdings for 1,000 PLN, when it sells them for 1,500 PLN, then 500 PLN is swept to the offensive sleeve and 5,000 PLN is available; when it sells them for 700 PLN instead, then a 300 PLN shortfall leaves 4,700 PLN available until a later gain or a top-up fills it; fees and losses are one shortfall, which one gain fills before anything is swept; and a top-up of 500 PLN against a 300 PLN shortfall fills it, returns 200 PLN to the sleeve and leaves the lease at 5,000 PLN.

Amounts and instruments are synthetic. It assumes the proposals in docs/proposals/control-plane.md as the design session answered them, which the author has not decided.