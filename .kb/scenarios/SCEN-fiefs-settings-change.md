---
title: Given an approved fief, when the owner changes its settings, then loosening any needs an approval and a drawdown limit narrowed past its fall suspends it
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:12.798Z'
id: SCEN-fiefs-settings-change
type: scenario
---
Given an active fief, when its drawdown limit is widened, its ceiling raised or its gains go from sweep to compound, alone or with another setting tightened, then the change is refused with ErrApprovalNeeded without a passkey approval; when each is only tightened, then it needs none; when the limit is narrowed from 20% to 10% with a peak of 1,000 PLN, then at 900.01 PLN the fief stays active and at 900 PLN or less it is suspended for the drawdown limit; a ceiling below the 5,300 PLN lease that compounding raised is refused; no change of settings moves the lease. Given a fief suspended by a kill, when a setting is tightened, a drawdown limit narrowed past its fall included, then it takes no approval and stays suspended by the kill; when one is loosened, then it is refused with ErrNotActive, approved or not, and a reactivation sets its mode and settings, looser ones too, with one approval.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.