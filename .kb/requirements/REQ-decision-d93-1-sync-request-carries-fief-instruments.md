---
title: Each sync request to a market-data connector must carry the instruments the owner holds, the model portfolio's targets and, where its grant names them, the instruments fiefs may trade.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-93#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: Each sync request to a market-data connector must carry the instruments the owner holds, the model portfolio's targets and, where its grant names them, the instruments fiefs may trade.
origin:
  kind: import
  ref: design-decisions:D-93#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-6754FFFF956C5AD2
    claim_text: Each sync request to a market-data connector must carry the instruments the owner holds, the model portfolio's targets and, where its grant names them, the instruments fiefs may trade
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 183
    subjects:
      - ingest.sync_request_carries_fief_instruments
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 592370053578ed4fb64e02910be1dfc161020e3891c43cc83ac54769e593380b
logic_claims:
  - CLAIM-6754FFFF956C5AD2
id: REQ-decision-d93-1-sync-request-carries-fief-instruments
type: req
---
Each sync request to a market-data connector must carry the instruments the owner holds, the model portfolio's targets and, where its grant names them, the instruments fiefs may trade.

## Context

A fief's rules need a price before its first order, and nobody holds the instrument yet. Without the grant a connector is told nothing of the fiefs.

## Why this changed

The author extended D-93 after the earlier requirement was imported, so that requirement lacks a part of what the decision now says and the code does.

## Source

> Each sync request to a market-data connector carries the instruments the owner holds, the model portfolio's targets and, where its grant names them (D-123), the instruments fiefs may trade, so a newly bought instrument is priced without configuration and a fief's rules have a price before its first order.

docs/DESIGN.md, D-93.