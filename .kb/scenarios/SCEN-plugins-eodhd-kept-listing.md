---
title: A small EODHD plan prices an instrument with one request
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:09:55.774Z'
id: SCEN-plugins-eodhd-kept-listing
type: scenario
---
Given an instrument whose listing eodhd found yesterday,

When a sync runs,

Then it asks for the closes alone. Once the listing was found more than thirty days ago, EODHD doesn't know its ticker, or the config names another exchange, the sync looks for it again.