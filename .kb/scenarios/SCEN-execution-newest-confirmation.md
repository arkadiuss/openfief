---
title: Given an order's cancel confirmed more than once, when the confirmations arrive out of order, then the newest holds and none is dropped unsaid
status: active
origin:
  kind: agent
  ref: Proposals P-82 and P-85 in docs/proposals/control-plane.md (commit e175d54f), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:49:45.544Z'
id: SCEN-execution-newest-confirmation
type: scenario
---
Given an order of 10 units whose cancel confirmed 6 filled with 2 booked, when later confirmations come with a broker's time, then the one with the later time holds whatever order they were received in, and at the same time the one received later; when none has a time, then the one received later holds; when only one of two has, then the one received later holds, and an old broker's time received after one with no time stays older than a newer time recorded before; the first or the last confirmation delivered again, under another receive sequence, changes nothing; an older one not seen before is refused with ErrStaleConfirmation and changes nothing; a new one back to 6 is taken; a newer one of the same quantity is recorded, and an older one after it is refused; and one without a reference or a receive sequence, or with the sequence of another, is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.