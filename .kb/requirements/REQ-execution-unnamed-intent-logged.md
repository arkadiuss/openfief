---
title: The core's log warns of an intent refused for its instrument's name
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-242
semantic_text: A log line warns of each intent that is refused for its instrument's name; the line names the fief and never the instrument.
rationale: 'Such an intent is stored nowhere, so nothing else tells whoever runs the install why the fief buys nothing. A log line may hold no ISIN and nothing an agent wrote. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Coordinator session's brief to merge the order gateway's audit with the fiefs' rules, 2026-12-25
  recorded_at: '2026-12-25T19:49:11.322Z'
semantic_inventory:
  - claim_key: CLAIM-C4937A7DDA0ACC91
    claim_text: A log line warns of each intent that is refused for its instrument's name
    role: descriptive
    status: missing
    span:
      start: 0
      end: 73
    subjects:
      - execution.unnamed_intent_log
  - claim_key: CLAIM-98E66B8377073629
    claim_text: the line names the fief and never the instrument
    role: descriptive
    status: missing
    span:
      start: 75
      end: 123
    subjects:
      - execution.unnamed_intent_log
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5bedc73b0f2eeeca9139e2863beb2f2ee274aed4022a38153f965dfce10f1fbd
logic_claims:
  - CLAIM-C4937A7DDA0ACC91
  - CLAIM-98E66B8377073629
id: REQ-execution-unnamed-intent-logged
type: req
---
A log line warns of each intent that is refused for its instrument's name; the line names the fief and never the instrument.

## Context

Such an intent is stored nowhere, so nothing else tells whoever runs the install why the fief buys nothing. A log line may hold no ISIN and nothing an agent wrote. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists

docs/DESIGN.md, D-242, with the coordinator session's findings of 2026-12-25.