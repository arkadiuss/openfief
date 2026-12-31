---
title: The overview must open with one sentence of status and the Ask box, then the value with its three figures, one chart card, the top of the Inbox with its actions, the accounts grouped by sleeve, and recent activity of imports, syncs, coupons and corrections; while accounts exist and none has data, the list of accounts with their next steps takes the place of the value and the chart.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-193#2
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, firm, to the sentence added to D-193, word for word'
semantic_text: The overview must open with one sentence of status and the Ask box, then the value with its three figures, one chart card, the top of the Inbox with its actions, the accounts grouped by sleeve, and recent activity of imports, syncs, coupons and corrections; while accounts exist and none has data, the list of accounts with their next steps takes the place of the value and the chart.
origin:
  kind: import
  ref: design-decisions:D-193#2
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T16:16:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-0AF04E0FFA16E4AC
    claim_text: The overview must open with one sentence of status and the Ask box, then the value with its three figures, one chart card, the top of the Inbox with its actions, the accounts grouped by sleeve, and recent activity of imports, syncs, coupons and corrections
    role: normative
    status: modeled
    span:
      start: 0
      end: 256
    subjects:
      - ui.overview
  - claim_key: CLAIM-F3A4B183652A21C9
    claim_text: while accounts exist and none has data, the list of accounts with their next steps takes the place of the value and the chart
    role: descriptive
    status: modeled
    span:
      start: 258
      end: 383
    subjects:
      - ui.overview
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4909949457fa467caed5cf19d884b90b5793cd27102046a0432f366cfaf2c8a8
logic_claims:
  - CLAIM-0AF04E0FFA16E4AC
  - CLAIM-F3A4B183652A21C9
id: REQ-decision-d193-2-overview-and-next-steps
type: req
---
The overview must open with one sentence of status and the Ask box, then the value with its three figures, one chart card, the top of the Inbox with its actions, the accounts grouped by sleeve, and recent activity of imports, syncs, coupons and corrections; while accounts exist and none has data, the list of accounts with their next steps takes the place of the value and the chart.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

On 2026-12-31 the author added the last sentence to D-193. D-314 already said that the overview lists each account with its next step while none has data, in place of the total and the charts, so the two decisions contradicted each other for an install that has accounts but nothing in them yet.

## Source

> **[D-193]** The overview opens with one sentence of status (the date everything is valued through, what needs the owner, any failing sync) and the Ask box, then the value with its three figures, one chart card that switches between value, performance and allocation, the top of the Inbox with its actions, the accounts grouped by sleeve, and recent activity: imports, syncs, coupons and corrections. While accounts exist and none has data, the list of accounts with their next steps takes the place of the value and the chart (D-314).

docs/DESIGN.md, D-193.