---
title: Given a fief whose records can't be read, when the owner is told of agents nobody woke, then it is one of them and hides no other
status: active
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-260, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief and the findings of the reviews of agent trading's attention items, 2026-12-25
  recorded_at: '2026-12-25T09:18:07.000Z'
id: SCEN-attention-unreadable-fief
type: scenario
---
Given a fief that can't be read beside one whose planned wake is late, then both have an item. Given a wake that a deploy stopped before its agent was awake, or a schedule changed before the next try, then the planned wake still counts as late. Given a planned time the calendar has no close at any more, then nothing is late.