---
title: The Audit log page shows the owner the audit chain's head
status: open
firmness: exploratory
tags:
  - audit
  - proposal:P-83
semantic_text: Settings' Audit log page must show the owner the audit chain's head, the ID and hash of the newest entry of the whole log whatever the filter, in the form the command that verifies the chain takes, and the call the page reads the log with must carry it.
rationale: A head the owner copied from the page is one kept outside the database, against which a rewritten or shortened log shows (D-250). The page shows what the newest row holds and checks nothing. P-83 is a proposal the author has not decided. The card and its words are the agent's choices.
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:45:35.363Z'
semantic_inventory:
  - claim_key: CLAIM-DE1854836887ED91
    claim_text: Settings' Audit log page must show the owner the audit chain's head, the ID and hash of the newest entry of the whole log whatever the filter, in the form the command that verifies the chain takes
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 196
    subjects:
      - audit.head_on_page
  - claim_key: CLAIM-8EFE6EFBEAD5C9B0
    claim_text: the call the page reads the log with must carry it
    role: normative
    status: ontology_gap
    span:
      start: 202
      end: 252
    subjects:
      - audit.head_on_page
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: da6590d787fa8bdb3628bf521afcac230a3b2f1b498b5d3b1ea1f126113a67a6
logic_claims:
  - CLAIM-DE1854836887ED91
  - CLAIM-8EFE6EFBEAD5C9B0
id: REQ-ui-audit-head
type: req
---
Settings' Audit log page must show the owner the audit chain's head, the ID and hash of the newest entry of the whole log whatever the filter, in the form the command that verifies the chain takes, and the call the page reads the log with must carry it.

## Context

A head the owner copied from the page is one kept outside the database, against which a rewritten or shortened log shows (D-250). The page shows what the newest row holds and checks nothing. P-83 is a proposal the author has not decided. The card and its words are the agent's choices.

## Source

> So the chain's latest hash also leaves the database: the audit page shows it, the verify command prints it, and the core writes it to its log once a day.

P-83, docs/proposals/control-plane.md, not decided.