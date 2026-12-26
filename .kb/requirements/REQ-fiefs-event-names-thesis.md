---
title: A fief's events name its thesis version
status: open
firmness: exploratory
tags:
  - fiefs
  - audit
semantic_text: Every event of a change of a fief, whether its own use cases, the budget ledger or the gateway made it, and the audit entry of it, must name the fief's thesis by ID and the number of the version that was the latest as the change was made, and never the text or its hash.
rationale: The author decided that every change enters the audit log with the thesis version (D-250), which is the one the fief followed when the entry was written (D-301).
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T18:51:24.273Z'
semantic_inventory:
  - claim_key: CLAIM-84ADC9D457682222
    claim_text: Every event of a change of a fief, whether its own use cases, the budget ledger or the gateway made it, and the audit entry of it, must name the fief's thesis by ID and the number of the version that was the latest as the change was made, and never the text or its hash
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 269
    subjects:
      - fiefs.event_thesis
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3a36fecdf76539a853f67a295d9007185bf12128b1341711d58f5392c181a834
logic_claims:
  - CLAIM-84ADC9D457682222
id: REQ-fiefs-event-names-thesis
type: req
---
Every event of a change of a fief, whether its own use cases, the budget ledger or the gateway made it, and the audit entry of it, must name the fief's thesis by ID and the number of the version that was the latest as the change was made, and never the text or its hash.

## Context

The author decided that every change enters the audit log with the thesis version (D-250), which is the one the fief followed when the entry was written (D-301).

## Source

> The fief.approve event should carry the thesis version (D-250); include it.
>
> a fief's events name the version it followed when the entry was written

Coordinator session's brief on the thesis's text and D-250, 2026-12-24.