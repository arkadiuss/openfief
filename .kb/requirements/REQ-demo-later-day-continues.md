---
title: Loading the demo again on a later day adds the prices since
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-18
  - decision:D-161
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
semantic_text: Loading the same seed and day's dataset into a demo database again must change nothing; a load without --reset-demo of a later day of the same seed and version must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged; a load without --reset-demo of another seed or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo.
rationale: 'A deploy runs the loader again on a later day with nothing changed. That is no error, since a later day has the same past prices and only adds some. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0f695f3abcd94f2cbcfacd955e5885832fd3d0efdfbb06eeec1ae2be974c63e9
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
  - claim_key: CLAIM-54C4651F6E130581
    claim_text: a load without --reset-demo of a later day of the same seed and version must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged
    role: normative
    status: ontology_gap
    span:
      start: 88
      end: 314
    subjects:
      - demo.later_load
  - claim_key: CLAIM-85D784D55AEAC264
    claim_text: a load without --reset-demo of another seed or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo
    role: normative
    status: ontology_gap
    span:
      start: 316
      end: 477
    subjects:
      - demo.later_load
logic_claims:
  - CLAIM-3EB5BDFE08A4D949
  - CLAIM-54C4651F6E130581
  - CLAIM-85D784D55AEAC264
id: REQ-demo-later-day-continues
type: req
---
Loading the same seed and day's dataset into a demo database again must change nothing; a load without --reset-demo of a later day of the same seed and version must record again the valuation inputs of the dataset the demo marker names, add the prices since and succeed, leaving the ledger and the marker unchanged; a load without --reset-demo of another seed or of an earlier day must record those inputs again, leave the ledger unchanged and then fail asking for --reset-demo.

## Context

A deploy runs the loader again on a later day with nothing changed. That is no error, since a later day has the same past prices and only adds some. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Why this changed

On 2026-12-24 a deploy ran the demo's loader again on a later day with an unchanged image, and the Job logged six errors and failed though nothing was wrong. The two requirements this replaces refused any other day because a dataset of another day had other prices for the same past days, and another go-live. The prices now depend on the seed and the day alone, so a later day of the same seed and build only adds prices, and the ledger keeps the go-live it was loaded with. What they refused for another seed stays refused.

## Source

Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.