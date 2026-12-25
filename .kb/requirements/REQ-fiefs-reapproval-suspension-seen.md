---
title: A reapproval is for the suspension the owner saw
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, or a difference with its broker was confirmed since.
rationale: The owner judges one suspension. The number of the fief's last change tells it from a later one, even for the same cause, and rises with a breach or a fill booked meanwhile. A difference found while the fief is suspended changes nothing of the fief, so those are counted from the comparisons.
origin:
  kind: agent
  ref: Coordinator session's brief for the approval that makes a suspended fief active again, 2026-12-24
  recorded_at: '2026-12-24T23:07:55.924Z'
semantic_inventory:
  - claim_key: CLAIM-6AD4EF516E693054
    claim_text: The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, or a difference with its broker was confirmed since
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 178
    subjects:
      - fiefs.judged_suspension
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 38ce304ff1ed1479640c609a543dc81789eb6fe1eb137fac3c36bf395eb7bda0
logic_claims:
  - CLAIM-6AD4EF516E693054
id: REQ-fiefs-reapproval-suspension-seen
type: req
---
The core must refuse an approval that makes a suspended fief active again when the fief has changed since the owner was asked, or a difference with its broker was confirmed since.

## Context

The owner judges one suspension. The number of the fief's last change tells it from a later one, even for the same cause, and rises with a breach or a fill booked meanwhile. A difference found while the fief is suspended changes nothing of the fief, so those are counted from the comparisons.

## Source

> A request is refused as changed_since if the fief was suspended again for another reason, or a new breach or mismatch came in, after it was made
>
> If the domain can't tell a second suspension for the same reason from the first, that is a gap to close

Coordinator session's brief for the approval that makes a suspended fief active again, 2026-12-24; D-270.