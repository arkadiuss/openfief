---
title: What ended of a fief is over in SpiceDB also while the plugins are unknown
status: open
firmness: exploratory
tags:
  - identity
  - agents
  - decision:D-261
semantic_text: The core must take an ended fief's agent out of the authorization model also while it can't read which plugins are installed.
rationale: Only the agent of a leased fief depends on what is installed. Waiting for the plugins with every write left an agent its ended fief for as long as the plugins' cache wasn't read.
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T17:43:20.188Z'
semantic_inventory:
  - claim_key: CLAIM-B3F83A18865F5A77
    claim_text: The core must take an ended fief's agent out of the authorization model also while it can't read which plugins are installed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 124
    subjects:
      - identity.fief_unread_plugins
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ab633c56e36ffc555f9713610a9e5332d5d93b5c8d72a66de014e41c68255dc2
logic_claims:
  - CLAIM-B3F83A18865F5A77
id: REQ-identity-fief-ends-without-plugins
type: req
---
The core must take an ended fief's agent out of the authorization model also while it can't read which plugins are installed.

## Context

Only the agent of a leased fief depends on what is installed. Waiting for the plugins with every write left an agent its ended fief for as long as the plugins' cache wasn't read.

## Source

The security review's finding R-1, relayed by the coordinator session, 2026-12-25: an ended lease kept its agent while the plugins couldn't be read.