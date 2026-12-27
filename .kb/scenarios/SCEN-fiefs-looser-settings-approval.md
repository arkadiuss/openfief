---
title: Given a change that widens the drawdown limit and lowers the ceiling, when the owner approves it, then both are changed by the one approval
status: active
origin:
  kind: agent
  ref: Author decisions D-244 and D-265 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T09:27:02.973Z'
id: SCEN-fiefs-looser-settings-approval
type: scenario
---
Given an active fief whose gains compound, when the owner asks for a wider drawdown limit and a lower ceiling, then one request names all settings as they are and as they become, and its approval changes both. Given settings that only tighten, then no request is made. Given gains that raise the lease above the new ceiling before the approval, then nothing is changed. Given a narrower limit that the fief is past by then, then the approval suspends it.

Amounts and instruments are synthetic.