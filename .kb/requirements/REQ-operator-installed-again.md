---
title: A plugin installed again takes nothing over
status: open
firmness: exploratory
tags:
  - plugins
  - security
  - decision:D-27
  - decision:D-59
semantic_text: A Plugin created under the name of a deleted one must get a ServiceAccount and a Deployment of its own, and the core must take no token for its that was issued before it was created.
rationale: 'The core and the egress proxy know a plugin by its ServiceAccount''s name. Applied over what the garbage collector hasn''t taken yet, the old ServiceAccount stayed as it was, so an uninstalled plugin''s token passed for the next one''s, with that one''s rights. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review finding N-1 on a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T15:32:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-ED7DF76CA2BBA738
    claim_text: A Plugin created under the name of a deleted one must get a ServiceAccount and a Deployment of its own, and the core must take no token for its that was issued before it was created
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 181
    subjects:
      - operator.second_install
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ac17b34d3cb3e32f93984c8bd9ca866ccb9cd94a2bda21a53878a7e411de3d22
logic_claims:
  - CLAIM-ED7DF76CA2BBA738
id: REQ-operator-installed-again
type: req
---
A Plugin created under the name of a deleted one must get a ServiceAccount and a Deployment of its own, and the core must take no token for its that was issued before it was created.

## Context

The core and the egress proxy know a plugin by its ServiceAccount's name. Applied over what the garbage collector hasn't taken yet, the old ServiceAccount stayed as it was, so an uninstalled plugin's token passed for the next one's, with that one's rights. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review finding N-1 on a replaced plugin's token, relayed by the coordinator session, 2026-12-26.