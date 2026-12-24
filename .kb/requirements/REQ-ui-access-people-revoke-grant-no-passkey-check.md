---
title: Revoking a viewer and changing a viewer's grants need no fresh passkey check, issuing the invitation link needs the owner's signature (D-183); each is audited.
status: open
origin:
  kind: agent
  ref: 'S6b task brief: the Access page''s People section and the viewers end-to-end test (D-65, D-183, D-209, D-210), 2026-11-13'
  recorded_at: '2026-11-13T22:00:00.000Z'
id: REQ-ui-access-people-revoke-grant-no-passkey-check
type: req
firmness: default
semantic_text: Revoking a viewer and changing a viewer's grants need no fresh passkey check, issuing the invitation link needs the owner's signature (D-183); each is audited.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9ad756cde15babc16e34069964a351423f889f409989e3b81f7647a8e4167f2d
semantic_inventory:
  - claim_key: CLAIM-4F28520109A9C533
    claim_text: Revoking a viewer and changing a viewer's grants need no fresh passkey check, issuing the invitation link needs the owner's signature (D-183)
    role: descriptive
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - ui.revoke_grant_without_check
  - claim_key: CLAIM-B62CF8ACA583CD9F
    claim_text: each is audited
    role: descriptive
    status: missing
    span:
      start: 143
      end: 158
    subjects:
      - ui.revoke_grant_without_check
logic_claims:
  - CLAIM-4F28520109A9C533
  - CLAIM-B62CF8ACA583CD9F
---
Revoking a viewer and changing a viewer's grants need no fresh passkey check, issuing the invitation link needs the owner's signature (D-183); each is audited.

## Context

The author decided on 2026-11-13 that D-183 covers enrolling or removing a passkey, issuing an enrollment link and creating a script token, and that revoking a viewer or changing a grant only takes access away or is the owner's plain choice and needs no passkey check. The core's calls already behave so; the page must not ask for one. Since D-183 was reworded on 2026-12-23, issuing the link needs a signature instead of the check.

## Source

Author decision of 2026-11-13, recorded in the S6b task brief.