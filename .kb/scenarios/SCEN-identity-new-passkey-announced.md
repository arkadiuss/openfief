---
title: A new owner passkey raises an attention item until the owner settles it
status: active
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:25.001Z'
id: SCEN-identity-new-passkey-announced
type: scenario
---
Given an owner with a passkey, when another is added, in a session, by a link or from the command line, then an item names it, its host, when and how it was added. When a session of the new passkey acknowledges or resolves it, then the core refuses; a session of an older passkey may. A viewer, a script token and the demo don't read it.