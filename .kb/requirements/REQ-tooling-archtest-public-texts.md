---
title: No Connect error of the core is made of an error
status: open
firmness: default
tags:
  - tooling
origin:
  kind: agent
  ref: Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T23:37:37.344Z'
rationale: 'Stop it coming back: a check that fails when a raw error is passed to connect.NewError.'
semantic_text: The architecture tests must fail when code under internal or cmd, or in a connector that takes the owner's files or entries, makes a Connect error of anything but a public text; the architecture tests must fail when a public text is made from an error's own text, or a sentinel's text is not a constant; the architecture tests must fail when code under internal, outside internal/identity, wraps a plain sentinel after one with a public text.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6f50e6d4f5cade0bd79efa8d8ecb1c062a713fd1c58e12dc471da203366312a0
semantic_inventory:
  - claim_key: CLAIM-4F2425A2F6FD85C6
    claim_text: The architecture tests must fail when code under internal or cmd, or in a connector that takes the owner's files or entries, makes a Connect error of anything but a public text
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 176
    subjects:
      - tooling.archtest_public_texts
  - claim_key: CLAIM-86F17F2D5499F2CE
    claim_text: the architecture tests must fail when a public text is made from an error's own text, or a sentinel's text is not a constant
    role: normative
    status: ontology_gap
    span:
      start: 178
      end: 302
    subjects:
      - tooling.archtest_public_texts
  - claim_key: CLAIM-A01A63DA898CD833
    claim_text: the architecture tests must fail when code under internal, outside internal/identity, wraps a plain sentinel after one with a public text
    role: normative
    status: ontology_gap
    span:
      start: 304
      end: 441
    subjects:
      - tooling.archtest_public_texts
logic_claims:
  - CLAIM-4F2425A2F6FD85C6
  - CLAIM-86F17F2D5499F2CE
  - CLAIM-A01A63DA898CD833
id: REQ-tooling-archtest-public-texts
type: req
---
The architecture tests must fail when code under internal or cmd, or in a connector that takes the owner's files or entries, makes a Connect error of anything but a public text; the architecture tests must fail when a public text is made from an error's own text, or a sentinel's text is not a constant; the architecture tests must fail when code under internal, outside internal/identity, wraps a plain sentinel after one with a public text.

## Context

No baseline or exception lists a break of it.

## Source

Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day.