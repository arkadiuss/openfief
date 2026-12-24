---
title: A kill that stands and may have missed the owner's sale says to repeat it
status: closed
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
semantic_text: A kill that stands but couldn't list the owner's open sales, or couldn't store that they are to be cancelled, fails with an error of its own that asks for the kill to be given again.
rationale: No later run can cancel a sale whose cancel is stored nowhere, since it can't tell one the owner confirmed after the kill. Whether a kill is to reach the owner's open sale at all isn't decided.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T01:31:42.808Z'
semantic_inventory:
  - claim_key: CLAIM-416A76B02F6B6906
    claim_text: A kill that stands but couldn't list the owner's open sales, or couldn't store that they are to be cancelled, fails with an error of its own that asks for the kill to be given again
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 181
    subjects:
      - execution.kill_to_repeat
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 34867e82130178d29a0ca55533b7be74240a0f0468f4087603ea987cbb697bdd
logic_claims:
  - CLAIM-416A76B02F6B6906
id: REQ-execution-kill-to-repeat
type: req
---
A kill that stands but couldn't list the owner's open sales, or couldn't store that they are to be cancelled, fails with an error of its own that asks for the kill to be given again.

## Context

No later run can cancel a sale whose cancel is stored nowhere, since it can't tell one the owner confirmed after the kill. Whether a kill is to reach the owner's open sale at all isn't decided.

## Source

> **[D-245]** A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.

Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24.