---
title: Given a fief that holds 10 units, when 4 are sold directly, then the run that hears of it suspends the fief
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:57.930Z'
id: SCEN-execution-direct-trades
type: scenario
---
Given a fief that holds 10 units, when the broker reports a sale of 4 of them that carries no reference, then the trade is booked on the account outside any fief and announced once, the fief is suspended in the same run and nothing more of its is sent, and a fief that holds none goes on; when the trade leaves every fief whole, then nobody is suspended; when the report lacks its time, its instrument or its side, or has the execution ID of another order, then it is kept and announced and nothing is booked.