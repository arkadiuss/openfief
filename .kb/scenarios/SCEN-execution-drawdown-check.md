---
title: Given a disputed close, when the owner acknowledges it days later, then it still suspends the fief or raises its peak
status: active
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T13:15:59.339Z'
id: SCEN-execution-drawdown-check
type: scenario
---
Given a fief with a limit of 20%, when a close leaves it 20% below its peak, then the check suspends it, releases its agent's waiting intents and sells nothing. Given a disputed close, when the owner acknowledges it days later, then a fall suspends the fief and a high raises its peak. Given many checks at once, when they run, then one suspends the fief. Given a newest close that is far too high, when its source corrects it with the next one, then the fief's peak is what it was.

Amounts and instruments are synthetic.