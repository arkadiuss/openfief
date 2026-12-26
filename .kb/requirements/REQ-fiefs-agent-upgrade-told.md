---
title: An agent upgraded under the same install keeps its fief, and the owner is told
status: open
firmness: exploratory
tags:
  - fiefs
  - decision:D-307
semantic_text: When the plugin of a leased fief's agent runs another image under the install that the owner leased the fief to, the fief needs no new approval, its page names the new image and its history the change, and the audit log has one entry for it.
rationale: The gateway holds a fief's lease, scope, mode and rules whatever its agent sends, and the upgrade is the owner's own act. What the agent runs still matters to them, so it is told.
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day
  recorded_at: '2026-12-26T15:37:09.453Z'
semantic_inventory:
  - claim_key: CLAIM-EB74D274CEE55F19
    claim_text: When the plugin of a leased fief's agent runs another image under the install that the owner leased the fief to, the fief needs no new approval, its page names the new image and its history the change, and the audit log has one entry for it
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 240
    subjects:
      - fiefs.agent_upgrade
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2c999202b0be369c862a321044c579ae728ad7d5bb8358a69bad4dd959a2e252
logic_claims:
  - CLAIM-EB74D274CEE55F19
id: REQ-fiefs-agent-upgrade-told
type: req
---
When the plugin of a leased fief's agent runs another image under the install that the owner leased the fief to, the fief needs no new approval, its page names the new image and its history the change, and the audit log has one entry for it.

## Context

The gateway holds a fief's lease, scope, mode and rules whatever its agent sends, and the upgrade is the owner's own act. What the agent runs still matters to them, so it is told.

## Source

> Upgrading an agent under the same install needs no new approval of its fief: the lease, the scope, the mode and the rules stand, since the gateway holds them whatever agent sends the intents (D-240). The fief's page names the agent's version and shows the change, and the audit log records it (D-211).

docs/DESIGN.md, D-307.