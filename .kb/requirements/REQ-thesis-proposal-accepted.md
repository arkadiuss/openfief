---
title: The owner alone makes a proposed text the next version
status: open
firmness: exploratory
tags:
  - thesis
  - decision:D-301
semantic_text: Only the owner's session must be able to accept the text an agent proposed, which must become the thesis's next version at most once for a wake, and only while the version it was written under is the latest.
rationale: 'D-301 has the owner accept a proposal with one act and an agent never change a thesis by itself. This requirement is exploratory: the base version and the repeat are the implementation''s reading, for the author to confirm.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T12:38:20.000Z'
semantic_inventory:
  - claim_key: CLAIM-8E178DDADB68F243
    claim_text: Only the owner's session must be able to accept the text an agent proposed, which must become the thesis's next version at most once for a wake, and only while the version it was written under is the latest
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 206
    subjects:
      - thesis.proposal_accepting
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bceb25c1a9df5d8056969868bc68929a876191257fef053911f57fccde51a0a4
logic_claims:
  - CLAIM-8E178DDADB68F243
id: REQ-thesis-proposal-accepted
type: req
---
Only the owner's session must be able to accept the text an agent proposed, which must become the thesis's next version at most once for a wake, and only while the version it was written under is the latest.

## Context

D-301 has the owner accept a proposal with one act and an agent never change a thesis by itself. This requirement is exploratory: the base version and the repeat are the implementation's reading, for the author to confirm.

## Source

docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02.