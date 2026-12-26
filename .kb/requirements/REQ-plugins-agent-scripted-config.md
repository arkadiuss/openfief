---
title: An instance's config picks one of the scripted agent's fixed scripts
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-48
  - decision:D-233
  - decision:D-240
semantic_text: The scripted agent's manifest asks for the agent capability and nothing else, and its config names one of the scripts trade, burst, refusals and resting; with any other the agent doesn't start.
rationale: 'One image serves the criteria and the demo, under several names, and what it does can''t be written into its config. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:21:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-F27190364450022D
    claim_text: The scripted agent's manifest asks for the agent capability and nothing else, and its config names one of the scripts trade, burst, refusals and resting
    role: descriptive
    status: missing
    span:
      start: 0
      end: 152
    subjects:
      - plugins.agent_scripted_config
  - claim_key: CLAIM-BCEF18B41AF090A7
    claim_text: with any other the agent doesn't start
    role: descriptive
    status: missing
    span:
      start: 154
      end: 192
    subjects:
      - plugins.agent_scripted_config
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f20d9458ab9c0b0088ba761e06b36668c79b3209eeebcac7679eac9467b013c2
logic_claims:
  - CLAIM-F27190364450022D
  - CLAIM-BCEF18B41AF090A7
id: REQ-plugins-agent-scripted-config
type: req
---
The scripted agent's manifest asks for the agent capability and nothing else, and its config names one of the scripts trade, burst, refusals and resting; with any other the agent doesn't start.

## Context

One image serves the criteria and the demo, under several names, and what it does can't be written into its config. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26.