---
title: The owner changes an active fief's gains setting, ceiling and drawdown limit, with an approval only when any of them loosens
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-265
  - decision:D-237
  - decision:D-246
semantic_text: The owner can change an active fief's gains setting, ceiling and drawdown limit; a change that loosens any of them, by a higher ceiling, sweep to compound or a wider drawdown limit, needs the owner's passkey approval whatever it tightens besides, and one that only tightens does not; a ceiling below the lease as it is now is refused; a drawdown limit narrowed to or past the fief's fall from its peak suspends it in the same step for the drawdown limit.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:23.518Z'
semantic_inventory:
  - claim_key: CLAIM-E04226802580D24A
    claim_text: The owner can change an active fief's gains setting, ceiling and drawdown limit
    role: descriptive
    status: missing
    span:
      start: 0
      end: 79
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-40A05433A7AEB3BE
    claim_text: a change that loosens any of them, by a higher ceiling, sweep to compound or a wider drawdown limit, needs the owner's passkey approval whatever it tightens besides, and one that only tightens does not
    role: descriptive
    status: missing
    span:
      start: 81
      end: 282
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-509F824B7B601DE5
    claim_text: a ceiling below the lease as it is now is refused
    role: descriptive
    status: missing
    span:
      start: 284
      end: 333
    subjects:
      - fiefs.settings_change
  - claim_key: CLAIM-00E1F1EEA3E4FBC6
    claim_text: a drawdown limit narrowed to or past the fief's fall from its peak suspends it in the same step for the drawdown limit
    role: descriptive
    status: missing
    span:
      start: 335
      end: 453
    subjects:
      - fiefs.settings_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d61932f0d2033c81e42cf1db959936fb20b2a8879986b49df77d1736eaae5129
logic_claims:
  - CLAIM-E04226802580D24A
  - CLAIM-40A05433A7AEB3BE
  - CLAIM-509F824B7B601DE5
  - CLAIM-00E1F1EEA3E4FBC6
id: REQ-fiefs-settings-change
type: req
---
The owner can change an active fief's gains setting, ceiling and drawdown limit; a change that loosens any of them, by a higher ceiling, sweep to compound or a wider drawdown limit, needs the owner's passkey approval whatever it tightens besides, and one that only tightens does not; a ceiling below the lease as it is now is refused; a drawdown limit narrowed to or past the fief's fall from its peak suspends it in the same step for the drawdown limit.

## Context

Reason not stated beyond the decisions' own text

## Source

> After a fief is approved, the owner can change its gains setting, its ceiling and its drawdown limit (D-237, D-246). Loosening one, which is a higher ceiling, sweep to compound or a wider drawdown limit, needs an approval (D-244); tightening one doesn't. A drawdown limit narrowed past where the fief already is suspends it at once.

D-265, D-237, D-246, docs/DESIGN.md and docs/proposals/control-plane.md.