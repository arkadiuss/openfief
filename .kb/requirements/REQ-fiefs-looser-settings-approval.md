---
title: 'Looser settings are asked for and signed whole: all three as they are and as they become'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-244
  - decision:D-265
  - decision:D-276
origin:
  kind: agent
  ref: Author decisions D-244 and D-265 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T09:27:03.867Z'
semantic_text: A change that loosens the gains setting, the ceiling or the drawdown limit of an active fief is put before the owner with all three as they are and as they are to be, also what it tightens; settings that loosen nothing are never put before the owner; the approval changes the settings only when what is stored still gives what was signed; a drawdown limit it narrows below the fief's fall suspends the fief; a ceiling that gains have raised the lease above since changes nothing.
rationale: One signature for the whole change means the owner sees what goes with the part they loosen, and nothing of it is made without them.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d59e29ab731ee21470f321eb4ae31d42dbf41c09ea63189f6aa1518fff6611c5
semantic_inventory:
  - claim_key: CLAIM-C70B693D74CBC4AD
    claim_text: A change that loosens the gains setting, the ceiling or the drawdown limit of an active fief is put before the owner with all three as they are and as they are to be, also what it tightens
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 188
    subjects:
      - fiefs.looser_settings_request
  - claim_key: CLAIM-D29100FD880D7933
    claim_text: settings that loosen nothing are never put before the owner
    role: normative
    status: ontology_gap
    span:
      start: 190
      end: 249
    subjects:
      - fiefs.looser_settings_request
  - claim_key: CLAIM-2F98ACBA3D266C48
    claim_text: the approval changes the settings only when what is stored still gives what was signed
    role: normative
    status: ontology_gap
    span:
      start: 251
      end: 337
    subjects:
      - fiefs.looser_settings_request
  - claim_key: CLAIM-93EFDEA95C0C0FBB
    claim_text: a drawdown limit it narrows below the fief's fall suspends the fief
    role: descriptive
    status: missing
    span:
      start: 339
      end: 406
    subjects:
      - fiefs.looser_settings_request
  - claim_key: CLAIM-45933E12DFA6B7DD
    claim_text: a ceiling that gains have raised the lease above since changes nothing
    role: descriptive
    status: missing
    span:
      start: 408
      end: 478
    subjects:
      - fiefs.looser_settings_request
logic_claims:
  - CLAIM-C70B693D74CBC4AD
  - CLAIM-D29100FD880D7933
  - CLAIM-2F98ACBA3D266C48
  - CLAIM-93EFDEA95C0C0FBB
  - CLAIM-45933E12DFA6B7DD
id: REQ-fiefs-looser-settings-approval
type: req
---
A change that loosens the gains setting, the ceiling or the drawdown limit of an active fief is put before the owner with all three as they are and as they are to be, also what it tightens; settings that loosen nothing are never put before the owner; the approval changes the settings only when what is stored still gives what was signed; a drawdown limit it narrows below the fief's fall suspends the fief; a ceiling that gains have raised the lease above since changes nothing.

## Context

One signature for the whole change means the owner sees what goes with the part they loosen, and nothing of it is made without them. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-244 and D-265 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.