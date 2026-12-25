---
title: The audit log catches up at once
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-248
semantic_text: Once the audit log takes entries again, or a core runs after one that died, the core writes the waiting entries within seconds, many in one transaction.
rationale: The gateway refuses new intents while an entry waits. The job queue's growing waits and its one entry at a time kept trading stopped for minutes after the log was back, and up to an hour after a core had died.
origin:
  kind: agent
  ref: Coordinator session's brief for the audit log's writer, after a review of the agents' trading in the audit log, 2026-12-25
  recorded_at: '2026-12-25T14:28:02.622Z'
semantic_inventory:
  - claim_key: CLAIM-3FFC09C7474CCD8A
    claim_text: Once the audit log takes entries again, or a core runs after one that died, the core writes the waiting entries within seconds, many in one transaction
    role: descriptive
    status: missing
    span:
      start: 0
      end: 151
    subjects:
      - identity.audit_catch_up
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7efb58c691e04f0d47e561e2213551fe84ffa9c40ffe30875f2a4038ea081c7c
logic_claims:
  - CLAIM-3FFC09C7474CCD8A
id: REQ-identity-audit-log-catches-up
type: req
---
Once the audit log takes entries again, or a core runs after one that died, the core writes the waiting entries within seconds, many in one transaction.

## Context

The gateway refuses new intents while an entry waits. The job queue's growing waits and its one entry at a time kept trading stopped for minutes after the log was back, and up to an hour after a core had died.

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent

docs/DESIGN.md, D-248, with the coordinator session's brief of 2026-12-25.