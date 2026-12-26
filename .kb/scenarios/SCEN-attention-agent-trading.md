---
title: Given a fief that trades, when something of it stops or somebody trades past it, then the next sweep tells the owner once, until the cause is gone
status: active
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T20:03:50.397Z'
id: SCEN-attention-agent-trading
type: scenario
---
Given a direct trade, when the checks run, then one item names the broker's order and stays until the owner resolves it. Given units that left the account, when a comparison confirms it, then the units and the suspended fief have an item each, and both clear once the units are back and the fief is approved again. Given two orders the broker forgot, then each has an item until the owner settles them. Given a broker that can't be reached, then nothing is said until the last comparison is too old, and then once. Given two kills of one agent, then one item stands and the fief has its own only once the kill is cleared. Given a fill that is kept, then its item clears with the owner's answer.