---
title: The check of a fief's drawdown limit goes by the latest prices there are
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-267
  - decision:D-272
semantic_text: The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days; a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall; such a value changes neither the fief's peak nor the value of a day or of a cash flow; the value is unknown when the fief bought more of a holding after a close that is too old or of unknown age; the value is unknown while a holding's latest close is disputed; the owner is told of a limit that is unwatched for either reason and which one it is.
rationale: One late price would otherwise leave a fall of the other holdings unseen.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c7f8cb30b325969e62e273660685347eb272ccb9946072d55a76de696fa6c908
semantic_inventory:
  - claim_key: CLAIM-A4CBB407875B41B6
    claim_text: The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 168
    subjects:
      - execution.drawdown_latest_prices
  - claim_key: CLAIM-37339DC4ABCC94B1
    claim_text: a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall
    role: normative
    status: ontology_gap
    span:
      start: 170
      end: 271
    subjects:
      - execution.drawdown_latest_prices
  - claim_key: CLAIM-4EB414FCEB1DE255
    claim_text: such a value changes neither the fief's peak nor the value of a day or of a cash flow
    role: descriptive
    status: missing
    span:
      start: 273
      end: 358
    subjects:
      - execution.drawdown_latest_prices
  - claim_key: CLAIM-A9F5FAB3FD0A472E
    claim_text: the value is unknown when the fief bought more of a holding after a close that is too old or of unknown age
    role: normative
    status: ontology_gap
    span:
      start: 360
      end: 467
    subjects:
      - execution.drawdown_latest_prices
  - claim_key: CLAIM-81E36EE3D2251510
    claim_text: the value is unknown while a holding's latest close is disputed
    role: descriptive
    status: missing
    span:
      start: 469
      end: 532
    subjects:
      - execution.drawdown_latest_prices
  - claim_key: CLAIM-A2AF11F17228A58A
    claim_text: the owner is told of a limit that is unwatched for either reason and which one it is
    role: descriptive
    status: missing
    span:
      start: 534
      end: 618
    subjects:
      - execution.drawdown_latest_prices
logic_claims:
  - CLAIM-A4CBB407875B41B6
  - CLAIM-37339DC4ABCC94B1
  - CLAIM-4EB414FCEB1DE255
  - CLAIM-A9F5FAB3FD0A472E
  - CLAIM-81E36EE3D2251510
  - CLAIM-A2AF11F17228A58A
origin:
  kind: agent
  ref: The author's decision of 2026-12-25 on D-246, to judge a fief's fall also by the latest prices there are, with D-267 and D-272 in section 4 of docs/DESIGN.md and the coordinator session's brief on it
  recorded_at: '2026-12-26T04:02:25.691Z'
id: REQ-execution-drawdown-latest-prices
type: req
---
The check of a fief's drawdown limit values each holding now by its latest stored close, however old that close is and also when nothing knows its market's trading days; a fief suspended by such a value stays suspended when a later or corrected price shows a smaller fall; such a value changes neither the fief's peak nor the value of a day or of a cash flow; the value is unknown when the fief bought more of a holding after a close that is too old or of unknown age; the value is unknown while a holding's latest close is disputed; the owner is told of a limit that is unwatched for either reason and which one it is.

## Context

One late price would otherwise leave a fall of the other holdings unseen. This requirement is exploratory: it records how the implementation reads the author's decision, for the author to confirm or change.

## Source

The author's decision of 2026-12-25 on D-246, to judge a fief's fall also by the latest prices there are, with D-267 and D-272 in section 4 of docs/DESIGN.md and the coordinator session's brief on it.