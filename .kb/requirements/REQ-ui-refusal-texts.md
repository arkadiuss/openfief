---
title: A page shows the core's refusal as the core wrote it
status: open
firmness: default
tags:
  - ui
origin:
  kind: agent
  ref: Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T22:24:59.774Z'
rationale: Better messages everywhere; the core's are whole sentences.
semantic_text: The built-in UI must show the core's text of a refusal alone; the built-in UI must show a general text for an error the core didn't send.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 51d76f0fd0757196c43d18e6d0a63548d149c8dc4a6b9b22be656da22dd7dfa8
semantic_inventory:
  - claim_key: CLAIM-6C957FF8231A9D90
    claim_text: The built-in UI must show the core's text of a refusal alone
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 60
    subjects:
      - ui.refusal_text
  - claim_key: CLAIM-E7240C28B8CCEE70
    claim_text: the built-in UI must show a general text for an error the core didn't send
    role: normative
    status: ontology_gap
    span:
      start: 62
      end: 136
    subjects:
      - ui.refusal_text
logic_claims:
  - CLAIM-6C957FF8231A9D90
  - CLAIM-E7240C28B8CCEE70
id: REQ-ui-refusal-texts
type: req
---
The built-in UI must show the core's text of a refusal alone; the built-in UI must show a general text for an error the core didn't send.

## Context

The UI reads the Connect code and never matches on the words.

## Source

Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day.