---
title: An upgrade that asks for what fiefs may trade waits
status: active
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:29:06.597Z'
id: SCEN-plugins-fief-instruments-permission
type: scenario
---
Given a running market-data connector whose grant doesn't approve fiefInstruments,

When it is upgraded to a version whose manifest declares it,

Then the upgrade waits with fiefInstruments alone pending, and the version before runs on without being told anything about fiefs; once the grant approves it, the new version runs and is told.