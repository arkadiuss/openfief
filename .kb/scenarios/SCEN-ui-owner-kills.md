---
title: Given an active fief, when the owner signs a kill of its agent, then the page of the kill says what came of it
status: active
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T22:22:10.341Z'
id: SCEN-ui-owner-kills
type: scenario
---
Given an active fief, when the owner follows its link to kill its agent, then the page names the agent, its fiefs and their open orders, and nothing is stopped yet. Given the passkey's signature, then the kill runs and its page says whether it is finished. Given a kill the core couldn't record, then the page says that it doesn't stand and offers another one. Given an answer that got lost, then the page says that nobody knows. Given no passkey for the address, then there is no button and the page leads to the switch in Settings. Given a viewer's session, then every page is refused.

Amounts and instruments are synthetic.