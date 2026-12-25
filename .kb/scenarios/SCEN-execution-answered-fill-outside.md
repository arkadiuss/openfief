---
title: Given a kept fill that may be of two fiefs, when it is neither's, then it is booked once on its account
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:06.138Z'
id: SCEN-execution-answered-fill-outside
type: scenario
---
Given a fill of one fief's order reported for another's intent, when the owner says of one that it isn't its, then nothing is booked; when they say it of the other too, then it is booked on the account it names, outside any fief, once, though both answers come together; and one without a time, an instrument or a side, or under an execution ID that is booked, is booked nowhere.