---
title: The approval that leases a fief names the install of its agent's plugin and is for that one alone
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - decision:D-244
semantic_text: The approval of a new fief, and the one that makes a suspended fief active again, must name the UID, the image and the install time of the agent's plugin in what the owner signs, must be refused when another install is there by then, and must lease the fief to the install that was signed; a larger lease and a more autonomous mode must be refused unless the plugin installed then is the one the fief is leased to.
rationale: 'An agent''s name says nothing of which plugin runs under it: another one may be installed once the first is gone.'
origin:
  kind: agent
  ref: Coordinator session's brief after the merge of the approvals with the fiefs' rights, 2026-12-25
  recorded_at: '2026-12-26T01:23:32.693Z'
semantic_inventory:
  - claim_key: CLAIM-4FA7FF7F5419F277
    claim_text: The approval of a new fief, and the one that makes a suspended fief active again, must name the UID, the image and the install time of the agent's plugin in what the owner signs, must be refused when another install is there by then, and must lease the fief to the install that was signed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 288
    subjects:
      - fiefs.signed_agent_install
  - claim_key: CLAIM-D76E07C1625768C5
    claim_text: a larger lease and a more autonomous mode must be refused unless the plugin installed then is the one the fief is leased to
    role: exception
    status: missing
    span:
      start: 290
      end: 413
    subjects:
      - fiefs.signed_agent_install
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 50cdfc432b942068e110e6439bff723cf9f06e9a87b283ff3f71776f7cb74beb
logic_claims:
  - CLAIM-4FA7FF7F5419F277
  - CLAIM-D76E07C1625768C5
id: REQ-fiefs-signed-agent-install
type: req
---
The approval of a new fief, and the one that makes a suspended fief active again, must name the UID, the image and the install time of the agent's plugin in what the owner signs, must be refused when another install is there by then, and must lease the fief to the install that was signed; a larger lease and a more autonomous mode must be refused unless the plugin installed then is the one the fief is leased to.

## Context

An agent's name says nothing of which plugin runs under it: another one may be installed once the first is gone.

## Source

> The request carries the UID of the agent's plugin in what is signed and shows its image and when it was installed. Applying it refuses when another is installed, and stores the UID that was signed. A raised lease or a changed mode is refused unless the UID installed is the one the fief is leased to.

Coordinator session's brief A-1, 2026-12-25; D-244.