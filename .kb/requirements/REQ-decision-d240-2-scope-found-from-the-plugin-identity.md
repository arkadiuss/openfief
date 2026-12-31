---
title: The core finds a fief's scope from the identity of the agent's plugin, not from anything the agent says.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-240#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: The core finds a fief's scope from the identity of the agent's plugin, not from anything the agent says.
origin:
  kind: import
  ref: design-decisions:D-240#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-D1D237CA260EDB41
    claim_text: The core finds a fief's scope from the identity of the agent's plugin, not from anything the agent says
    role: descriptive
    status: missing
    span:
      start: 0
      end: 103
    subjects:
      - execution.scope_found_from_the_plugin_identity
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f59301c9a48e1a5e937c19b811c0ab86ed6488557929dfa3d8c02d5998b5e0ab
logic_claims:
  - CLAIM-D1D237CA260EDB41
id: REQ-decision-d240-2-scope-found-from-the-plugin-identity
type: req
---
The core finds a fief's scope from the identity of the agent's plugin, not from anything the agent says.

## Context

The agent names only its wake. The core takes the install from the token of the pod and the fief from the wake, and refuses when they don't belong together.

## Source

> The core holds each fief's scope (instruments, sides, a maximum notional per order, expiry), finds it from the agent's plugin identity (D-27) and checks every intent against it, so a kill or a revocation is one change that holds from the next call.

docs/DESIGN.md, D-240.