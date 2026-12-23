---
title: A fief has one of four modes, approve_each by default, and only a move to a more autonomous mode needs the owner's passkey approval
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - decision:D-244
semantic_text: Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default; a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not, and only an active fief's mode changes; a draft_only fief reserves nothing.
semantic_inventory:
  - claim_key: CLAIM-F75C74B67B980080
    claim_text: Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 175
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-8D0A00A3F01F68F2
    claim_text: a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not, and only an active fief's mode changes
    role: descriptive
    status: missing
    span:
      start: 177
      end: 329
    subjects:
      - fiefs.mode
  - claim_key: CLAIM-D54BE8F595953B19
    claim_text: a draft_only fief reserves nothing
    role: descriptive
    status: missing
    span:
      start: 331
      end: 365
    subjects:
      - fiefs.mode
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e5e61c97c5555a6eb3b28cd1c7837075504bac7f2a01cccd1a63f270f143db1
logic_claims:
  - CLAIM-F75C74B67B980080
  - CLAIM-8D0A00A3F01F68F2
  - CLAIM-D54BE8F595953B19
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:11.597Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-mode
type: req
---
Every fief has one of four modes, draft_only, manual, approve_each and autotrade in order of the agent's autonomy, set when the owner approves it with approve_each the default; a move to a more autonomous mode needs the owner's passkey approval and a move to a less autonomous one does not, and only an active fief's mode changes; a draft_only fief reserves nothing.

## Context

Reason not stated beyond the decisions' own text

## Source

> Every fief has a mode, which the owner sets. [...] The owner picks the mode when approving a new fief, with approve-each suggested. A move to a more autonomous mode needs an approval (D-244); a move to a less autonomous one doesn't.
>
> active --> active: lease or mode change approved; active --> suspended: kill, lease breach, drawdown limit, reconciliation mismatch

D-235, D-239, D-244, docs/DESIGN.md.
