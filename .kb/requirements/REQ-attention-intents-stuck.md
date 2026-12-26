---
title: A fief whose agent's intents wait while its rules can't be read has an attention item after 15 minutes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-240
semantic_text: A fief whose agent's intents have waited for 15 minutes while its rules can't be read has one attention item, until the rules are read again or none waits.
rationale: 'Without the rules nothing routes such an intent, and one without an expiry of its own never ends and keeps its budget. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26
  recorded_at: '2026-12-26T03:25:05.000Z'
semantic_inventory:
  - claim_key: CLAIM-F8FC901DB45603EF
    claim_text: A fief whose agent's intents have waited for 15 minutes while its rules can't be read has one attention item, until the rules are read again or none waits
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 154
    subjects:
      - attention.intents_stuck
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e2eb9d6d45eb5772dd82dd34062fc1702339ab31e6e897c27ff0c54b86ce3f46
logic_claims:
  - CLAIM-F8FC901DB45603EF
id: REQ-attention-intents-stuck
type: req
---
A fief whose agent's intents have waited for 15 minutes while its rules can't be read has one attention item, until the rules are read again or none waits.

## Context

Without the rules nothing routes such an intent, and one without an expiry of its own never ends and keeps its budget. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26.