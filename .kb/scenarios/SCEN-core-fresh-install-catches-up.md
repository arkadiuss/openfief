---
title: A fresh install values an older EDO lot after one due sync
status: active
origin:
  kind: agent
  ref: The author's report of 2026-12-29 on the first real deployment
  recorded_at: '2026-12-29T22:27:06.000Z'
id: SCEN-core-fresh-install-catches-up
type: scenario
---
Given a fresh install with an EDO0932 lot bought on 2022-09-01 and a newer lot, when the pl-treasury-bonds instance is due once, then its account is valued through today and the Inbox said in one item, which clears by itself, that market data is still loading.