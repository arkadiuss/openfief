---
title: The core gives an agent no capability token.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-240#4
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The core gives an agent no capability token.
origin:
  kind: import
  ref: design-decisions:D-240#4
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-821126F82EBE6EB3
    claim_text: The core gives an agent no capability token
    role: descriptive
    status: missing
    span:
      start: 0
      end: 43
    subjects:
      - execution.no_capability_tokens
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1125571d8710fd51aa76353b616769d6037eeebeba90bacf96a352db4b4d88ee
logic_claims:
  - CLAIM-821126F82EBE6EB3
id: REQ-decision-d240-4-no-capability-tokens
type: req
---
The core gives an agent no capability token.

## Context

A token would outlive a kill. The agent's pod has only the token that names its plugin.

## Source

> There are no capability tokens.

docs/DESIGN.md, D-240.