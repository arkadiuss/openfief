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
semantic_text: A check values the fief at the end of every day that is over and has no value; a day has no value while a close it rests on is the newest one stored, which its source may still correct; a newest close that no later one followed for more than five trading days is taken as final; a day whose own close never came by then is reported to the owner; a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now; the day's values and the suspension are stored together; every check reports a fief that is suspended at its limit; an unknown value suspends nothing; a check of an active fief whose value is unknown reports that its limit is unwatched; a check reports a sweep without a value with the day it was swept and the reason; a sweep booked during a check gets its value before the check reports; an unknown value moves no peak; a day that can't be valued is tried again by the next check; a day from before the fief last became active suspends nothing.
rationale: Closes missed while the core was down, or disputed until the owner acknowledged them, would otherwise never count.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b45d34d0c3085eae1229d6ce008c67c22e52789f79908a02e661057e024c9e74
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
  - claim_key: CLAIM-E9A7BA58A73CE89C
    claim_text: a newest close that no later one followed for more than five trading days is taken as final
    role: descriptive
    status: missing
    span:
      start: 186
      end: 277
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-3CF98058C02F078A
    claim_text: a day whose own close never came by then is reported to the owner
    role: descriptive
    status: missing
    span:
      start: 279
      end: 344
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-77485ECC67236745
    claim_text: a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now
    role: descriptive
    status: missing
    span:
      start: 346
      end: 488
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-B0B15E5B2AA0FA6C
    claim_text: the day's values and the suspension are stored together
    role: descriptive
    status: missing
    span:
      start: 490
      end: 545
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-E5F0AA80221A6056
    claim_text: every check reports a fief that is suspended at its limit
    role: descriptive
    status: missing
    span:
      start: 547
      end: 604
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-676D4D545383AB6D
    claim_text: an unknown value suspends nothing
    role: descriptive
    status: missing
    span:
      start: 606
      end: 639
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-6B41E4FCED9F3C33
    claim_text: a check of an active fief whose value is unknown reports that its limit is unwatched
    role: descriptive
    status: missing
    span:
      start: 641
      end: 725
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-B1D7034895A38E12
    claim_text: a check reports a sweep without a value with the day it was swept and the reason
    role: descriptive
    status: missing
    span:
      start: 727
      end: 807
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-39D73E0F3A424E0A
    claim_text: a sweep booked during a check gets its value before the check reports
    role: normative
    status: ontology_gap
    span:
      start: 809
      end: 878
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-1E0B169A541DEB68
    claim_text: an unknown value moves no peak
    role: descriptive
    status: missing
    span:
      start: 880
      end: 910
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-5E25B3FD414AC4C5
    claim_text: a day that can't be valued is tried again by the next check
    role: normative
    status: missing
    span:
      start: 912
      end: 971
    subjects:
      - execution.drawdown_check
  - claim_key: CLAIM-FB06B28D3B9DF4AC
    claim_text: a day from before the fief last became active suspends nothing
    role: normative
    status: ontology_gap
    span:
      start: 973
      end: 1035
    subjects:
      - execution.drawdown_check
logic_claims:
  - CLAIM-7A053FC4B41336BF
  - CLAIM-117AD702B7814562
  - CLAIM-E9A7BA58A73CE89C
  - CLAIM-3CF98058C02F078A
  - CLAIM-77485ECC67236745
  - CLAIM-B0B15E5B2AA0FA6C
  - CLAIM-E5F0AA80221A6056
  - CLAIM-676D4D545383AB6D
  - CLAIM-6B41E4FCED9F3C33
  - CLAIM-B1D7034895A38E12
  - CLAIM-39D73E0F3A424E0A
  - CLAIM-1E0B169A541DEB68
  - CLAIM-5E25B3FD414AC4C5
  - CLAIM-FB06B28D3B9DF4AC
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T15:20:30.068Z'
id: REQ-execution-drawdown-check
type: req
---
A check values the fief at the end of every day that is over and has no value; a day has no value while a close it rests on is the newest one stored, which its source may still correct; a newest close that no later one followed for more than five trading days is taken as final; a day whose own close never came by then is reported to the owner; a check suspends an active fief that was its drawdown limit or more below its peak at the end of a day the check valued, on a later day or now; the day's values and the suspension are stored together; every check reports a fief that is suspended at its limit; an unknown value suspends nothing; a check of an active fief whose value is unknown reports that its limit is unwatched; a check reports a sweep without a value with the day it was swept and the reason; a sweep booked during a check gets its value before the check reports; an unknown value moves no peak; a day that can't be valued is tried again by the next check; a day from before the fief last became active suspends nothing.

## Context

Closes missed while the core was down, or disputed until the owner acknowledged them, would otherwise never count. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25.