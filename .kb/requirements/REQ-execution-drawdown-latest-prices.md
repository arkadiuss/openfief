---
title: The check of a fief's drawdown limit goes by the latest prices there are
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-267
  - decision:D-272
semantic_text: The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days; a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall; such a value changes neither the fief's peak nor the value of a day or of a cash flow; the value is unknown when the fief bought more of a holding after a close that is more than five trading days old, counted in weekdays when nothing knows its market's trading days; the value is unknown while a holding's latest close is disputed; the owner is told of a limit that is unwatched for either reason and which one it is.
rationale: One late price would otherwise leave a fall of the other holdings unseen.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1a3dd5ad14047fae007858a09b688d3a2254886f147781e844594a8dd7802558
semantic_inventory:
  - claim_key: CLAIM-A4CBB407875B41B6
    claim_text: The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - execution.fall_by_old_closes
  - claim_key: CLAIM-37339DC4ABCC94B1
    claim_text: a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall
    role: normative
    status: ontology_gap
    span:
      start: 170
      end: 271
    subjects:
      - execution.fall_by_old_closes
  - claim_key: CLAIM-4EB414FCEB1DE255
    claim_text: such a value changes neither the fief's peak nor the value of a day or of a cash flow
    role: descriptive
    status: missing
    span:
      start: 273
      end: 358
    subjects:
      - execution.fall_by_old_closes
  - claim_key: CLAIM-14E4C78943824C8D
    claim_text: the value is unknown when the fief bought more of a holding after a close that is more than five trading days old, counted in weekdays when nothing knows its market's trading days
    role: normative
    status: ontology_gap
    span:
      start: 360
      end: 539
    subjects:
      - execution.fall_by_old_closes
  - claim_key: CLAIM-81E36EE3D2251510
    claim_text: the value is unknown while a holding's latest close is disputed
    role: descriptive
    status: missing
    span:
      start: 541
      end: 604
    subjects:
      - execution.fall_by_old_closes
  - claim_key: CLAIM-A2AF11F17228A58A
    claim_text: the owner is told of a limit that is unwatched for either reason and which one it is
    role: descriptive
    status: missing
    span:
      start: 606
      end: 690
    subjects:
      - execution.fall_by_old_closes
logic_claims:
  - CLAIM-A4CBB407875B41B6
  - CLAIM-37339DC4ABCC94B1
  - CLAIM-4EB414FCEB1DE255
  - CLAIM-14E4C78943824C8D
  - CLAIM-81E36EE3D2251510
  - CLAIM-A2AF11F17228A58A
origin:
  kind: agent
  ref: The author's decision of 2026-12-25 on D-246, to judge a fief's fall also by the latest prices there are, with D-267 and D-272 in section 4 of docs/DESIGN.md and the coordinator session's brief on it
  recorded_at: '2026-12-26T15:46:06.972Z'
id: REQ-execution-drawdown-latest-prices
type: req
---
The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days; a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall; such a value changes neither the fief's peak nor the value of a day or of a cash flow; the value is unknown when the fief bought more of a holding after a close that is more than five trading days old, counted in weekdays when nothing knows its market's trading days; the value is unknown while a holding's latest close is disputed; the owner is told of a limit that is unwatched for either reason and which one it is.

## Context

One late price would otherwise leave a fall of the other holdings unseen. This requirement is exploratory: it records how the implementation reads the author's decision, for the author to confirm or change.

## Source

The author's decision of 2026-12-25 on D-246, to judge a fief's fall also by the latest prices there are, with D-267 and D-272 in section 4 of docs/DESIGN.md and the coordinator session's brief on it.