---
title: A reapproval is for the suspension the owner saw
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, a confirmed difference with its broker came, went or is another in size since, or a kill reached the fief since, though it was cleared.
rationale: The owner judges one suspension. The number of the fief's last change tells it from a later one, even for the same cause, and rises with a breach or a fill booked meanwhile. A difference or a kill that comes while the fief is suspended changes nothing of the fief, so the differences that stand are named by how much the broker lacks, and both are counted. A difference that stands keeps the owner from nothing.
origin:
  kind: agent
  ref: Coordinator session's brief for the approval that makes a suspended fief active again, 2026-12-24
  recorded_at: '2026-12-24T23:07:55.924Z'
semantic_inventory:
  - claim_key: CLAIM-6917589A86A81310
    claim_text: The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, a confirmed difference with its broker came, went or is another in size since, or a kill reached the fief since, though it was cleared
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 261
    subjects:
      - fiefs.judged_suspension
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1bca4ca803acc294538d3c27e04efe199774075fe0ff95038ffc67b7e6f6932e
logic_claims:
  - CLAIM-6917589A86A81310
id: REQ-fiefs-reapproval-suspension-seen
type: req
---
The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, a confirmed difference with its broker came, went or is another in size since, or a kill reached the fief since, though it was cleared.

## Context

The owner judges one suspension. The number of the fief's last change tells it from a later one, even for the same cause, and rises with a breach or a fill booked meanwhile. A difference or a kill that comes while the fief is suspended changes nothing of the fief, so the differences that stand are named by how much the broker lacks, and both are counted. A difference that stands keeps the owner from nothing.

## Source

> A request is refused as changed_since if the fief was suspended again for another reason, or a new breach or mismatch came in, after it was made
>
> If the domain can't tell a second suspension for the same reason from the first, that is a gap to close

Coordinator session's brief for the approval that makes a suspended fief active again, 2026-12-24; D-270.