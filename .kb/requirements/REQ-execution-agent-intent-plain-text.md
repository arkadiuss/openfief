---
title: An agent's intent has a plain ID and symbol
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
semantic_text: An agent's intent is refused before anything is read or stored unless its ID is 1 to 128 ASCII letters, digits, dots, underscores and hyphens and starts with a letter or a digit, and its symbol is 1 to 64 printable ASCII characters with no space at either end; an intent stored with others before stays readable.
rationale: The owner reads both on pages, in the audit log and in what they sign. An agent could write them a message there, or an ID so long that an approval naming it can't be signed.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T14:13:30.333Z'
semantic_inventory:
  - claim_key: CLAIM-0C435B339F37D1C5
    claim_text: An agent's intent is refused before anything is read or stored unless its ID is 1 to 128 ASCII letters, digits, dots, underscores and hyphens and starts with a letter or a digit, and its symbol is 1 to 64 printable ASCII characters with no space at either end
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 259
    subjects:
      - execution.agent_intent_text
  - claim_key: CLAIM-B824661D0BE77EB0
    claim_text: an intent stored with others before stays readable
    role: normative
    status: ontology_gap
    span:
      start: 261
      end: 311
    subjects:
      - execution.agent_intent_text
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 055731f9185334a7af507ad1fac6b150abbfd4552be85935e02585f6c5a300f4
logic_claims:
  - CLAIM-0C435B339F37D1C5
  - CLAIM-B824661D0BE77EB0
id: REQ-execution-agent-intent-plain-text
type: req
---
An agent's intent is refused before anything is read or stored unless its ID is 1 to 128 ASCII letters, digits, dots, underscores and hyphens and starts with a letter or a digit, and its symbol is 1 to 64 printable ASCII characters with no space at either end; an intent stored with others before stays readable.

## Context

The owner reads both on pages, in the audit log and in what they sign. An agent could write them a message there, or an ID so long that an approval naming it can't be signed.

## Source

> **[D-292]** the money can be spent again only after the owner's re-approval (D-239), which is signed and names the order settled this way.

docs/DESIGN.md, D-292; the bounds are from the coordinator session's brief, 2026-12-25.