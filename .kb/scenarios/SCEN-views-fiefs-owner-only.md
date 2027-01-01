---
title: Given a fief, when no browser's session asks for it, then nothing is read
status: active
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:59:19.565Z'
id: SCEN-views-fiefs-owner-only
type: scenario
---
Given a proposed fief in a running core, when a script token as session or caller, a wrong caller or nobody calls any method of the FiefService, then each is refused, and the owner's session is answered. Given a viewer's session or a demo session, then the proposed fief answers as one that doesn't exist. Given the read API, then none of its methods is about a fief.

Amounts and instruments are synthetic.