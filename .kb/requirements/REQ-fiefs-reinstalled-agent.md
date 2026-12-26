---
title: A reinstalled agent inherits no fief
status: open
firmness: exploratory
tags:
  - fiefs
  - agents
semantic_text: An agent must have a fief only when its plugin instance was installed before the owner last approved that fief.
rationale: A fief names its agent by the plugin instance's name, which another plugin can get. The time the instance was installed tells them apart, also when the core was down or saw nothing of the first one going.
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the agents' rights, 2026-12-24
  recorded_at: '2026-12-25T15:29:54.423Z'
semantic_inventory:
  - claim_key: CLAIM-6229DD5F335B6ADC
    claim_text: An agent must have a fief only when its plugin instance was installed before the owner last approved that fief
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 110
    subjects:
      - fiefs.reinstalled_agent
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d612cf4337a0b210b8fd29b6dfd56caddf9566596c2392bff99e7aff8ed10355
logic_claims:
  - CLAIM-6229DD5F335B6ADC
id: REQ-fiefs-reinstalled-agent
type: req
---
An agent must have a fief only when its plugin instance was installed before the owner last approved that fief.

## Context

A fief names its agent by the plugin instance's name, which another plugin can get. The time the instance was installed tells them apart, also when the core was down or saw nothing of the first one going.

## Source

The security review's note, relayed by the coordinator session, 2026-12-24: an agent plugin reinstalled under the same name must not inherit a fief still leased to the old one.