---
title: A kill's cancels need nothing but the broker
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
semantic_text: A kill cancels the orders of its scope that the broker lists, by their client references, whether or not the ledger, the rules, the outbox or the database work.
rationale: Cancellations still go through when everything else is unavailable (D-248).
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:26.759Z'
semantic_inventory:
  - claim_key: CLAIM-1AC204F3DC4A50B2
    claim_text: A kill cancels the orders of its scope that the broker lists, by their client references, whether or not the ledger, the rules, the outbox or the database work
    role: descriptive
    status: missing
    span:
      start: 0
      end: 159
    subjects:
      - execution.cancel_without_ledger
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9f4ea64fd6c90440e0c1fbaa175dac48ba8f6bd04a393db544052ebff593decf
logic_claims:
  - CLAIM-1AC204F3DC4A50B2
id: REQ-execution-cancel-without-ledger
type: req
---
A kill cancels the orders of its scope that the broker lists, by their client references, whether or not the ledger, the rules, the outbox or the database work.

## Context

Cancellations still go through when everything else is unavailable (D-248).

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.