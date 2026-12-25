---
title: Given an active and a suspended fief with a rule set, when one parameter is loosened while another is tightened, then the active one needs an approval and the suspended one refuses
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-243, D-244, D-265, D-270, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:45:59.261Z'
id: SCEN-fiefs-rule-set
type: scenario
---
Given a rule set, when each parameter is changed one way and back, then one way is said to loosen it and the other to tighten it. Given a specification with a parameter left out, out of range, listed twice or in another currency than the lease, when a rule set is made of it, then it is refused. Given the same parameters in another order or time zone, when both rule sets are written as text, then the texts are equal. Given an active fief, when its rule set is loosened without an approval, then it is refused, and with one it is taken; given a suspended fief, then loosening is refused with an approval too and tightening is taken.

Amounts and instruments are synthetic.