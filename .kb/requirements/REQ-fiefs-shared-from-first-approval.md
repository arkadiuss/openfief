---
title: A fief joins its account's grant when it is first approved
status: open
firmness: exploratory
tags:
  - fiefs
  - identity
  - decision:D-229
semantic_text: A fief that was never approved must be the owner's alone, and a fief approved once must follow its account's grants and thesis grants from then on, also after it went back to proposed.
rationale: 'Before the first approval there is no lease and nothing to share. The condition is that an approval was ever recorded, not the present state: the decisions of a fief are append-only, so a kill or a removed passkey doesn''t take it back.'
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T15:29:45.030Z'
semantic_inventory:
  - claim_key: CLAIM-8417744A2528A2F7
    claim_text: A fief that was never approved must be the owner's alone
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 56
    subjects:
      - fiefs.shared_from_approval
  - claim_key: CLAIM-39D8FED58BE626CD
    claim_text: a fief approved once must follow its account's grants and thesis grants from then on, also after it went back to proposed
    role: normative
    status: ontology_gap
    span:
      start: 62
      end: 183
    subjects:
      - fiefs.shared_from_approval
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4d81b88f7e862b77f8c8a9964adc294ea226f2824beef3715ffa7a933d57e359
logic_claims:
  - CLAIM-8417744A2528A2F7
  - CLAIM-39D8FED58BE626CD
id: REQ-fiefs-shared-from-first-approval
type: req
---
A fief that was never approved must be the owner's alone, and a fief approved once must follow its account's grants and thesis grants from then on, also after it went back to proposed.

## Context

Before the first approval there is no lease and nothing to share. The condition is that an approval was ever recorded, not the present state: the decisions of a fief are append-only, so a kill or a removed passkey doesn't take it back.

## Source

The design session's answer, 2026-12-24, relayed by the coordinator session and not yet seen by the author: "A fief joins its account's grant when it is first approved: one that is only proposed has no lease yet and is the owner's alone, as a draft thesis with no fief is (D-229)."