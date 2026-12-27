---
title: The scripted agent's intents follow from what it is told alone
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-263
  - decision:D-300
semantic_text: 'Each script of the scripted agent is a pure function of what the agent is told in a wake: trade sends the same intents under the same IDs for the same day, holdings, open intents and closes; burst sends 50 buys that each fit the fief alone and are together worth at least two and a half leases; refusals sends, for each rule its fief can show, an intent that this rule alone denies; and resting keeps one buy inside the price band open.'
rationale: 'M1''s criteria are shown with an agent whose every intent is known beforehand, and the demo''s live agent goes on from its seeded history. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:21:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-A818F30188F695DF
    claim_text: 'Each script of the scripted agent is a pure function of what the agent is told in a wake: trade sends the same intents under the same IDs for the same day, holdings, open intents and closes'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 189
    subjects:
      - plugins.agent_scripted_scripts
  - claim_key: CLAIM-A402180284CD5F30
    claim_text: burst sends 50 buys that each fit the fief alone and are together worth at least two and a half leases
    role: descriptive
    status: missing
    span:
      start: 191
      end: 293
    subjects:
      - plugins.agent_scripted_scripts
  - claim_key: CLAIM-475FCE8940E9AF32
    claim_text: refusals sends, for each rule its fief can show, an intent that this rule alone denies
    role: descriptive
    status: missing
    span:
      start: 295
      end: 381
    subjects:
      - plugins.agent_scripted_scripts
  - claim_key: CLAIM-ED83BBFDA7802BF4
    claim_text: and resting keeps one buy inside the price band open
    role: descriptive
    status: missing
    span:
      start: 383
      end: 435
    subjects:
      - plugins.agent_scripted_scripts
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eb4e3b7557071067429f1e080506638e6410d328b4855a9ec72e91ee029ba74a
logic_claims:
  - CLAIM-A818F30188F695DF
  - CLAIM-A402180284CD5F30
  - CLAIM-475FCE8940E9AF32
  - CLAIM-ED83BBFDA7802BF4
id: REQ-plugins-agent-scripted-scripts
type: req
---
Each script of the scripted agent is a pure function of what the agent is told in a wake: trade sends the same intents under the same IDs for the same day, holdings, open intents and closes; burst sends 50 buys that each fit the fief alone and are together worth at least two and a half leases; refusals sends, for each rule its fief can show, an intent that this rule alone denies; and resting keeps one buy inside the price band open.

## Context

M1's criteria are shown with an agent whose every intent is known beforehand, and the demo's live agent goes on from its seeded history. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26.