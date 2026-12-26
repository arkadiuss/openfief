---
title: An edit of a thesis moves the rights of every leased fief on it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-229
  - decision:D-261
  - decision:D-297
  - decision:D-301
semantic_text: 'An edit of a thesis must reach the authorization model for every leased fief on the thesis: its agent may read the latest version alone; those who hold its thesis grant may read the versions its approvals signed and those that were the latest while it was leased.'
rationale: 'A fief follows its thesis as it is now, so an agent held to the version once approved couldn''t read the text it is to follow. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-229, D-261, D-297 and D-301 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the thesis a fief follows, 2026-12-26
  recorded_at: '2026-12-26T07:52:48.000Z'
semantic_inventory:
  - claim_key: CLAIM-5F10B73DE5874865
    claim_text: 'An edit of a thesis must reach the authorization model for every leased fief on the thesis: its agent may read the latest version alone'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 135
    subjects:
      - core.thesis_edit_rights
  - claim_key: CLAIM-B7A4606DF40691BC
    claim_text: those who hold its thesis grant may read the versions its approvals signed and those that were the latest while it was leased
    role: descriptive
    status: missing
    span:
      start: 137
      end: 262
    subjects:
      - core.thesis_edit_rights
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 508dd086e24ae7771bf832ce40b9720750923b3121bf3c4f581993035abf0ae9
logic_claims:
  - CLAIM-5F10B73DE5874865
  - CLAIM-B7A4606DF40691BC
id: REQ-core-thesis-edit-rights
type: req
---
An edit of a thesis must reach the authorization model for every leased fief on the thesis: its agent may read the latest version alone; those who hold its thesis grant may read the versions its approvals signed and those that were the latest while it was leased.

## Context

A fief follows its thesis as it is now, so an agent held to the version once approved couldn't read the text it is to follow. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-261, D-297 and D-301 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the thesis a fief follows, 2026-12-26.