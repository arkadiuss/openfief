---
title: What a replaced view plugin held ends
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-209
semantic_text: The core must end every grant of a replaced view plugin and must not give any of them to the plugin that has its name now.
rationale: The core asked only whether the name was installed, so one installed under it while the core was down kept what the owner gave another.
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T21:51:05.992Z'
semantic_inventory:
  - claim_key: CLAIM-987BE07D3B02B134
    claim_text: The core must end every grant of a replaced view plugin and must not give any of them to the plugin that has its name now
    role: normative
    status: missing
    span:
      start: 0
      end: 121
    subjects:
      - identity.replaced_view_plugin
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5045f2527973c3f33d17eaf79adb9dd95ede27413e12c6d97622b0d877c4977c
logic_claims:
  - CLAIM-987BE07D3B02B134
id: REQ-identity-grants-end-with-install
type: req
---
The core must end every grant of a replaced view plugin and must not give any of them to the plugin that has its name now.

## Context

The core asked only whether the name was installed, so one installed under it while the core was down kept what the owner gave another.

## Source

The security review's finding R-2, relayed by the coordinator session, 2026-12-25: a view plugin removed and installed again under the same name while the core is down keeps the old one's grants, of accounts and of theses.