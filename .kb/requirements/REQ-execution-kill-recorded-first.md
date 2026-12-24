---
title: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:12.020Z'
semantic_text: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it; a kill runs on database connections that no other change uses, and any other change waits ten seconds at most for a lock; what the caller does with the outcome of one fief holds up the stopping of no other.
rationale: A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 67f46e91daa77900eaf1cf42e11393cf1560e252ae9c988922e83ee2760fc928
semantic_inventory:
  - claim_key: CLAIM-EE273030EB915896
    claim_text: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 134
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-7428FFE2CA7D39C6
    claim_text: it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others
    role: normative
    status: ontology_gap
    span:
      start: 136
      end: 330
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-2A3036EB1E4667DD
    claim_text: a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it
    role: normative
    status: ontology_gap
    span:
      start: 332
      end: 460
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-213A9ACCE32F2BB0
    claim_text: a kill runs on database connections that no other change uses, and any other change waits ten seconds at most for a lock
    role: descriptive
    status: missing
    span:
      start: 462
      end: 582
    subjects:
      - execution.kill_steps
  - claim_key: CLAIM-6187F4BC302EA4CB
    claim_text: what the caller does with the outcome of one fief holds up the stopping of no other
    role: descriptive
    status: missing
    span:
      start: 584
      end: 667
    subjects:
      - execution.kill_steps
logic_claims:
  - CLAIM-EE273030EB915896
  - CLAIM-7428FFE2CA7D39C6
  - CLAIM-2A3036EB1E4667DD
  - CLAIM-213A9ACCE32F2BB0
  - CLAIM-6187F4BC302EA4CB
id: REQ-execution-kill-recorded-first
type: req
---
A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it; a kill runs on database connections that no other change uses, and any other change waits ten seconds at most for a lock; what the caller does with the outcome of one fief holds up the stopping of no other.

## Context

A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24.

## Why this changed

A review showed that one transaction for the whole scope could lose the kill: a fief's row that stayed locked, the caller's deadline or a failing outbox rolled all of it back, and fills waited behind it. The old rule meant that no approval survives half a kill. The kill's own record now ensures that: every change that gives authority reads it and is refused, whatever state the fiefs are still in.