---
title: The newest of an order's confirmations holds, by the broker's time where it gives one and by the receive sequence otherwise
status: open
semantic_text: Every confirmation of an order's cancel carries a reference, a receive sequence of its own and the broker's time where the broker gives one; between two with a time the later one is the newer, between two without or at the same time the one received later, and when only some have a time the newest of each kind are compared by their receive sequence; only one newer than every recorded one is taken and it is recorded even when its quantity is the same, a recorded one delivered again changes nothing, and an older one not recorded is refused with a typed error and changes nothing.
tags:
  - control-plane
  - proposal:P-82
firmness: exploratory
origin:
  kind: agent
  ref: Proposals P-82 and P-85 in docs/proposals/control-plane.md (commit e175d54f), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:49:49.320Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2256bc0f280dc66760be298a5f3a8218ad20b3cab490ee335cfd8abd577933a5
semantic_inventory:
  - claim_key: CLAIM-498C1ECC0C0BAA7F
    claim_text: Every confirmation of an order's cancel carries a reference, a receive sequence of its own and the broker's time where the broker gives one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 139
    subjects:
      - execution.newest_confirmation
  - claim_key: CLAIM-47F0BA016B537B17
    claim_text: between two with a time the later one is the newer, between two without or at the same time the one received later, and when only some have a time the newest of each kind are compared by their receive sequence
    role: normative
    status: missing
    span:
      start: 141
      end: 350
    subjects:
      - execution.newest_confirmation
  - claim_key: CLAIM-D2C12EE488565F12
    claim_text: only one newer than every recorded one is taken and it is recorded even when its quantity is the same, a recorded one delivered again changes nothing, and an older one not recorded is refused with a typed error and changes nothing
    role: normative
    status: missing
    span:
      start: 352
      end: 582
    subjects:
      - execution.newest_confirmation
logic_claims:
  - CLAIM-498C1ECC0C0BAA7F
  - CLAIM-47F0BA016B537B17
  - CLAIM-D2C12EE488565F12
id: REQ-execution-newest-confirmation
type: req
---
Every confirmation of an order's cancel carries a reference, a receive sequence of its own and the broker's time where the broker gives one; between two with a time the later one is the newer, between two without or at the same time the one received later, and when only some have a time the newest of each kind are compared by their receive sequence; only one newer than every recorded one is taken and it is recorded even when its quantity is the same, a recorded one delivered again changes nothing, and an older one not recorded is refused with a typed error and changes nothing.

## Context

Reason not stated beyond the texts quoted below.

## Source

> An order the broker over-reports. A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit and its reservation open (D-249). A later confirmation from the broker for the same order corrects an earlier one: down to no less than what has been booked, up to no more than the order. Each correction is kept as its own record and audited. An older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If none comes, nothing is released on a timer. Reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest and is the owner's audited action. Settling is the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked, as any fill is.

P-82, docs/DESIGN.md and docs/proposals/control-plane.md.