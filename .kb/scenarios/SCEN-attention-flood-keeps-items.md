---
title: Given more direct trades of an account's day than have items, when others come or fill, then those with an item keep it and the shared one is told of in steps
status: active
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-260, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief and the findings of the reviews of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T09:18:07.000Z'
id: SCEN-attention-flood-keeps-items
type: scenario
---
Given ten orders of a day with an item each and more beside them, when an earlier order arrives, then no order loses its item. Given an order among the others that fills first, then the shared item opens again. Given more of them, then it opens again only when a step of ten, a hundred and so on is reached, and never because there are fewer.