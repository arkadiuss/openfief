---
title: Nothing a fief asks for takes its usage past its lease, a lease change below the usage or above the ceiling is refused, and a fill that passes it is booked with a breach
status: open
firmness: exploratory
semantic_text: A lease is one amount in one currency and the fief's usage is at cost; nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused; a lease change is refused below the usage, in another currency, without the owner's passkey approval or, when the fief's gains compound, above its ceiling; a fill that does take the usage past the lease is booked and raises a breach.
tags:
  - control-plane
  - decision:D-236
  - decision:D-238
  - decision:D-237
  - decision:D-247
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:23.269Z'
semantic_inventory:
  - claim_key: CLAIM-B5EB21D6F6133689
    claim_text: A lease is one amount in one currency and the fief's usage is at cost
    role: descriptive
    status: missing
    span:
      start: 0
      end: 69
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-21B0C8388D58CD6F
    claim_text: nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused
    role: descriptive
    status: missing
    span:
      start: 71
      end: 243
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-1C322C6E27C1BB84
    claim_text: a lease change is refused below the usage, in another currency, without the owner's passkey approval or, when the fief's gains compound, above its ceiling
    role: normative
    status: ontology_gap
    span:
      start: 245
      end: 399
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-457EC46CBC0ADE23
    claim_text: a fill that does take the usage past the lease is booked and raises a breach
    role: descriptive
    status: missing
    span:
      start: 401
      end: 477
    subjects:
      - fiefs.lease_usage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fda5f630eff49fe9aa292a0ce2c57bb4e39933de24e3978a7aecfdab5a177a5d
logic_claims:
  - CLAIM-B5EB21D6F6133689
  - CLAIM-21B0C8388D58CD6F
  - CLAIM-1C322C6E27C1BB84
  - CLAIM-457EC46CBC0ADE23
id: REQ-fiefs-lease-within-limit
type: req
rationale: Reason not stated beyond the decisions' own text
---
A lease is one amount in one currency and the fief's usage is at cost; nothing a fief asks for, a reservation with the exit-fee reserve of what it buys, a sale or a lease change, may take its usage past its lease, and such a request is refused; a lease change is refused below the usage, in another currency, without the owner's passkey approval or, when the fief's gains compound, above its ceiling; a fill that does take the usage past the lease is booked and raises a breach.

## Context

Reason not stated beyond the decisions' own text

## Source

> A lease is one amount in one currency, and its fief trades only instruments quoted in that currency. The fief's usage is what its reservations hold, plus the cost of its holdings' lots, plus its losses and fees not won back, and it never exceeds the lease. Market value never counts: a rise in price uses no lease and gives no buying power.
>
> Lowering a lease below the fief's usage is refused.

D-236, D-238, D-237, D-247, docs/DESIGN.md.
