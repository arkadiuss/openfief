---
title: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and publishes nothing but its own audit entry
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
  - decision:D-275
  - decision:D-250
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the third review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T20:38:25.404Z'
semantic_text: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and publishes nothing but its own audit entry; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it; a kill runs on database connections that no other change uses and is recorded on one that the work of no other kill uses, and any other change waits ten seconds at most for a lock; kills of a scope that one process is at work on are each recorded at once and share its next round of work; one that cannot be recorded says so and nothing else; what the caller does with the outcome of one fief holds up the stopping of no other.
rationale: A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 09e353196d9e20e82fbc14ef94144dc82f9fd2f86b66290221fd1733e3519e18
semantic_inventory:
  - claim_key: CLAIM-0C9215B5A1C6FCD4
    claim_text: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and publishes nothing but its own audit entry
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 160
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-7428FFE2CA7D39C6
    claim_text: it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others
    role: normative
    status: ontology_gap
    span:
      start: 162
      end: 356
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-2A3036EB1E4667DD
    claim_text: a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it
    role: normative
    status: ontology_gap
    span:
      start: 358
      end: 486
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-C4B4CCE20D235806
    claim_text: a kill runs on database connections that no other change uses and is recorded on one that the work of no other kill uses, and any other change waits ten seconds at most for a lock
    role: descriptive
    status: missing
    span:
      start: 488
      end: 667
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-B692D76872FCF71E
    claim_text: kills of a scope that one process is at work on are each recorded at once and share its next round of work
    role: descriptive
    status: missing
    span:
      start: 669
      end: 775
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-3D7BC70112E75BF8
    claim_text: one that cannot be recorded says so and nothing else
    role: normative
    status: missing
    span:
      start: 777
      end: 829
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-6187F4BC302EA4CB
    claim_text: what the caller does with the outcome of one fief holds up the stopping of no other
    role: descriptive
    status: missing
    span:
      start: 831
      end: 914
    subjects:
      - execution.kill_steps
logic_claims:
  - CLAIM-0C9215B5A1C6FCD4
  - CLAIM-7428FFE2CA7D39C6
  - CLAIM-2A3036EB1E4667DD
  - CLAIM-C4B4CCE20D235806
  - CLAIM-B692D76872FCF71E
  - CLAIM-3D7BC70112E75BF8
  - CLAIM-6187F4BC302EA4CB
id: REQ-execution-kill-recorded-first
type: req
---
A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and publishes nothing but its own audit entry; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it; a kill runs on database connections that no other change uses and is recorded on one that the work of no other kill uses, and any other change waits ten seconds at most for a lock; kills of a scope that one process is at work on are each recorded at once and share its next round of work; one that cannot be recorded says so and nothing else; what the caller does with the outcome of one fief holds up the stopping of no other.

## Context

A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the third review of the budget ledger, 2026-12-24.

## Why this changed

A review showed that one transaction for the whole scope could lose the kill: a fief's row that stayed locked, the caller's deadline or a failing outbox rolled all of it back, and fills waited behind it. The old rule meant that no approval survives half a kill. The kill's own record now ensures that: every change that gives authority reads it and is refused, whatever state the fiefs are still in. The kill's transaction needed no outbox until every kill had to enter the audit log in the transaction that records it (D-250). It now queues that one entry, in the same database, and a kill whose entry can't be queued doesn't stand and says so, while the gateway cancels the orders all the same.