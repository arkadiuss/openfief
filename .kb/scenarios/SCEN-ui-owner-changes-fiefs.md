---
title: Given the page that changes a fief, when the owner sends a wrong amount and a wrong date, then both are named and what was typed stays
status: active
origin:
  kind: agent
  ref: Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T13:58:55.576Z'
id: SCEN-ui-owner-changes-fiefs
type: scenario
---
Given an active fief, when the owner sends a narrower limit, then it holds at once, and when they send a wider one, then the page leads to the request to approve. Given several wrong fields, then all are named and the values stay. Given a call that gets no answer, then the fief's page says that nobody can say yet whether the change holds. Given a fief that holds something, then ending it asks for the passkey.

Amounts and instruments are synthetic.