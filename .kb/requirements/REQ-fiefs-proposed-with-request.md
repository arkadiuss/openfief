---
title: A fief the owner proposes is stored together with the request to approve it, or not at all
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:55:15.995Z'
semantic_text: A new fief and the request for its approval are stored in one transaction or neither is; the same proposal sent twice makes one fief; what a new fief can be made of names only the installed agents, the owner's theses, the accounts that aren't deleted and what each account of an offensive sleeve has free of other fiefs' leases.
rationale: A proposal without its request would wait for nobody, and one sent twice must not hold money twice.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 96d1bd93cad96b7afee38f5b9cde087308eb274721b7cbc4457950ad4b455623
semantic_inventory:
  - claim_key: CLAIM-55058A18030BBA11
    claim_text: A new fief and the request for its approval are stored in one transaction or neither is
    role: descriptive
    status: missing
    span:
      start: 0
      end: 87
    subjects:
      - fiefs.proposal
  - claim_key: CLAIM-FCC7E7F7D1E11BD7
    claim_text: the same proposal sent twice makes one fief
    role: descriptive
    status: missing
    span:
      start: 89
      end: 132
    subjects:
      - fiefs.proposal
  - claim_key: CLAIM-BCADD57B47BEDDFB
    claim_text: what a new fief can be made of names only the installed agents, the owner's theses, the accounts that aren't deleted and what each account of an offensive sleeve has free of other fiefs' leases
    role: descriptive
    status: missing
    span:
      start: 134
      end: 327
    subjects:
      - fiefs.proposal
logic_claims:
  - CLAIM-55058A18030BBA11
  - CLAIM-FCC7E7F7D1E11BD7
  - CLAIM-BCADD57B47BEDDFB
id: REQ-fiefs-proposed-with-request
type: req
---
A new fief and the request for its approval are stored in one transaction or neither is; the same proposal sent twice makes one fief; what a new fief can be made of names only the installed agents, the owner's theses, the accounts that aren't deleted and what each account of an offensive sleeve has free of other fiefs' leases.

## Context

A proposal without its request would wait for nobody, and one sent twice must not hold money twice. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.