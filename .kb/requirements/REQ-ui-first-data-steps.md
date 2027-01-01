---
title: While no account has data, the overview lists each account with its next step
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-314
  - decision:D-317
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:36:21.797Z'
semantic_text: While accounts exist and none has a transaction or was valued, the owner's overview lists each account with how its data arrives and its next step in place of the total and the charts; the wizard's last step shows the same list with the accounts that have data ticked; a read session whose accounts all have no data sees those accounts there without any step.
rationale: An overview of empty charts says nothing about what to do next.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 93297cc23d3387946a15c5bca9d2f9c8cb5f83dc9307b49d5fe5ad66e54d39ca
semantic_inventory:
  - claim_key: CLAIM-ABEFD49D182A89C6
    claim_text: While accounts exist and none has a transaction or was valued, the owner's overview lists each account with how its data arrives and its next step in place of the total and the charts
    role: descriptive
    status: missing
    span:
      start: 0
      end: 183
    subjects:
      - ui.first_data_steps
  - claim_key: CLAIM-BC8AA8C7E9389CC4
    claim_text: the wizard's last step shows the same list with the accounts that have data ticked
    role: descriptive
    status: missing
    span:
      start: 185
      end: 267
    subjects:
      - ui.first_data_steps
  - claim_key: CLAIM-119C348D74281E7E
    claim_text: a read session whose accounts all have no data sees those accounts there without any step
    role: descriptive
    status: missing
    span:
      start: 269
      end: 358
    subjects:
      - ui.first_data_steps
logic_claims:
  - CLAIM-ABEFD49D182A89C6
  - CLAIM-BC8AA8C7E9389CC4
  - CLAIM-119C348D74281E7E
id: REQ-ui-first-data-steps
type: req
---
While accounts exist and none has a transaction or was valued, the owner's overview lists each account with how its data arrives and its next step in place of the total and the charts; the wizard's last step shows the same list with the accounts that have data ticked; a read session whose accounts all have no data sees those accounts there without any step.

## Context

An overview of empty charts says nothing about what to do next. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.