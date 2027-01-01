---
title: The pl-treasury-bonds connector must book maturities as it books coupons.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-135#3
approved_by: author, 2027-01-01
approval_ref: 'the author''s answer in the session of 2027-01-01: yes, replace only the name in the firm requirements that name the connector, and nothing else of them'
semantic_text: The pl-treasury-bonds connector must book maturities as it books coupons.
origin:
  kind: import
  ref: design-decisions:D-135#3
  approved_by: author, 2027-01-01
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-60A3E8B9D8A9F859
    claim_text: The pl-treasury-bonds connector must book maturities as it books coupons
    role: normative
    status: modeled
    span:
      start: 0
      end: 72
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b417e830d944cd740362e813d36b0d34f4caa461ce9d04414d6b634e8172aa00
logic_claims:
  - CLAIM-60A3E8B9D8A9F859
id: REQ-pl-treasury-bonds-books-maturities
type: req
---
The pl-treasury-bonds connector must book maturities as it books coupons.

## Context

The author decided it on 2026-11-01, after reviewing accounts, bond payouts and read access. D-117 has the pl-treasury-bonds connector deliver coupons computed with the Polish pack's bond rules (REQ-treasurybonds-delivers-coupons), so the core holds no bond logic; maturities follow the same path. No end-to-end test proves it yet, so its evidence floor is asserted.

## Why this changed

On 2027-01-01 the author named the connector for the country whose bonds it serves (D-318), so the plugin and its institution are called pl-treasury-bonds. Only the name differs from the earlier requirement.

## Source

> Each hand-entered bond account has a payout setting matching the option the bond registry offers: coupons and maturities stay as the account's cash, or are paid out. When they are paid out, each is booked as interest or a redemption and then a withdrawal of the same amount, so the account's cash matches the registry and the payout still counts as return. The pl-treasury-bonds connector books maturities as it books coupons.

OpenFief author decisions (docs/DESIGN.md, section 3.3), design-decisions:D-135#3