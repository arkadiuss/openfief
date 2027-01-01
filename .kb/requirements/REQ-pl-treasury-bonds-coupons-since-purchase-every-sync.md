---
title: On every sync, the pl-treasury-bonds connector must book every coupon due since each lot's purchase.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-143#3
approved_by: author, 2027-01-01
approval_ref: 'the author''s answer in the session of 2027-01-01: yes, replace only the name in the firm requirements that name the connector, and nothing else of them'
semantic_text: On every sync, the pl-treasury-bonds connector must book every coupon due since each lot's purchase.
origin:
  kind: import
  ref: design-decisions:D-143#3
  approved_by: author, 2027-01-01
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-DC8A47772317AF4C
    claim_text: On every sync, the pl-treasury-bonds connector must book every coupon due since each lot's purchase
    role: normative
    status: modeled
    span:
      start: 0
      end: 99
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b28402bac80d192a67c049bac92a23755d35d930275f713bb0ddfdb58781a5f4
logic_claims:
  - CLAIM-DC8A47772317AF4C
id: REQ-pl-treasury-bonds-coupons-since-purchase-every-sync
type: req
---
On every sync, the pl-treasury-bonds connector must book every coupon due since each lot's purchase.

## Why this changed

On 2027-01-01 the author named the connector for the country whose bonds it serves (D-318), so the plugin and its institution are called pl-treasury-bonds. Only the name differs from the earlier requirement.

On 2026-11-01 the author recorded D-143, answering the implementation's question #35: the pl-treasury-bonds connector books every coupon due since each lot's purchase on every sync, keyed per lot and coupon date. The decision gives the reason: a sync stays idempotent and a lot entered late gets its earlier coupons. REQ-treasurybonds-delivers-coupons (D-117) had the connector deliver each coupon that fell due since its last sync, which would never deliver the earlier coupons of a lot entered late, so on 2026-11-02 the design session, for the author, had this requirement replace it, with D-143 as the authorization, and reworded D-117 to match.

## Context

The author recorded it on 2026-11-01, answering the implementation's question #35. The decision gives the reason: a lot entered late gets its earlier coupons. D-117 has the connector deliver coupons as interest, computed with the Polish pack's bond rules from the holdings and open lots its sync request carries, so the core holds no bond logic (REQ-treasurybonds-coupons-as-interest), and D-98 books each lot on its real purchase date. No end-to-end test proves it yet, so its evidence floor is asserted.

## Source

> Besides the holdings and open lots, a sync request carries each bound account's tax wrapper and the stored terms of the bond series among its lots. The pl-treasury-bonds connector books every coupon due since each lot's purchase on every sync, keyed per lot and coupon date, so a sync stays idempotent and a lot entered late gets its earlier coupons.

OpenFief author decisions (docs/DESIGN.md, section 3.3), design-decisions:D-143#3