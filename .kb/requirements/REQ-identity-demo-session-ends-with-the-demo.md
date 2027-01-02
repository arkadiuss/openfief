---
title: A demo session ends with the demo
status: open
firmness: exploratory
tags:
  - identity
  - demo
  - security
semantic_text: A session that the demo authenticator issued must be refused as soon as demo sessions are off or the database no longer carries the demo marker, under either authorization mode.
rationale: The two conditions of D-68 were asked only when a demo session was issued, so a visitor's session read every account for up to its whole life after the demo was switched off. Found in the alpha.4 reviews.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-68
  recorded_at: '2027-01-02T04:57:19.000Z'
semantic_inventory:
  - claim_key: CLAIM-9F4A3F507BED5AE9
    claim_text: A session that the demo authenticator issued must be refused as soon as demo sessions are off or the database no longer carries the demo marker, under either authorization mode
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 176
    subjects:
      - identity.demo_visitors_session_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 12466f05d004f190580b7e9f69a822cfa10cfacc3e584c5cd7a83ad47cc4a488
logic_claims:
  - CLAIM-9F4A3F507BED5AE9
id: REQ-identity-demo-session-ends-with-the-demo
type: req
---
A session that the demo authenticator issued must be refused as soon as demo sessions are off or the database no longer carries the demo marker, under either authorization mode.

## Context

The two conditions of D-68 were asked only when a demo session was issued, so a visitor's session read every account for up to its whole life after the demo was switched off. Found in the alpha.4 reviews.

## Source

docs/DESIGN.md, D-68.