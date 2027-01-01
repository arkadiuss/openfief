---
title: The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once.
status: open
text_ref: docs/DESIGN.md#D-135
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-design-md-d-135
  - lane:strict
semantic_text: The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once.
logic_claims:
  - CLAIM-BFD06C525C565366
semantic_clauses:
  - The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6513266575fddfeb34d7438a175a97f45f9611e6ec9157bf9c771b35f4479e01
semantic_inventory:
  - claim_key: CLAIM-BFD06C525C565366
    claim_text: The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once
    role: normative
    status: modeled
    span:
      start: 0
      end: 288
origin:
  kind: agent
  recorded_at: '2026-11-01T07:45:24.404Z'
id: REQ-treasurybonds-maturity-redemption
type: req
---
The pl-treasury-bonds connector must book each open lot that matured on or before today as a redemption on its maturity date at the redemption value the Polish pack gives it, with Belka tax on its interest and purchase discount by the account's wrapper, keyed per lot so it is booked once.

## Context

D-135: the connector books maturities as it books coupons. The last period's interest of a coupon series comes with the redemption; D-100 taxes the exchange discount with the interest. Recorded by the implementation agent of impl/bond-payouts; default firmness, not reviewed by the author yet.

## Source

> Each hand-entered bond account has a payout setting matching the option the bond registry offers: coupons and maturities stay as the account's cash, or are paid out. When they are paid out, each is booked as interest or a redemption and then a withdrawal of the same amount, so the account's cash matches the registry and the payout still counts as return. The pl-treasury-bonds connector books maturities as it books coupons.

docs/DESIGN.md#D-135