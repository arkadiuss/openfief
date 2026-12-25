---
title: An agent that keeps sending over its rate limit leaves one rejected intent a window, and holds up no kill
status: open
firmness: exploratory
origin:
  kind: agent
  ref: Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25
  recorded_at: '2026-12-25T03:35:31.136Z'
tags:
  - control-plane
  - decision:D-242
  - decision:D-249
  - decision:D-250
semantic_text: A fief's rate limit counts every intent its agent sends that the gateway takes, whatever becomes of it; the first intent over the limit in a window is rejected with its decision and its event; an intent sent after that isn't taken and stores nothing while the window is full; an intent that isn't taken for that doesn't count for the limit; an intent sent again under an ID that was taken is told so, also while the window is full; a window holds at most ten attempts over the limit; an attempt is deleted only once a later one of its fief came after its window; an intent that isn't taken is counted by the code its agent is told and by nothing else; a kill doesn't wait for an agent that keeps sending.
rationale: An agent that keeps sending must not fill the owner's database or hold up the kill that is meant to stop it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3638509e8d84bc64cafa16872778c0e6db5aea59559a3e0133a51874c626d1a7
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
  - claim_key: CLAIM-87CC480FDC56433B
    claim_text: a window holds at most ten attempts over the limit
    role: descriptive
    status: missing
    span:
      start: 432
      end: 482
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-32FC0A6048E275CF
    claim_text: an attempt is deleted only once a later one of its fief came after its window
    role: descriptive
    status: missing
    span:
      start: 484
      end: 561
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-9E930061DCE17430
    claim_text: an intent that isn't taken is counted by the code its agent is told and by nothing else
    role: descriptive
    status: missing
    span:
      start: 563
      end: 650
    subjects:
      - execution.rate_limit_flood
  - claim_key: CLAIM-521EE7F3DF0427F1
    claim_text: a kill doesn't wait for an agent that keeps sending
    role: descriptive
    status: missing
    span:
      start: 652
      end: 703
    subjects:
      - execution.rate_limit_flood
logic_claims:
  - CLAIM-E97781579A41B4FC
  - CLAIM-6E15028B462A8232
  - CLAIM-463F67D6A415AE2F
  - CLAIM-F95C25EE20FADEBD
  - CLAIM-04688FD09B3BA103
  - CLAIM-87CC480FDC56433B
  - CLAIM-32FC0A6048E275CF
  - CLAIM-9E930061DCE17430
  - CLAIM-521EE7F3DF0427F1
id: REQ-execution-rate-limit-stops-a-flood
type: req
---
A fief's rate limit counts every intent its agent sends that the gateway takes, whatever becomes of it; the first intent over the limit in a window is rejected with its decision and its event; an intent sent after that isn't taken and stores nothing while the window is full; an intent that isn't taken for that doesn't count for the limit; an intent sent again under an ID that was taken is told so, also while the window is full; a window holds at most ten attempts over the limit; an attempt is deleted only once a later one of its fief came after its window; an intent that isn't taken is counted by the code its agent is told and by nothing else; a kill doesn't wait for an agent that keeps sending.

## Context

An agent that keeps sending must not fill the owner's database or hold up the kill that is meant to stop it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25.