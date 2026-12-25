---
title: Given a disputed close, when the owner acknowledges it days later, then it still suspends the fief or raises its peak
status: active
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T15:54:16.079Z'
id: SCEN-execution-drawdown-check
type: scenario
---
Given a fief with a limit of 20%, when a close leaves it 20% below its peak, then the check suspends it, releases its agent's waiting intents and sells nothing. Given a disputed close, when the owner acknowledges it days later, then a fall suspends the fief and a high raises its peak. Given many checks at once, when they run, then one suspends the fief and every one reports it. Given a core that dies after a suspension, when the next one checks the fief, then it is reported again. Given a whole holding sold the day after its highest close, when no later close comes for more than five trading days, then that high raises the peak and the fall since suspends the fief. Given a source that is down for longer than that while the fief holds the instrument, when it comes back and corrects its last close upwards, then the corrected close raises the peak. Given a newest close that is far too high, when its source corrects it with the next one, then the fief's peak is what it was. Given a sweep with no close from before it, when closes from after it come in, then each check reports the sweep, its day and that the limit is unwatched.

Amounts and instruments are synthetic.