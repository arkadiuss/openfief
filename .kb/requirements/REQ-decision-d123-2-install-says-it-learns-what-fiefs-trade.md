---
title: The install of a connector that asks for the instruments fiefs may trade must say that the plugin will also learn what the owner's fiefs may trade.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-123#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The install of a connector that asks for the instruments fiefs may trade must say that the plugin will also learn what the owner's fiefs may trade.
origin:
  kind: import
  ref: design-decisions:D-123#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-1343ADC05C002D63
    claim_text: The install of a connector that asks for the instruments fiefs may trade must say that the plugin will also learn what the owner's fiefs may trade
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 146
    subjects:
      - plugins.install_says_it_learns_what_fiefs_trade
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2bae2991254fdbfc6d73b27e6c0f065ae4062e3869d1e9c8a2f59502597bb1a3
logic_claims:
  - CLAIM-1343ADC05C002D63
id: REQ-decision-d123-2-install-says-it-learns-what-fiefs-trade
type: req
---
The install of a connector that asks for the instruments fiefs may trade must say that the plugin will also learn what the owner's fiefs may trade.

## Context

The owner approves it knowing what it tells the plugin. `REQ-plugins-install-shows-market-data-list` says the same of holdings and targets.

## Source

> The instruments fiefs may trade are a part of the list that the manifest declares and the grant approves on its own, and the install then says that the plugin will also learn what the owner's fiefs may trade.

docs/DESIGN.md, D-123.