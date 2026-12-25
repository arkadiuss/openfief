---
title: A deleted holder's or target's grant is ended before SpiceDB is repaired
status: open
firmness: exploratory
tags:
  - identity
  - grants
  - decision:D-209
semantic_text: The grants of a holder or a target that is gone must end in the table before the authorization model is asked. After a change of a grant that may not have reached the model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start. Only a grant left in force in the table may keep the reconcile from running.
rationale: 'A sleeve, an account or a plugin that was deleted while SpiceDB failed left its grant in force. The reconcile that followed wrote it to SpiceDB again, and one made later under the same name would inherit it. SpiceDB may have come back without its schema, which only a reconcile writes, so its refusal must not keep that from running. A sweep ends grants for good, so it doesn''t run because time passed: over a database that is being restored it would end those whose targets are still to come.'
origin:
  kind: agent
  ref: The security review's findings I-1 to I-4, 2026-12-25
  recorded_at: '2026-12-25T05:10:24.063Z'
semantic_inventory:
  - claim_key: CLAIM-EF82EB71E01D7872
    claim_text: The grants of a holder or a target that is gone must end in the table before the authorization model is asked
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 109
    subjects:
      - identity.failed_grant_end
  - claim_key: CLAIM-E3BA031AF1B8C5C8
    claim_text: After a change of a grant that may not have reached the model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start
    role: normative
    status: ontology_gap
    span:
      start: 111
      end: 327
    subjects:
      - identity.failed_grant_end
  - claim_key: CLAIM-844CDD3D8E92CE01
    claim_text: Only a grant left in force in the table may keep the reconcile from running
    role: normative
    status: ontology_gap
    span:
      start: 329
      end: 404
    subjects:
      - identity.failed_grant_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2acef2ddcd81ad1cf85642d3f7a73ee30f84588c8e30d4245bb36fcbf47704a1
logic_claims:
  - CLAIM-EF82EB71E01D7872
  - CLAIM-E3BA031AF1B8C5C8
  - CLAIM-844CDD3D8E92CE01
id: REQ-identity-failed-grant-end
type: req
---
The grants of a holder or a target that is gone must end in the table before the authorization model is asked. After a change of a grant that may not have reached the model, the core must end the grants whose holder or target is gone before it reconciles, and must not do so for any other reason than such a change or its start. Only a grant left in force in the table may keep the reconcile from running.

## Context

A sleeve, an account or a plugin that was deleted while SpiceDB failed left its grant in force. The reconcile that followed wrote it to SpiceDB again, and one made later under the same name would inherit it. SpiceDB may have come back without its schema, which only a reconcile writes, so its refusal must not keep that from running. A sweep ends grants for good, so it doesn't run because time passed: over a database that is being restored it would end those whose targets are still to come.

## Source

The security review of the sweep before the reconcile, findings I-1 to I-4, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.