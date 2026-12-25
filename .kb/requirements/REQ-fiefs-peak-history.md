---
title: A fief's peak follows from rows that never change, so it is the same for every replica and after a restart
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-267
  - decision:D-272
semantic_text: A fief's peak follows from the lease it opened with, its value at the end of each day and the values around its cash flows; only the value at the end of a day or just before a sweep raises the peak; a sweep is valued by what the fief held then and the last closes before it; a peak is never below the one a cash flow left; a fief whose holdings weren't stored from its opening has no known peak.
rationale: A peak kept in memory would be lost by a restart, and one worked out from later prices would loosen the limit.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 26dc84f75d4a809dbb62fc0671ec7a9a31ebb9ef42f501f339a85b6e67ac74f9
semantic_inventory:
  - claim_key: CLAIM-7C00179F81E9F639
    claim_text: A fief's peak follows from the lease it opened with, its value at the end of each day and the values around its cash flows
    role: descriptive
    status: missing
    span:
      start: 0
      end: 122
    subjects:
      - fiefs.peak_history
  - claim_key: CLAIM-20617D971D05E175
    claim_text: only the value at the end of a day or just before a sweep raises the peak
    role: normative
    status: ontology_gap
    span:
      start: 124
      end: 197
    subjects:
      - fiefs.peak_history
  - claim_key: CLAIM-143DE07FAD50DBD5
    claim_text: a sweep is valued by what the fief held then and the last closes before it
    role: normative
    status: ontology_gap
    span:
      start: 199
      end: 273
    subjects:
      - fiefs.peak_history
  - claim_key: CLAIM-C90DD341C2E2FE6B
    claim_text: a peak is never below the one a cash flow left
    role: descriptive
    status: missing
    span:
      start: 275
      end: 321
    subjects:
      - fiefs.peak_history
  - claim_key: CLAIM-05C632CB49971580
    claim_text: a fief whose holdings weren't stored from its opening has no known peak
    role: descriptive
    status: missing
    span:
      start: 323
      end: 394
    subjects:
      - fiefs.peak_history
logic_claims:
  - CLAIM-7C00179F81E9F639
  - CLAIM-20617D971D05E175
  - CLAIM-143DE07FAD50DBD5
  - CLAIM-C90DD341C2E2FE6B
  - CLAIM-05C632CB49971580
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T01:45:54.919Z'
id: REQ-fiefs-peak-history
type: req
---
A fief's peak follows from the lease it opened with, its value at the end of each day and the values around its cash flows; only the value at the end of a day or just before a sweep raises the peak; a sweep is valued by what the fief held then and the last closes before it; a peak is never below the one a cash flow left; a fief whose holdings weren't stored from its opening has no known peak.

## Context

A peak kept in memory would be lost by a restart, and one worked out from later prices would loosen the limit. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25.