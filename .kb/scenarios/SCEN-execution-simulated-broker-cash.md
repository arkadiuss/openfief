---
title: Given a waiting buy and a fee of 5 PLN, when units are sold one hundredth at a time, then the sales stop before they spend what the buy holds
status: active
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:04.983Z'
id: SCEN-execution-simulated-broker-cash
type: scenario
---
Given an account with 42 PLN that no order holds, when it sells 0.01 units at a limit of 1 PLN again and again, each bringing less than its fee, then the ninth sale is the last one taken, and once the waiting buy fills the cash is above zero. Given made-up orders on made-up days, then no account ever owes anything. Given an order, a price or an account's terms with a number of 33 characters, then it is refused; with 32, what the account comes to is one the gateway reads.

Amounts and instruments are synthetic.