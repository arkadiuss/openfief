---
title: Loading the same seed and day's dataset into a demo database again must change nothing
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-18
  - decision:D-161
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:53.299Z'
semantic_text: Loading the same seed and day's dataset into a demo database again must change nothing; a load without --reset-demo of a later day of the same seed by the same build must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged; a load without --reset-demo of another seed, by a loader of unknown build or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo.
rationale: A deploy runs the loader again on a later day with nothing changed. That is no error now that a later day has the same past prices and only adds some.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6aa322d6cc77d67043dc7d13b834652054063c83c79e2161b7db623cba8d655e
semantic_inventory:
  - claim_key: CLAIM-3EB5BDFE08A4D949
    claim_text: Loading the same seed and day's dataset into a demo database again must change nothing
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 86
    subjects:
      - demo.later_load
  - claim_key: CLAIM-F8ECDC3934EE4C57
    claim_text: a load without --reset-demo of a later day of the same seed by the same build must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged
    role: normative
    status: ontology_gap
    span:
      start: 88
      end: 320
    subjects:
      - demo.later_load
  - claim_key: CLAIM-34C9EAA1170D1241
    claim_text: a load without --reset-demo of another seed, by a loader of unknown build or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo
    role: normative
    status: ontology_gap
    span:
      start: 322
      end: 513
    subjects:
      - demo.later_load
logic_claims:
  - CLAIM-3EB5BDFE08A4D949
  - CLAIM-F8ECDC3934EE4C57
  - CLAIM-34C9EAA1170D1241
id: REQ-demo-later-day-continues
type: req
---
Loading the same seed and day's dataset into a demo database again must change nothing; a load without --reset-demo of a later day of the same seed by the same build must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged; a load without --reset-demo of another seed, by a loader of unknown build or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo.

## Context

A deploy runs the loader again on a later day with nothing changed. That is no error now that a later day has the same past prices and only adds some. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24.