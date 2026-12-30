---
title: Given a manual fief at the end of its lease, when the import shows a fee above the owner's rule, then it goes on and the owner is told
status: active
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:30.318Z'
id: SCEN-fiefs-fee-past-rule
type: scenario
---
Given a manual fief whose lease of 1,010 PLN one buy of 10 units at 100 PLN uses whole, with the account's fee rule at a minimum of 5 PLN, when the import shows the fill with a fee of 9 PLN, or of 5.01 PLN, then the fill is booked with it, the fief stays active past its lease, another buy is rejected, and one item names the order and asks the owner to check the rule; with a fee of 5 PLN there is no item; with a rule of zeros, or while the rule can't be read, a fee of 9 PLN does the same as above the minimum; and the parts that follow one whose fee used the reservation up leave the fief active.