---
title: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:35.471Z'
semantic_text: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash; an approval or a raise compares the leases and the cash of one moment.
rationale: The active leases of a sleeve never exceed its cash (D-238), a top-up takes money from it, and a gain compounded between two reads would let one pass.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7d3fb26972feebb348d96c902e507b65227553f8e2095936a61904bd5a218c07
semantic_inventory:
  - claim_key: CLAIM-C9758620AF9AC883
    claim_text: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash
    role: descriptive
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - fiefs.sleeve_cash
  - claim_key: CLAIM-502AC11E4B7CE4D7
    claim_text: an approval or a raise compares the leases and the cash of one moment
    role: descriptive
    status: missing
    span:
      start: 144
      end: 213
    subjects:
      - fiefs.sleeve_cash
logic_claims:
  - CLAIM-C9758620AF9AC883
  - CLAIM-502AC11E4B7CE4D7
id: REQ-fiefs-sleeve-cash
type: req
---
A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash; an approval or a raise compares the leases and the cash of one moment.

## Context

The active leases of a sleeve never exceed its cash (D-238), a top-up takes money from it, and a gain compounded between two reads would let one pass. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.