---
title: The Ghostfolio account of a deleted account is emptied
status: open
firmness: default
tags:
  - views
  - ghostfolio
  - decision:D-120
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:47:05.438Z'
rationale: The account disappears from every page, total and list.
semantic_text: The Ghostfolio view must delete the activities and zero the cash balances of an owned account whose account the record no longer has; the Ghostfolio view must leave alone every account whose ID it did not derive itself.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 75a91c466d1ebb464c90b6d014410ba5812bc492a30f8ceb5d47552e8590bc0d
semantic_inventory:
  - claim_key: CLAIM-C28E80F3698FF9AD
    claim_text: The Ghostfolio view must delete the activities and zero the cash balances of an owned account whose account the record no longer has
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 132
    subjects:
      - views.ghostfolio_leftover_account
  - claim_key: CLAIM-CAC6694838690389
    claim_text: the Ghostfolio view must leave alone every account whose ID it did not derive itself
    role: normative
    status: ontology_gap
    span:
      start: 134
      end: 218
    subjects:
      - views.ghostfolio_leftover_account
logic_claims:
  - CLAIM-C28E80F3698FF9AD
  - CLAIM-CAC6694838690389
id: REQ-views-ghostfolio-deleted-account-emptied
type: req
---
The Ghostfolio view must delete the activities and zero the cash balances of an owned account whose account the record no longer has; the Ghostfolio view must leave alone every account whose ID it did not derive itself.

## Context

The coordinator session's brief names Ghostfolio among the places a removed account must leave. The view keeps no list of what it created, so it recognizes an account by the ID it derives.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.