---
title: The authorization model holds a grant exactly while it is in force, whatever runs at once
status: open
firmness: exploratory
tags:
  - identity
  - grants
  - decision:D-209
semantic_text: Once the changes of a grant are done, the authorization model must hold its relationship exactly when the grant is in force, whatever order changes and reconciles at the same time ran in and in however many processes, and a grant of a holder or target deleted meanwhile must end.
rationale: A lock in one process would hold off no other, and one in the database would be held during a call to SpiceDB. Each change and each reconcile writes, reads the table again and goes on until they agree, so the last write always agrees with the table. A reconcile reads the model before the table, and a grant's row is stored before its relationship is written, so it never takes a grant given meanwhile for a leftover. A process that ends in between leaves the rest to the reconcile at the next start.
origin:
  kind: agent
  ref: The security review's finding on grants changed at once, 2026-12-24
  recorded_at: '2026-12-25T01:45:49.966Z'
semantic_inventory:
  - claim_key: CLAIM-40485146EE7D05C9
    claim_text: Once the changes of a grant are done, the authorization model must hold its relationship exactly when the grant is in force, whatever order changes and reconciles at the same time ran in and in however many processes, and a grant of a holder or target deleted meanwhile must end
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 278
    subjects:
      - identity.grants_at_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 951f76d281a7d235ca5afd207cdcec03755f214e1d7780ec12c8526f96507b6a
logic_claims:
  - CLAIM-40485146EE7D05C9
id: REQ-identity-grants-at-once
type: req
---
Once the changes of a grant are done, the authorization model must hold its relationship exactly when the grant is in force, whatever order changes and reconciles at the same time ran in and in however many processes, and a grant of a holder or target deleted meanwhile must end.

## Context

A lock in one process would hold off no other, and one in the database would be held during a call to SpiceDB. Each change and each reconcile writes, reads the table again and goes on until they agree, so the last write always agrees with the table. A reconcile reads the model before the table, and a grant's row is stored before its relationship is written, so it never takes a grant given meanwhile for a leftover. A process that ends in between leaves the rest to the reconcile at the next start.

## Source

The security review's finding, relayed by the coordinator session, 2026-12-24, on D-209, docs/DESIGN.md: a grant whose write to SpiceDB is slow and that is revoked meanwhile leaves a relationship with no grant in force, and its holder keeps viewing until the next reconcile. The same session, 2026-12-25, on a cluster trial: a reconcile deleted the grant of a token that `core token issue` gave while it ran.