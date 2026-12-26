---
title: The authorization model holds the sleeve an account is in, whatever moves ran at once
status: open
firmness: exploratory
tags:
  - identity
  - portfolio
  - decision:D-164
semantic_text: Once the placements and removals of an account are done, the authorization model must hold the sleeve the portfolio holds for it, or none, whatever order they ran in and in however many processes.
rationale: A placement that wrote the sleeve it was made with could land after a later one, and the viewers of the old sleeve kept seeing the account. It writes the sleeve the portfolio holds by then and reads it again afterwards.
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:15.430Z'
semantic_inventory:
  - claim_key: CLAIM-9785DC57E6A5FDD9
    claim_text: Once the placements and removals of an account are done, the authorization model must hold the sleeve the portfolio holds for it, or none, whatever order they ran in and in however many processes
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 195
    subjects:
      - identity.placements_at_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a6cf07ea1bf0246a5370dae41b7a37f4a66f2042497ab43a8e97ad558b4b0d7f
logic_claims:
  - CLAIM-9785DC57E6A5FDD9
id: REQ-identity-placements-at-once
type: req
---
Once the placements and removals of an account are done, the authorization model must hold the sleeve the portfolio holds for it, or none, whatever order they ran in and in however many processes.

## Context

A placement that wrote the sleeve it was made with could land after a later one, and the viewers of the old sleeve kept seeing the account. It writes the sleeve the portfolio holds by then and reads it again afterwards.

## Source

The security review of the grants' fix and its author's own check of the writers, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.