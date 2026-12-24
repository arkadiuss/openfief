---
title: Given a 5,000 PLN fief, when 50 intents worth more than its lease are submitted at once, then those accepted fit in the lease
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:45.702Z'
id: SCEN-fiefs-reservation-atomic
type: scenario
---
Given a fief with a 5,000 PLN lease, when 50 intents whose total is far above it are submitted at once, over ten fiefs, then what the accepted ones take is never more than the lease, none that would still fit is refused, and the fief's stored total is the accepted intents' own; and given 10 units held, when 20 sales of 3 are submitted at once, then three are accepted.

Amounts and instruments are synthetic.