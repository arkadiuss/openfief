---
title: An order is named at the broker by its intent
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-240
  - decision:D-248
semantic_text: An order carries a client reference made of its intent alone, which says whose order it is without the ledger and tells the broker no ID.
rationale: An order sent just before a crash has to be found again, and a kill has to pick its orders out of the broker's list while the ledger can't be read (D-248), without telling the broker anything of the fief (GR-12).
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T20:46:28.335Z'
semantic_inventory:
  - claim_key: CLAIM-C1E0CF3BFD969C4D
    claim_text: An order carries a client reference made of its intent alone, which says whose order it is without the ledger and tells the broker no ID
    role: descriptive
    status: missing
    span:
      start: 0
      end: 136
    subjects:
      - execution.client_reference
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 569fb5c18b8cf79ce0b810c5817612eab84ceb057ad926bce5edfd1122861a55
logic_claims:
  - CLAIM-C1E0CF3BFD969C4D
id: REQ-execution-order-named-by-client-reference
type: req
---
An order carries a client reference made of its intent alone, which says whose order it is without the ledger and tells the broker no ID.

## Context

An order sent just before a crash has to be found again, and a kill has to pick its orders out of the broker's list while the ledger can't be read (D-248), without telling the broker anything of the fief (GR-12).

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.