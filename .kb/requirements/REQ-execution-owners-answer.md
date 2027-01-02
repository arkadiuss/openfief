---
title: The event says when it is the owner's answer to the agent
status: open
firmness: exploratory
tags:
  - control-plane
semantic_text: An event of an intent says that it is the owner's answer to an intent of the agent's only when it comes of their approval that its routing is decided on, of their denial by either path, or of their word that they placed its order.
rationale: 'D-260 wakes an agent when an approval is decided. The use case that makes a change states whether it is the owner''s answer, since its approval and session don''t tell that, so a lower mode, a revocation, a kill, an own sale, a settling and a cancel are no answer. Exploratory: the list of what answers is the coordinator session''s reading of D-260, for the author to confirm or change.'
origin:
  kind: agent
  ref: D-260, row "Approval decided", with the coordinator session's brief on what counts as the owner's answer, 2027-01-02
  recorded_at: '2027-01-02T02:22:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-B8377BF36D5D8046
    claim_text: An event of an intent says that it is the owner's answer to an intent of the agent's only when it comes of their approval that its routing is decided on, of their denial by either path, or of their word that they placed its order
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 229
    subjects:
      - execution.owners_answer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e117f2b7a58c13284d9c2a560416abcc47fed1ebab7a6a0bf9effbf7ad7426a4
logic_claims:
  - CLAIM-B8377BF36D5D8046
id: REQ-execution-owners-answer
type: req
---
An event of an intent says that it is the owner's answer to an intent of the agent's only when it comes of their approval that its routing is decided on, of their denial by either path, or of their word that they placed its order.

## Context

D-260 wakes an agent when an approval is decided. The use case that makes a change states whether it is the owner's answer, since its approval and session don't tell that, so a lower mode, a revocation, a kill, an own sale, a settling and a cancel are no answer. Exploratory: the list of what answers is the coordinator session's reading of D-260, for the author to confirm or change.

## Source

D-260, row "Approval decided", with the coordinator session's brief on what counts as the owner's answer, 2027-01-02.