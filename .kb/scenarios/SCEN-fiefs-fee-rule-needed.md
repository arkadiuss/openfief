---
title: Given a proposed fief on an account without a trading connection, when it is approved, then the account's fee rule must be set
status: active
origin:
  kind: agent
  ref: D-291, D-247 and D-236 of docs/DESIGN.md with the author's answers of 2026-12-26 and 2026-12-27 on fees past the owner's fee rule, as the coordinator session relayed them
  recorded_at: '2026-12-30T13:16:35.196Z'
id: SCEN-fiefs-fee-rule-needed
type: scenario
---
Given a proposed fief for an account without a trading connection, when the owner approves it with no fee rule on the account, then it is refused by the rule fee_rule and stays proposed; with a rule whose minimum is in USD and a lease in PLN it is refused by fee_rule_currency; while the rule can't be read it is refused with a reason, so the request waits; once the owner set a rule of zeros it is approved; and with a 0.38% rule of at least 5 PLN an order worth 30 PLN is estimated to cost 5 PLN and one worth 3,000 PLN 11.40 PLN.