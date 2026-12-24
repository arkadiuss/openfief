---
title: An ID can't fake a line where the owner signs
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The core must refuse a proposed fief, and a content the owner is to sign, that names a fief, an agent, a sleeve, an account or a thesis by anything but a plain record ID.
rationale: The security review showed an agent ID with a line break that drew a line of its own on the approval page. Plain is what the core already requires of an approval's subject.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T17:03:24.441Z'
semantic_inventory:
  - claim_key: CLAIM-BE194299DAD3DFAA
    claim_text: The core must refuse a proposed fief, and a content the owner is to sign, that names a fief, an agent, a sleeve, an account or a thesis by anything but a plain record ID
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 169
    subjects:
      - fiefs.plain_ids
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c6507dd7742481de22bd2a25fafe4c7068cd3c6965060010f6d17240cfe7f496
logic_claims:
  - CLAIM-BE194299DAD3DFAA
id: REQ-fiefs-plain-ids
type: req
---
The core must refuse a proposed fief, and a content the owner is to sign, that names a fief, an agent, a sleeve, an account or a thesis by anything but a plain record ID.

## Context

The security review showed an agent ID with a line break that drew a line of its own on the approval page. Plain is what the core already requires of an approval's subject.

## Source

> approvals.check refuses anything that isn't a plain record ID, as core requires of the subject; the same in Fiefs.Propose

Coordinator session's brief after the security review of the fief approvals, 2026-12-24.