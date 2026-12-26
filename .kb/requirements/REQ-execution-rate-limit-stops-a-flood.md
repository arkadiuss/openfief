---
title: An agent that keeps sending over its rate limit leaves one rejected intent a window, and holds up no kill
status: open
firmness: exploratory
origin:
  kind: agent
  ref: Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25
  recorded_at: '2026-12-25T10:11:22.154Z'
tags:
  - control-plane
  - decision:D-242
  - decision:D-249
  - decision:D-250
semantic_text: A fief's rate limit counts every intent its agent sends that the gateway takes, whatever becomes of it; the first intent over the limit in a window is rejected with its decision and its event; an intent sent after that isn't taken and stores nothing while the window is full; an intent that isn't taken for that doesn't count for the limit; an intent sent again under an ID that was taken is told so, also while the window is full; an intent sent again under an ID whose earlier attempt has no answer is told that it can't be checked now; a window holds at most ten attempts over the limit; an attempt over the limit isn't recorded while the gateway takes no intent of the fief; an attempt over the limit that no intent came of keeps no other out; an attempt is never given back while its intent may still be stored; an attempt is kept for seven days, so a longer window holds at once for what was sent before; an attempt's ID has at most 128 bytes; an intent that isn't taken is counted by the code its agent is told and by nothing else; a kill doesn't wait for an agent that keeps sending.
rationale: An agent that keeps sending must not fill the owner's database or hold up the kill that is meant to stop it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bb55aeb75fad1685b43c05b1f7620db7b8b6b9ebd7be098f63054297c608540f
semantic_inventory:
  - claim_key: CLAIM-E97781579A41B4FC
    claim_text: A fief's rate limit counts every intent its agent sends that the gateway takes, whatever becomes of it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 102
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-6E15028B462A8232
    claim_text: the first intent over the limit in a window is rejected with its decision and its event
    role: normative
    status: ontology_gap
    span:
      start: 104
      end: 191
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-463F67D6A415AE2F
    claim_text: an intent sent after that isn't taken and stores nothing while the window is full
    role: descriptive
    status: missing
    span:
      start: 193
      end: 274
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-F95C25EE20FADEBD
    claim_text: an intent that isn't taken for that doesn't count for the limit
    role: descriptive
    status: missing
    span:
      start: 276
      end: 339
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-04688FD09B3BA103
    claim_text: an intent sent again under an ID that was taken is told so, also while the window is full
    role: descriptive
    status: missing
    span:
      start: 341
      end: 430
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-C18B387CDEE4B25C
    claim_text: an intent sent again under an ID whose earlier attempt has no answer is told that it can't be checked now
    role: normative
    status: missing
    span:
      start: 432
      end: 537
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-87CC480FDC56433B
    claim_text: a window holds at most ten attempts over the limit
    role: descriptive
    status: missing
    span:
      start: 539
      end: 589
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-58055BA246C0B6AE
    claim_text: an attempt over the limit isn't recorded while the gateway takes no intent of the fief
    role: descriptive
    status: missing
    span:
      start: 591
      end: 677
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-476B2D8D1A27A239
    claim_text: an attempt over the limit that no intent came of keeps no other out
    role: descriptive
    status: missing
    span:
      start: 679
      end: 746
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-DCF52C22088CF078
    claim_text: an attempt is never given back while its intent may still be stored
    role: descriptive
    status: missing
    span:
      start: 748
      end: 815
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-5EC40F0CB646F942
    claim_text: an attempt is kept for seven days, so a longer window holds at once for what was sent before
    role: normative
    status: ontology_gap
    span:
      start: 817
      end: 909
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-4A3B05F8AFCFD45C
    claim_text: an attempt's ID has at most 128 bytes
    role: descriptive
    status: missing
    span:
      start: 911
      end: 948
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-9E930061DCE17430
    claim_text: an intent that isn't taken is counted by the code its agent is told and by nothing else
    role: descriptive
    status: missing
    span:
      start: 950
      end: 1037
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-521EE7F3DF0427F1
    claim_text: a kill doesn't wait for an agent that keeps sending
    role: descriptive
    status: missing
    span:
      start: 1039
      end: 1090
    subjects:
      - execution.rate_limit_flood
logic_claims:
  - CLAIM-E97781579A41B4FC
  - CLAIM-6E15028B462A8232
  - CLAIM-463F67D6A415AE2F
  - CLAIM-F95C25EE20FADEBD
  - CLAIM-04688FD09B3BA103
  - CLAIM-C18B387CDEE4B25C
  - CLAIM-87CC480FDC56433B
  - CLAIM-58055BA246C0B6AE
  - CLAIM-476B2D8D1A27A239
  - CLAIM-DCF52C22088CF078
  - CLAIM-5EC40F0CB646F942
  - CLAIM-4A3B05F8AFCFD45C
  - CLAIM-9E930061DCE17430
  - CLAIM-521EE7F3DF0427F1
id: REQ-execution-rate-limit-stops-a-flood
type: req
---
A fief's rate limit counts every intent its agent sends that the gateway takes, whatever becomes of it; the first intent over the limit in a window is rejected with its decision and its event; an intent sent after that isn't taken and stores nothing while the window is full; an intent that isn't taken for that doesn't count for the limit; an intent sent again under an ID that was taken is told so, also while the window is full; an intent sent again under an ID whose earlier attempt has no answer is told that it can't be checked now; a window holds at most ten attempts over the limit; an attempt over the limit isn't recorded while the gateway takes no intent of the fief; an attempt over the limit that no intent came of keeps no other out; an attempt is never given back while its intent may still be stored; an attempt is kept for seven days, so a longer window holds at once for what was sent before; an attempt's ID has at most 128 bytes; an intent that isn't taken is counted by the code its agent is told and by nothing else; a kill doesn't wait for an agent that keeps sending.

## Context

An agent that keeps sending must not fill the owner's database or hold up the kill that is meant to stop it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25.