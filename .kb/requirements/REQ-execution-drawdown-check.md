---
title: A check of the drawdown limit looks at every day not valued yet, in order, and then at the fief as it is now
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-246
  - decision:D-265
  - decision:D-267
semantic_text: A check values the fief at the end of every day that is over and has no value; a day has no value while a close it rests on is the newest one stored, which its source may still correct; a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now; the day's values and the suspension are stored together; an unknown value suspends nothing; an unknown value moves no peak; a day that can't be valued is tried again by the next check; a day from before the fief last became active suspends nothing.
rationale: Closes missed while the core was down, or disputed until the owner acknowledged them, would otherwise never count.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ac006ba1580b5923adb6b8e8f2db117d5e75b247e68a534b94fea0e9064d1a5e
semantic_inventory:
  - claim_key: CLAIM-7A053FC4B41336BF
    claim_text: A check values the fief at the end of every day that is over and has no value
    role: descriptive
    status: missing
    span:
      start: 0
      end: 77
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-117AD702B7814562
    claim_text: a day has no value while a close it rests on is the newest one stored, which its source may still correct
    role: descriptive
    status: missing
    span:
      start: 79
      end: 184
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-77485ECC67236745
    claim_text: a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now
    role: descriptive
    status: missing
    span:
      start: 186
      end: 328
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-B0B15E5B2AA0FA6C
    claim_text: the day's values and the suspension are stored together
    role: descriptive
    status: missing
    span:
      start: 330
      end: 385
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-676D4D545383AB6D
    claim_text: an unknown value suspends nothing
    role: descriptive
    status: missing
    span:
      start: 387
      end: 420
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-1E0B169A541DEB68
    claim_text: an unknown value moves no peak
    role: descriptive
    status: missing
    span:
      start: 422
      end: 452
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-5E25B3FD414AC4C5
    claim_text: a day that can't be valued is tried again by the next check
    role: normative
    status: missing
    span:
      start: 454
      end: 513
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-FB06B28D3B9DF4AC
    claim_text: a day from before the fief last became active suspends nothing
    role: normative
    status: ontology_gap
    span:
      start: 515
      end: 577
    subjects:
      - execution.drawdown_check
logic_claims:
  - CLAIM-7A053FC4B41336BF
  - CLAIM-117AD702B7814562
  - CLAIM-77485ECC67236745
  - CLAIM-B0B15E5B2AA0FA6C
  - CLAIM-676D4D545383AB6D
  - CLAIM-1E0B169A541DEB68
  - CLAIM-5E25B3FD414AC4C5
  - CLAIM-FB06B28D3B9DF4AC
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T13:15:39.708Z'
id: REQ-execution-drawdown-check
type: req
---
A check values the fief at the end of every day that is over and has no value; a day has no value while a close it rests on is the newest one stored, which its source may still correct; a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now; the day's values and the suspension are stored together; an unknown value suspends nothing; an unknown value moves no peak; a day that can't be valued is tried again by the next check; a day from before the fief last became active suspends nothing.

## Context

Closes missed while the core was down, or disputed until the owner acknowledged them, would otherwise never count. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25.