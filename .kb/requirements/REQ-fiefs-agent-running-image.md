---
title: What a fief's page, its approval and its upgrades name is the image that runs
status: open
firmness: exploratory
tags:
  - fiefs
  - decision:D-307
semantic_text: The image that an approval of a fief names, that the fief's page shows and that an upgrade is seen by is the version of the agent's plugin that runs, never one that waits for its grant or was refused, and no fief is approved while no version of its agent runs.
rationale: A version that never ran is nothing the owner has to know of a fief, and one they are told of instead of the one that runs misleads them.
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:49.729Z'
semantic_inventory:
  - claim_key: CLAIM-1B3740AE01E9C59C
    claim_text: The image that an approval of a fief names, that the fief's page shows and that an upgrade is seen by is the version of the agent's plugin that runs, never one that waits for its grant or was refused, and no fief is approved while no version of its agent runs
    role: descriptive
    status: missing
    span:
      start: 0
      end: 259
    subjects:
      - fiefs.agent_running_image
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 45db24f734b4e9b82211a19e59dccf40772e060959aab20622f82e0018734736
logic_claims:
  - CLAIM-1B3740AE01E9C59C
id: REQ-fiefs-agent-running-image
type: req
---
The image that an approval of a fief names, that the fief's page shows and that an upgrade is seen by is the version of the agent's plugin that runs, never one that waits for its grant or was refused, and no fief is approved while no version of its agent runs.

## Context

A version that never ran is nothing the owner has to know of a fief, and one they are told of instead of the one that runs misleads them.

## Source

> The fief's page names the agent's version and shows the change, and the audit log records it (D-211).

docs/DESIGN.md, D-307.