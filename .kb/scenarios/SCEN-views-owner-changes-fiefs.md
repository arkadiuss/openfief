---
title: Given an active fief, when the owner sends a lower mode and a higher lease, then the mode holds at once and the lease waits for an approval
status: active
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:55:00.226Z'
id: SCEN-views-owner-changes-fiefs
type: scenario
---
Given an active fief, when the owner lowers its mode or tightens its rules or settings, then the change holds at once and its entry names the owner's session. Given the same fief, when the owner asks for more, then only a request is made. Given a suspended fief, when the owner sends something looser, then it is refused. Given a viewer or no session, then every call is refused.

Amounts and instruments are synthetic.