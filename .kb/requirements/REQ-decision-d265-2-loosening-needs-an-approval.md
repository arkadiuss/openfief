---
title: Loosening a fief's setting, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval; tightening one doesn't.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-265#2
origin:
  kind: import
  ref: design-decisions:D-265#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Loosening a fief's setting, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval; tightening one doesn't.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9c3bb94d4f7cce015a0890d4fca4712a936b299976f975ad356481ea22a75343
semantic_inventory:
  - claim_key: CLAIM-F9EDEEA08BD433BD
    claim_text: Loosening a fief's setting, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 117
    subjects:
      - fiefs.settings_loosened
  - claim_key: CLAIM-6ABD11245D89D82E
    claim_text: tightening one doesn't
    role: descriptive
    status: missing
    span:
      start: 119
      end: 141
    subjects:
      - fiefs.settings_loosened
logic_claims:
  - CLAIM-F9EDEEA08BD433BD
  - CLAIM-6ABD11245D89D82E
id: REQ-decision-d265-2-loosening-needs-an-approval
type: req
---
Loosening a fief's setting, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval; tightening one doesn't.

## Context

Reason not stated beyond the decision's own text.

## Source

> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once.

docs/DESIGN.md, D-265.