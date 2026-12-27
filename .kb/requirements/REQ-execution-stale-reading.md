---
title: An intent names a version of the thesis its fief followed
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-301
semantic_text: An intent must be refused as malformed, before a rule is asked, unless it names a version of the thesis that its fief follows or followed.
rationale: 'The owner reads the version beside the order they approve, so a made-up one would mislead them. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:24:20.000Z'
semantic_inventory:
  - claim_key: CLAIM-46BD39704BBDEAAC
    claim_text: An intent must be refused as malformed, before a rule is asked, unless it names a version of the thesis that its fief follows or followed
    role: exception
    status: missing
    span:
      start: 0
      end: 137
    subjects:
      - execution.stale_reading
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 52a877b97e035d1e6fdd540936f382accdcd267b868a8fa55cd37ed5a6d4a378
logic_claims:
  - CLAIM-46BD39704BBDEAAC
id: REQ-execution-stale-reading
type: req
---
An intent must be refused as malformed, before a rule is asked, unless it names a version of the thesis that its fief follows or followed.

## Context

The owner reads the version beside the order they approve, so a made-up one would mislead them. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.