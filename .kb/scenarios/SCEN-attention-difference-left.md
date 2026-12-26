---
title: Given a confirmed difference in an account, when nobody compares the account any more, then the owner can resolve it
status: active
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-260, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief and the findings of the reviews of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T09:18:07.000Z'
id: SCEN-attention-difference-left
type: scenario
---
Given a confirmed difference whose account has lost its last active fief and its trading connection, when the checks run, then its item says that nobody compares the account and is the owner's to resolve.