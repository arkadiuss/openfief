---
title: Given a suspended fief with the owner's sale open, when the owner revokes it, then the sale goes on
status: active
origin:
  kind: agent
  ref: Author decisions D-239 and D-271 in section 4 of docs/DESIGN.md, with the sentences the author approved for the page that revokes as the coordinator session relayed them, 2026-12-31
  recorded_at: '2026-12-31T11:48:00.257Z'
id: SCEN-ui-revoke-owners-sale
type: scenario
---
Given a suspended fief whose holdings the owner has ordered sold, when the owner opens the page that revokes it, then the page says that this sale goes on; and when the owner revokes the fief, then the sale stays open at the broker and the owner can still cancel it on the fief's page.