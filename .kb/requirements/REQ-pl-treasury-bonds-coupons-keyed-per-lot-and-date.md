---
title: The pl-treasury-bonds connector must key each coupon it books per lot and coupon date, so a sync stays idempotent.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-143#4
approved_by: author, 2027-01-01
approval_ref: 'the author''s answer in the session of 2027-01-01: yes, replace only the name in the firm requirements that name the connector, and nothing else of them'
semantic_text: The pl-treasury-bonds connector must key each coupon it books per lot and coupon date, so a sync stays idempotent.
origin:
  kind: import
  ref: design-decisions:D-143#4
  approved_by: author, 2027-01-01
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-A07E1D7B12DDC88A
    claim_text: The pl-treasury-bonds connector must key each coupon it books per lot and coupon date, so a sync stays idempotent
    role: normative
    status: modeled
    span:
      start: 0
      end: 113
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 038afb790f6b59f0398b0ae24cfc5af9c632b7805bec4fcbfb907479ac1cbcfc
logic_claims:
  - CLAIM-A07E1D7B12DDC88A
id: REQ-pl-treasury-bonds-coupons-keyed-per-lot-and-date
type: req
---
The pl-treasury-bonds connector must key each coupon it books per lot and coupon date, so a sync stays idempotent.

## Context

The author recorded it on 2026-11-01, answering the implementation's question #35. D-18 makes re-imports idempotent, keyed by source plus the institution's own ID; booking every coupon since purchase on each sync relies on that key. No end-to-end test proves it yet, so its evidence floor is asserted.

## Why this changed

On 2027-01-01 the author named the connector for the country whose bonds it serves (D-318), so the plugin and its institution are called pl-treasury-bonds. Only the name differs from the earlier requirement.

## Source

> Besides the holdings and open lots, a sync request carries each bound account's tax wrapper and the stored terms of the bond series among its lots. The pl-treasury-bonds connector books every coupon due since each lot's purchase on every sync, keyed per lot and coupon date, so a sync stays idempotent and a lot entered late gets its earlier coupons.

OpenFief author decisions (docs/DESIGN.md, section 3.3), design-decisions:D-143#4