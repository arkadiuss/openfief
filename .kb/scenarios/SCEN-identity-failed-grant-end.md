---
title: A sleeve made under a deleted one's name inherits no grant
status: active
origin:
  kind: agent
  ref: The security review's findings I-1 to I-4, 2026-12-25
  recorded_at: '2026-12-25T05:10:20.750Z'
id: SCEN-identity-failed-grant-end
type: scenario
---
Given a sleeve, an account or a view plugin that was deleted while SpiceDB or the table failed, when another gets the same name, also before SpiceDB answers again, then no grant of the first is in force; one that the table couldn't end is ended before SpiceDB is repaired, and no relationship of it is written again. Given a SpiceDB that came back without its schema, when the core sweeps, then the reconcile still runs and writes the schema.