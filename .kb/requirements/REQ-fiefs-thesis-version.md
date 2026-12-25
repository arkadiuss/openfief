---
title: A fief keeps the version of the thesis it was approved with
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - thesis
semantic_text: A fief's approval must name the number of its thesis's version and the hash of that version's text, and the fief must keep both until it is proposed again.
rationale: The owner signs what the agent will act on. A fief that followed a newer version by itself would act on a text the owner didn't approve for it.
origin:
  kind: agent
  ref: Coordinator session's brief for the first kinds of approval, 2026-12-24
  recorded_at: '2026-12-24T14:35:32.508Z'
semantic_inventory:
  - claim_key: CLAIM-6A6D03F50F9E3E4D
    claim_text: A fief's approval must name the number of its thesis's version and the hash of that version's text, and the fief must keep both until it is proposed again
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 154
    subjects:
      - fiefs.thesis_version
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 98df990456fb976f51ea20000f1eaa7bee7acced0cb80e42de9d5b0067585934
logic_claims:
  - CLAIM-6A6D03F50F9E3E4D
id: REQ-fiefs-thesis-version
type: req
---
A fief's approval must name the number of its thesis's version and the hash of that version's text, and the fief must keep both until it is proposed again.

## Context

The owner signs what the agent will act on. A fief that followed a newer version by itself would act on a text the owner didn't approve for it.

## Source

> the new-fief approval covers the thesis's ID, its version number and the hash of its text, beside the fief's terms
>
> The fief stores the version it was approved with. It never follows a newer version by itself

Coordinator session's brief for the first kinds of approval, 2026-12-24.