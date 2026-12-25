---
title: Given a fief with 10 units and cash, when one close can't be used, then its value is unknown and says why
status: active
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T01:45:40.516Z'
id: SCEN-fiefs-value
type: scenario
---
Given a fief with 1,000 PLN and 10 units, when their close is 90.50 PLN, then it is worth 1,905 PLN. Given a close six trading days old, disputed, in euros or of another listing, when the fief is valued, then the value is unknown for that reason. Given the last session's close isn't in, when the day is valued, then it waits, while the value now is known.

Amounts and instruments are synthetic.