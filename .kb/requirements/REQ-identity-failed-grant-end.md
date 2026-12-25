---
title: A deleted holder's or target's grant is ended before SpiceDB is repaired
status: open
firmness: exploratory
tags:
  - identity
  - grants
  - decision:D-209
semantic_text: After a change of a grant that may not have reached the authorization model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start.
rationale: 'A sleeve, an account or a plugin that was deleted while SpiceDB failed left its grant in force. The reconcile that followed wrote it to SpiceDB again, and one made later under the same name would inherit it. A sweep ends grants for good, so it doesn''t run because time passed: over a database that is being restored it would end those whose targets are still to come.'
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:46.993Z'
semantic_inventory:
  - claim_key: CLAIM-FC7C4BB4FE001615
    claim_text: After a change of a grant that may not have reached the authorization model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 230
    subjects:
      - identity.failed_grant_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a2b3d36f9b7b9e3fda7a6a748b465112a2694e708dc0a044d6e005f4bb2b2a99
logic_claims:
  - CLAIM-FC7C4BB4FE001615
id: REQ-identity-failed-grant-end
type: req
---
After a change of a grant that may not have reached the authorization model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start.

## Context

A sleeve, an account or a plugin that was deleted while SpiceDB failed left its grant in force. The reconcile that followed wrote it to SpiceDB again, and one made later under the same name would inherit it. A sweep ends grants for good, so it doesn't run because time passed: over a database that is being restored it would end those whose targets are still to come.

## Source

The security review of the placements' fix (30398b29), findings H-1 to H-4, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.