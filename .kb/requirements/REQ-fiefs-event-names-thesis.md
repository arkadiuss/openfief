---
title: A fief's events name its thesis version
status: open
firmness: exploratory
tags:
  - fiefs
  - audit
semantic_text: The events of a change that the fief's use cases make must name the fief's thesis by ID and the number of the version it is approved with, and never the text or its hash.
rationale: The author decided that every change enters the audit log with the thesis version (D-250).
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T18:51:24.273Z'
semantic_inventory:
  - claim_key: CLAIM-618C98D48BC59D48
    claim_text: The events of a change that the fief's use cases make must name the fief's thesis by ID and the number of the version it is approved with, and never the text or its hash
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 169
    subjects:
      - fiefs.event_thesis
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 08332dfb236b10f1acba9edb341050a9ce5162856fcfe495b090400fc70a5d85
logic_claims:
  - CLAIM-618C98D48BC59D48
id: REQ-fiefs-event-names-thesis
type: req
---
The events of a change that the fief's use cases make must name the fief's thesis by ID and the number of the version it is approved with, and never the text or its hash.

## Context

The author decided that every change enters the audit log with the thesis version (D-250).

## Source

> The fief.approve event should carry the thesis version (D-250); include it.

Coordinator session's brief on the thesis's text and D-250, 2026-12-24.