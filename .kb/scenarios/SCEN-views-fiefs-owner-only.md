---
title: Given a fief, when anyone but the owner asks for it, then they are refused and nothing is read
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:24.459Z'
id: SCEN-views-fiefs-owner-only
type: scenario
---
Given a proposed fief in a running core, when a viewer's session, a demo session, a script token as session or caller, a wrong caller or nobody calls any method of the FiefService, then each is refused, and the owner's session is answered. Given the read API, then none of its methods is about a fief. Given someone else in the built-in UI, then the pages answer 403 and the core is never asked.

Amounts and instruments are synthetic.