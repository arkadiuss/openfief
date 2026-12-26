---
title: Another plugin under the same name
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25
  recorded_at: '2026-12-25T22:08:38.512Z'
id: SCEN-ingest-watermark-owner
type: scenario
---
Given an instance whose watermark names what fiefs may trade,

When its grant no longer approves that, or an image from another repository or signer runs under its name,

Then the next sync gets an empty watermark, and the database keeps nothing of the old one. An updated image from the same two keeps it.