---
title: A new fief's page shows the thesis the owner signs
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - fiefs
semantic_text: The page of a request for a new fief must show the stored text of the thesis version it names once that text has the hash that is signed, as text of somebody else's, and must offer no approval when it can't.
rationale: The owner signs nothing they can't read there, and a thesis's text may be an agent's.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T18:51:13.536Z'
semantic_inventory:
  - claim_key: CLAIM-5331BEC53639662E
    claim_text: The page of a request for a new fief must show the stored text of the thesis version it names once that text has the hash that is signed, as text of somebody else's
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 164
    subjects:
      - ui.new_fief_thesis
  - claim_key: CLAIM-36C5746475086777
    claim_text: must offer no approval when it can't
    role: normative
    status: ontology_gap
    span:
      start: 170
      end: 206
    subjects:
      - ui.new_fief_thesis
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a6c3e5675f514b635ffe400d90b5c4e8ff0210ae12ea7dd1c2eaac49e80599be
logic_claims:
  - CLAIM-5331BEC53639662E
  - CLAIM-36C5746475086777
id: REQ-ui-new-fief-shows-thesis
type: req
---
The page of a request for a new fief must show the stored text of the thesis version it names once that text has the hash that is signed, as text of somebody else's, and must offer no approval when it can't.

## Context

The owner signs nothing they can't read there, and a thesis's text may be an agent's.

## Source

> The new-fief page shows the text of the thesis version it names, from the stored version, checked against the hash in the signed content before it is shown; a mismatch or a missing text means the page offers no approval.

Coordinator session's brief on the thesis's text and D-250, 2026-12-24.