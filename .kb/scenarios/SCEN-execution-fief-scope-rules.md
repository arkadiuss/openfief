---
title: Given an active fief, when its rule set is tightened below an intent's notional, then the next such intent is rejected by that rule under the new version
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T15:46:17.720Z'
id: SCEN-execution-fief-scope-rules
type: scenario
---
Given an intent every rule allows, when one parameter of the rule set is set just past it, then that parameter's rule denies it. Given an active fief, when its rule set is tightened and loosened, then each intent is judged by the one that holds and its stored decision names it. Given a rule set at its expiry, when an intent is submitted or one that waited is routed, then neither goes out. Given a fief whose rule set is missing, or whose row can't be read or is in another currency, when an intent is submitted, then it is refused and nothing is stored.

Amounts and instruments are synthetic.