---
title: No write to the authorization model waits longer than its caller
status: open
firmness: exploratory
tags:
  - identity
  - core
  - decision:D-164
semantic_text: A write to the authorization model must end with its caller's deadline while another one runs, and a reconcile must end within a minute.
rationale: The writes run one after the other, and a reconcile reads the tables in its turn. One whose read hung, on a locked table or a database that vanished, held up every revocation until the core was restarted.
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:44.026Z'
semantic_inventory:
  - claim_key: CLAIM-B2DD18DBDFC3F265
    claim_text: A write to the authorization model must end with its caller's deadline while another one runs
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 93
    subjects:
      - identity.model_write_wait
  - claim_key: CLAIM-4C52C9CD3B33158C
    claim_text: a reconcile must end within a minute
    role: normative
    status: ontology_gap
    span:
      start: 99
      end: 135
    subjects:
      - identity.model_write_wait
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5eb005857861dad408d86f1596be42d4e204043cdf5ffc4918adce3d0b48ef1f
logic_claims:
  - CLAIM-B2DD18DBDFC3F265
  - CLAIM-4C52C9CD3B33158C
id: REQ-identity-model-write-wait
type: req
---
A write to the authorization model must end with its caller's deadline while another one runs, and a reconcile must end within a minute.

## Context

The writes run one after the other, and a reconcile reads the tables in its turn. One whose read hung, on a locked table or a database that vanished, held up every revocation until the core was restarted.

## Source

The security review of the placements' fix (30398b29), findings H-1 to H-4, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.