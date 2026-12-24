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
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-24T00:17:09.165Z'
semantic_text: A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it.
rationale: A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 55607ccdde0e502dc0999ebb5b06907c2dcdcc6424ecdc6f86b7c3e69377a46f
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
logic_claims:
  - CLAIM-EE273030EB915896
  - CLAIM-7428FFE2CA7D39C6
  - CLAIM-2A3036EB1E4667DD
id: REQ-execution-kill-recorded-first
type: req
---
A kill is recorded in its own transaction before it stops any fief, and that transaction waits for no other change and needs no outbox; it then waits a bounded time for the changes that read the kills before it, and stops each fief in its scope in a transaction of its own, so one held up or unreadable holds up none of the others; a kill that did not reach every fief is stored as unfinished, cannot be cleared, and is finished by whichever replica resumes it.

## Context

A kill that waited for every fief could be undone by one stuck row or its caller's deadline (D-248), and an approval under way when it began must not survive it (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.

## Why this changed

A review showed that one transaction for the whole scope could lose the kill: a fief's row that stayed locked, the caller's deadline or a failing outbox rolled all of it back, and fills waited behind it. The old rule meant that no approval survives half a kill. The kill's own record now ensures that: every change that gives authority reads it and is refused, whatever state the fiefs are still in.