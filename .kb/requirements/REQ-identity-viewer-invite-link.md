---
title: The owner issues a viewer a one-time, expiring enrollment link, in an owner session once one of the owner's passkeys signed exactly it, that carries the name the owner gave them and the grants they start with, each of which must exist.
status: open
firmness: default
required_evidence: unverified
semantic_text: The owner issues a viewer a one-time, expiring enrollment link, in an owner session once one of the owner's passkeys signed exactly it, that carries the name the owner gave them and the grants they start with, each of which must exist.
origin:
  kind: agent
  ref: 'S6 task brief: viewers, people, enrollment links, viewer reads, revoke (D-65, D-209, D-210, D-165, D-199), 2026-11-13'
  recorded_at: '2026-11-13T20:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 564543df75ee7954e2cc44d672efbb6a3c7a53c7f3ee180ea20093dd4d54f5a9
semantic_inventory:
  - claim_key: CLAIM-0D996D47F985F3A7
    claim_text: The owner issues a viewer a one-time, expiring enrollment link, in an owner session once one of the owner's passkeys signed exactly it, that carries the name the owner gave them and the grants they start with, each of which must exist
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 234
    subjects:
      - invitations.viewer_link
logic_claims:
  - CLAIM-0D996D47F985F3A7
id: REQ-identity-viewer-invite-link
type: req
---
The owner issues a viewer a one-time, expiring enrollment link, in an owner session once one of the owner's passkeys signed exactly it, that carries the name the owner gave them and the grants they start with, each of which must exist.

## Context

BeginEnrollmentLink and FinishEnrollmentLink on the AuthService; InviteViewer, from before the signature, is refused. The link is the owner's enrollment code with a name and grants added, so it works once, on one origin, within its lifetime; nothing is made until it is used. A viewer's session, a demo session or an owner session without the signature is refused. Decisions: D-65, D-183, D-210.

## Source

> S6 task brief and the permissions plan's author and design-session answers (Q6, Q7, Q8), 2026-11-13.