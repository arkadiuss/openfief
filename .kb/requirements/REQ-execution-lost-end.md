---
title: An order whose end is lost is ended from the broker's list
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
semantic_text: An order that the broker's list has shown finished for longer than an event may be in flight is ended from the list, at the quantity the list says was filled, on a time that starts when the list first shows it finished; fills the list counts that never arrived stay reserved and suspend the fief once they have been missing for long enough, and with none missing the fief isn't suspended.
rationale: The broker's list of its orders is as much its confirmation as the event the gateway waits for, so a lost event needn't keep an agent's money or cost the owner a signature.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:52:40.977Z'
semantic_inventory:
  - claim_key: CLAIM-7ED8AF986425663A
    claim_text: An order that the broker's list has shown finished for longer than an event may be in flight is ended from the list, at the quantity the list says was filled, on a time that starts when the list first shows it finished
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 218
    subjects:
      - execution.lost_end
  - claim_key: CLAIM-FAC60C7C68C78B0E
    claim_text: fills the list counts that never arrived stay reserved and suspend the fief once they have been missing for long enough, and with none missing the fief isn't suspended
    role: descriptive
    status: missing
    span:
      start: 220
      end: 387
    subjects:
      - execution.lost_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bac87a0f1b44856d0832b0209e78712e21f6e852202c6c835e7c0203203ef935
logic_claims:
  - CLAIM-7ED8AF986425663A
  - CLAIM-FAC60C7C68C78B0E
id: REQ-execution-lost-end
type: req
---
An order that the broker's list has shown finished for longer than an event may be in flight is ended from the list, at the quantity the list says was filled, on a time that starts when the list first shows it finished; fills the list counts that never arrived stay reserved and suspend the fief once they have been missing for long enough, and with none missing the fief isn't suspended.

## Context

The broker's list of its orders is as much its confirmation as the event the gateway waits for, so a lost event needn't keep an agent's money or cost the owner a signature.

## Source

> the money must be free after the allowance, with no suspension

The coordinator session's brief of 2026-12-24.