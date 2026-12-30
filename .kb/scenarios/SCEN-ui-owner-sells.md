---
title: Given a suspended fief with holdings, when the owner signs their sale, then the page says what came of it
status: active
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-30T13:33:08.643Z'
id: SCEN-ui-owner-sells
type: scenario
---
Given a suspended fief that holds one instrument with a latest price of 9.50 and one without a price, when the owner opens its sale, gives the second a price and signs with their passkey, then the page says how many sales are ordered and shows what there still is to sell at the same percentage.