---
title: Given terms that a rule refuses, when the owner proposes a fief, then neither the fief nor a request is kept
status: active
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:55:13.776Z'
id: SCEN-fiefs-proposed-with-request
type: scenario
---
Given terms that fit, when the owner proposes a fief twice with the same ID, then there is one fief and one request. Given terms that a rule refuses, then there is neither.

Amounts and instruments are synthetic.