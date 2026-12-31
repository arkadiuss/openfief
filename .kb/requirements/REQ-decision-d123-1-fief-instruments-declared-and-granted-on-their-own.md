---
title: A connector receives the instruments fiefs may trade only if its manifest declares that part of the list and its grant approves it, apart from the market-data list itself.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-123#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A connector receives the instruments fiefs may trade only if its manifest declares that part of the list and its grant approves it, apart from the market-data list itself.
origin:
  kind: import
  ref: design-decisions:D-123#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-5927D58F7FD05C72
    claim_text: A connector receives the instruments fiefs may trade only if its manifest declares that part of the list and its grant approves it, apart from the market-data list itself
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 170
    subjects:
      - plugins.fief_instruments_declared_and_granted_on_their_own
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b8a768dc71114cb370685f976625dada536a1bc6c7b521109671626af5e1829c
logic_claims:
  - CLAIM-5927D58F7FD05C72
id: REQ-decision-d123-1-fief-instruments-declared-and-granted-on-their-own
type: req
---
A connector receives the instruments fiefs may trade only if its manifest declares that part of the list and its grant approves it, apart from the market-data list itself.

## Context

What fiefs may trade tells more than what is held, so it is a permission of its own (D-16). A later version that starts to ask for it waits for approval.

## Source

> The instruments fiefs may trade are a part of the list that the manifest declares and the grant approves on its own, and the install then says that the plugin will also learn what the owner's fiefs may trade.

docs/DESIGN.md, D-123.