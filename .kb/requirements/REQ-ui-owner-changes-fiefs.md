---
title: The pages that change a fief say beforehand what needs an approval, and say every refusal in words
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-244
  - decision:D-265
  - decision:D-270
origin:
  kind: agent
  ref: Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T17:59:38.528Z'
semantic_text: The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches; a page says before the owner sends it what holds at once and what leads to an approval; every wrong field is named at once and what was typed stays; a page that is out of date changes nothing and shows what holds beside what was sent; what an approval puts back into the exit-fee reserve is shown with its amount; a proposal sent twice makes one fief; a change without an answer is said to be unknown; a drawdown limit is shown beside the fall it has now; manual mode is offered only where the core says that it serves it and the account has no trading connection; revoking takes one passkey prompt and closing none; with trading off nothing offers a change; no amount is written to the log.
rationale: The owner decides about money on these pages, so they must know what a click does before they make it, and what became of it after.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: de38960283fad0bc83f6884dcba107e4923e3b70b0d62cce3395ee9f31e07e19
semantic_inventory:
  - claim_key: CLAIM-A8799625DB222904
    claim_text: The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches
    role: descriptive
    status: missing
    span:
      start: 0
      end: 109
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-C343B1CC5989A97C
    claim_text: a page says before the owner sends it what holds at once and what leads to an approval
    role: normative
    status: ontology_gap
    span:
      start: 111
      end: 197
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-57ECFE4CA809C420
    claim_text: every wrong field is named at once and what was typed stays
    role: descriptive
    status: missing
    span:
      start: 199
      end: 258
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-0EF537F58890D91E
    claim_text: a page that is out of date changes nothing and shows what holds beside what was sent
    role: descriptive
    status: missing
    span:
      start: 260
      end: 344
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-5C39BF828D60366D
    claim_text: what an approval puts back into the exit-fee reserve is shown with its amount
    role: descriptive
    status: missing
    span:
      start: 346
      end: 423
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-B885568EF7025235
    claim_text: a proposal sent twice makes one fief
    role: descriptive
    status: missing
    span:
      start: 425
      end: 461
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-67A85F960242FE39
    claim_text: a change without an answer is said to be unknown
    role: descriptive
    status: missing
    span:
      start: 463
      end: 511
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-98E4FB7D41D8318D
    claim_text: a drawdown limit is shown beside the fall it has now
    role: descriptive
    status: missing
    span:
      start: 513
      end: 565
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-A6A4C211D0A4A5BA
    claim_text: manual mode is offered only where the core says that it serves it and the account has no trading connection
    role: descriptive
    status: missing
    span:
      start: 567
      end: 674
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-0543C4A773223860
    claim_text: revoking takes one passkey prompt and closing none
    role: descriptive
    status: missing
    span:
      start: 676
      end: 726
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-21AB2537485056D9
    claim_text: with trading off nothing offers a change
    role: descriptive
    status: missing
    span:
      start: 728
      end: 768
    subjects:
      - ui.propose_alter_end_forms
  - claim_key: CLAIM-CF89DC8F6C9C0695
    claim_text: no amount is written to the log
    role: descriptive
    status: missing
    span:
      start: 770
      end: 801
    subjects:
      - ui.propose_alter_end_forms
logic_claims:
  - CLAIM-A8799625DB222904
  - CLAIM-C343B1CC5989A97C
  - CLAIM-57ECFE4CA809C420
  - CLAIM-0EF537F58890D91E
  - CLAIM-5C39BF828D60366D
  - CLAIM-B885568EF7025235
  - CLAIM-67A85F960242FE39
  - CLAIM-98E4FB7D41D8318D
  - CLAIM-A6A4C211D0A4A5BA
  - CLAIM-0543C4A773223860
  - CLAIM-21AB2537485056D9
  - CLAIM-CF89DC8F6C9C0695
id: REQ-ui-owner-changes-fiefs
type: req
---
The owner proposes, changes, approves again, closes and revokes a fief from pages that only the owner reaches; a page says before the owner sends it what holds at once and what leads to an approval; every wrong field is named at once and what was typed stays; a page that is out of date changes nothing and shows what holds beside what was sent; what an approval puts back into the exit-fee reserve is shown with its amount; a proposal sent twice makes one fief; a change without an answer is said to be unknown; a drawdown limit is shown beside the fall it has now; manual mode is offered only where the core says that it serves it and the account has no trading connection; revoking takes one passkey prompt and closing none; with trading off nothing offers a change; no amount is written to the log.

## Context

The owner decides about money on these pages, so they must know what a click does before they make it, and what became of it after. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27.