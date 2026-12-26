---
title: The owner uninstalls a connector whose sync keeps failing
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T13:07:43.409Z'
id: SCEN-attention-uninstalled-syncs
type: scenario
---
Given two connector instances whose syncs keep failing and miss prices, and one of them is uninstalled,

When the core sweeps its attention checks,

Then only the installed one is found, and while the installed plugins aren't known neither check finds or clears anything.