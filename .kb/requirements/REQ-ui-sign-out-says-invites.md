---
title: The page after signing out everywhere lists the invitations left
status: open
firmness: exploratory
tags:
  - ui
  - identity
semantic_text: After the owner signs out everywhere, the page must list the invitations of viewers that can still be used, with who each is for and when it ends, must say where to cancel them, and must never show an invitation's link.
rationale: Signing out everywhere leaves viewers' invitations, so an owner who shuts a thief out could believe that none is left. Saying only that some are left, as it first did, doesn't tell the owner whether one is theirs.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T08:24:30.103Z'
semantic_inventory:
  - claim_key: CLAIM-0FE646A747F8ABA2
    claim_text: After the owner signs out everywhere, the page must list the invitations of viewers that can still be used, with who each is for
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 128
    subjects:
      - ui.sign_out_result
  - claim_key: CLAIM-5C4D1572D85DE5E4
    claim_text: when it ends, must say where to cancel them, and must never show an invitation's link
    role: condition
    status: missing
    span:
      start: 133
      end: 218
    subjects:
      - ui.sign_out_result
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 14ad44f92373fb83d36e976b5e42448cd89fcb067ab518ec9728b21f99a086f2
logic_claims:
  - CLAIM-0FE646A747F8ABA2
  - CLAIM-5C4D1572D85DE5E4
id: REQ-ui-sign-out-says-invites
type: req
---
After the owner signs out everywhere, the page must list the invitations of viewers that can still be used, with who each is for and when it ends, must say where to cancel them, and must never show an invitation's link.

## Context

Signing out everywhere leaves viewers' invitations, so an owner who shuts a thief out could believe that none is left. Saying only that some are left, as it first did, doesn't tell the owner whether one is theirs.

## Source

> is then shown the invitations still open

D-295, as the coordinator session quotes it, 2026-12-24.