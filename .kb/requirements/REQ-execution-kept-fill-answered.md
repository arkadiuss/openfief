---
title: The owner's answer that a kept fill isn't the fief's ends its keeping
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-294
semantic_text: When the owner says with their session that a kept fill isn't the fief's, the fill no longer holds back that fief's settling, approval, hand-over or closing, and it stays stored as it was reported, with the answer.
rationale: Nothing the broker sends later changes some kept fills, so without an answer their fief has no end. The fief stays suspended until it is approved again.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:09.631Z'
semantic_inventory:
  - claim_key: CLAIM-2E6B599AF6D1977F
    claim_text: When the owner says with their session that a kept fill isn't the fief's, the fill no longer holds back that fief's settling, approval, hand-over or closing, and it stays stored as it was reported, with the answer
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 213
    subjects:
      - execution.kept-fill-answer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5ba519329093d71c66fa78bda9ec93b31ce588603ba6b57c447625319cc69494
logic_claims:
  - CLAIM-2E6B599AF6D1977F
id: REQ-execution-kept-fill-answered
type: req
---
When the owner says with their session that a kept fill isn't the fief's, the fill no longer holds back that fief's settling, approval, hand-over or closing, and it stays stored as it was reported, with the answer.

## Context

Nothing the broker sends later changes some kept fills, so without an answer their fief has no end. The fief stays suspended until it is approved again.

## Source

> **[D-294]** "It isn't this fief's" ends the keeping: the fill stays as a record with the owner's answer. Where it can be booked as it stands, it is booked on the account it names, outside any fief, as D-247 does for a closed fief.

Author decisions D-279, D-280, D-292 and D-294, its first answer, in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.