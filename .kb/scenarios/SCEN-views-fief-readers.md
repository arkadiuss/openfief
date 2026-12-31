---
title: Given a viewer with an account's grant, when they open the fiefs, then they get those in that account without the thesis
status: active
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:56.659Z'
id: SCEN-views-fief-readers
type: scenario
---
Given a fief in an account that a viewer may view, when they list the fiefs, then they get that one, without its thesis. Given the thesis grant too, then they get its latest text. Given a fief in another account, or one only proposed, then every call answers as for a fief that doesn't exist. Given a grant that ended, then the next call answers so too. Given an authorizer that doesn't answer, then no call gives a fief.

Amounts and instruments are synthetic.