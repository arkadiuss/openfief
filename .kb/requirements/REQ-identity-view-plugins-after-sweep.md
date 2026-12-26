---
title: View plugins wait for the start's clean-up
status: open
firmness: exploratory
tags:
  - identity
  - plugins
  - decision:D-209
semantic_text: The core must serve no view plugin before the clean-up at its start has ended what replaced plugins held.
rationale: A core that answered at once served the plugin that replaced another with the other's grants for as long as the clean-up took or kept failing.
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T23:29:46.883Z'
semantic_inventory:
  - claim_key: CLAIM-114325461B86F302
    claim_text: The core must serve no view plugin before the clean-up at its start has ended what replaced plugins held
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 104
    subjects:
      - identity.view_plugin_admission
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e2747a962fd52b6f2f91b5d68d7aaf5c9fb8c9d3b7b9cda3a6ae65ee652a3d2f
logic_claims:
  - CLAIM-114325461B86F302
id: REQ-identity-view-plugins-after-sweep
type: req
---
The core must serve no view plugin before the clean-up at its start has ended what replaced plugins held.

## Context

A core that answered at once served the plugin that replaced another with the other's grants for as long as the clean-up took or kept failing.

## Source

The security review's findings V-1 to V-3, relayed by the coordinator session, 2026-12-25: a replaced view plugin's access must not reach the next one, in the time before the sweep, through the cache of checked tokens, or after a failed clean-up with the policy.