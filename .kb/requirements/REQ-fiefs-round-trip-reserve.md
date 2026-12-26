---
title: A buy reserves at least the fee schedule's fee for buying its units and the exit fee of selling them, held per holding until they are sold, so a fief never reaches its whole lease without its exit covered
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
semantic_text: A buy reserves, besides its notional, its own fee, the larger of the agent's estimate and the fee schedule's fee for buying its units at its limit, since the agent's estimate is a label and never lowers a control; it reserves the fee schedule's fee for selling the units it buys at its limit; units a fill buys past those its reservation still held reserve theirs when the fill is booked, at the larger of the limit and the fill's price, even past the lease, or the broker's own fee for the fill with a fee_not_checked breach when the fee schedule fails; as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units; a sale claims its units' pro rata share, rounded up to the currency's smallest unit as a fee is and never more than the reserve, which pays the sale's fee first and is released as the units are sold; every other share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered.
origin:
  kind: agent
  ref: Design session ruling (e) on reserving the round trip, with its refinements on breaches, on proposals P-13 and P-24 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T04:30:59.349Z'
semantic_inventory:
  - claim_key: CLAIM-6E75BD533EB87D79
    claim_text: A buy reserves, besides its notional, its own fee, the larger of the agent's estimate and the fee schedule's fee for buying its units at its limit, since the agent's estimate is a label and never lowers a control
    role: descriptive
    status: missing
    span:
      start: 0
      end: 212
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-387863868C67AF10
    claim_text: it reserves the fee schedule's fee for selling the units it buys at its limit
    role: descriptive
    status: missing
    span:
      start: 214
      end: 291
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-90A06C163AB9DC51
    claim_text: units a fill buys past those its reservation still held reserve theirs when the fill is booked, at the larger of the limit and the fill's price, even past the lease, or the broker's own fee for the fill with a fee_not_checked breach when the fee schedule fails
    role: normative
    status: ontology_gap
    span:
      start: 293
      end: 553
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-3CAD448F062B1646
    claim_text: as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units
    role: descriptive
    status: missing
    span:
      start: 555
      end: 676
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-11730F78557CDB67
    claim_text: a sale claims its units' pro rata share, rounded up to the currency's smallest unit as a fee is and never more than the reserve, which pays the sale's fee first and is released as the units are sold
    role: descriptive
    status: missing
    span:
      start: 678
      end: 876
    subjects:
      - fiefs.round_trip_reserve
  - claim_key: CLAIM-4121980FFB7B408B
    claim_text: every other share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered
    role: descriptive
    status: missing
    span:
      start: 878
      end: 1106
    subjects:
      - fiefs.round_trip_reserve
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3075ab800adee9588206b40fba7e6012dc915fc8fe2ebd1e0733a2c1b65da87b
logic_claims:
  - CLAIM-6E75BD533EB87D79
  - CLAIM-387863868C67AF10
  - CLAIM-90A06C163AB9DC51
  - CLAIM-3CAD448F062B1646
  - CLAIM-11730F78557CDB67
  - CLAIM-4121980FFB7B408B
rationale: Reason not stated
id: REQ-fiefs-round-trip-reserve
type: req
---
A buy reserves, besides its notional, its own fee, the larger of the agent's estimate and the fee schedule's fee for buying its units at its limit, since the agent's estimate is a label and never lowers a control; it reserves the fee schedule's fee for selling the units it buys at its limit; units a fill buys past those its reservation still held reserve theirs when the fill is booked, at the larger of the limit and the fill's price, even past the lease, or the broker's own fee for the fill with a fee_not_checked breach when the fee schedule fails; as the buy fills, that exit-fee reserve moves to the holding and stays in the fief's usage while the fief holds the units; a sale claims its units' pro rata share, rounded up to the currency's smallest unit as a fee is and never more than the reserve, which pays the sale's fee first and is released as the units are sold; every other share is rounded down once to 8 decimal places with the remainder left exactly in the holding, so the exit-fee reserve never leaks or goes negative, and a fief whose usage reaches its lease still has its exit covered.

## Context

Reason not stated

## Source

> A buy reserves its own fee plus the estimated exit fee, from a fee schedule. The exit-fee reserve stays in usage while the fief holds the units, held per holding, released pro rata as units are sold, rounded once at stated places and mode with an exact remainder, so it never leaks or goes negative.
>
> At fill, a sale's fee is paid from the exit reserve first, then from the sell's own reservation.

Design session ruling (e) on reserving the round trip and its two refinements on breaches, 2026-12-23, as the coordinator session relayed them.

> Buys get the fee floor. A buy reserves max(the agent's estimate, the schedule's fee for its units at its limit) for its own fee, plus the schedule's exit fee. The agent's estimate is a label, and labels never lower a control. A buy's past_reservation within the schedule is again only a bug signal.

Design session ruling on the buy's fee floor, 2026-12-23, as the coordinator session relayed it, pending the author's decision.