---
title: A plugin's status never names an image that another one replaced
status: open
firmness: exploratory
tags:
  - plugins
  - fiefs
  - decision:D-256
  - decision:D-307
semantic_text: The operator must empty status.deployed before a Deployment's image changes and set it again only once a pod of the new image was made, and must not empty it while the image stays; an agent's waiting orders must be held while it names none.
rationale: 'The core lets an agent trade by the image that runs (D-256), so a new image under the old one''s name would trade without having passed. Orders are held since the new version may be one that may trade. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:59:23.000Z'
semantic_inventory:
  - claim_key: CLAIM-1C30FE241B0554FA
    claim_text: The operator must empty status.deployed before a Deployment's image changes
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 75
    subjects:
      - operator.recorded_image
  - claim_key: CLAIM-17F67A5C1D8E86D5
    claim_text: set it again only once a pod of the new image was made, and must not empty it while the image stays
    role: normative
    status: ontology_gap
    span:
      start: 80
      end: 179
    subjects:
      - operator.recorded_image
  - claim_key: CLAIM-EBE6BD2F2C707986
    claim_text: an agent's waiting orders must be held while it names none
    role: normative
    status: ontology_gap
    span:
      start: 181
      end: 239
    subjects:
      - operator.recorded_image
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 29c70dcf62774d02500a16dca605ffe701678511e9ca2f7ccc00f5ee96b4d698
logic_claims:
  - CLAIM-1C30FE241B0554FA
  - CLAIM-17F67A5C1D8E86D5
  - CLAIM-EBE6BD2F2C707986
id: REQ-operator-names-running-image
type: req
---
The operator must empty status.deployed before a Deployment's image changes and set it again only once a pod of the new image was made, and must not empty it while the image stays; an agent's waiting orders must be held while it names none.

## Context

The core lets an agent trade by the image that runs (D-256), so a new image under the old one's name would trade without having passed. Orders are held since the new version may be one that may trade. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27.