---
title: A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval, whose screen shows that fall.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-267#2
origin:
  kind: import
  ref: design-decisions:D-267#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval, whose screen shows that fall.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a0e3969343a4c21f598b413e07872ced0d52d018e33345dca3a29ba3063eb578
semantic_inventory:
  - claim_key: CLAIM-1E736082491096A2
    claim_text: A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval, whose screen shows that fall
    role: descriptive
    status: missing
    span:
      start: 0
      end: 171
    subjects:
      - fiefs.reapproved_limit
logic_claims:
  - CLAIM-1E736082491096A2
id: REQ-decision-d267-2-limit-wider-than-the-fall-then
type: req
---
A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval, whose screen shows that fall.

## Context

Reason not stated beyond the decision's own text.

## Source

> A fief's highest value is never reset. A fief suspended at its drawdown limit returns to active only with a limit wider than its fall at that moment, set in the owner's re-approval (D-239), whose screen shows that fall.

docs/DESIGN.md, D-267.

## Why this changed

The author reworded D-267 and approved the new text on 2026-12-23: the new limit is measured against the fief's fall at the re-approval, not against the limit it was suspended with, so a fief that recovered can keep that limit or take a narrower one.