---
title: Only the agent install the owner approved acts on a fief
status: open
firmness: exploratory
tags:
  - identity
  - agents
  - decision:D-261
semantic_text: The core must give a fief to its agent only while the installed plugin is the one the owner last approved the fief with.
rationale: The time of an install and that of an approval came from two clocks, and a restored cluster has a new resource with an older approval.
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T22:58:07.709Z'
semantic_inventory:
  - claim_key: CLAIM-E1E1D3CC3216C188
    claim_text: The core must give a fief to its agent only while the installed plugin is the one the owner last approved the fief with
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 119
    subjects:
      - identity.fief_agent_install
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 57a60af45933cdab81a926f0da4764adcb6a3170ab5f6552f9e253cbf1f635fe
logic_claims:
  - CLAIM-E1E1D3CC3216C188
id: REQ-identity-fief-leased-to-install
type: req
---
The core must give a fief to its agent only while the installed plugin is the one the owner last approved the fief with.

## Context

The time of an install and that of an approval came from two clocks, and a restored cluster has a new resource with an older approval.

## Source

The security review's finding R-6, relayed by the coordinator session, 2026-12-25: a plugin's install time and an approval's come from two clocks; keep the plugin's UID with the approval; and its finding A-3: approve no fief whose agent isn't installed.