---
title: The owner signs out and takes the approvals back
status: active
origin:
  kind: agent
  ref: Coordinator session's brief on what a kill and a sign-out end, 2026-12-25
  recorded_at: '2026-12-26T01:17:04.842Z'
id: SCEN-identity-approvals-taken-back
type: scenario
---
Given an approved fief that isn't active, an order not yet sent and open requests, when the owner signs out everywhere and takes the approvals back, then the fief is proposed again, the order is never sent and no request can be approved; and when they sign out without that choice, then all of it stands.