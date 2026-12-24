---
title: Given a sleeve with one, several or no account, when a fief is proposed and approved, then it names the one the owner approved for good, or is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:48:22.538Z'
id: SCEN-fiefs-account-named-for-good
type: scenario
---
Given a sleeve with two accounts with a trading connection and one without, when a fief is proposed with no account, then it names none, the approval form learns the only one that takes manual and has to ask for any other mode, and an approval with no account, another sleeve's or one that doesn't allow the mode is refused; approved on one of them, the same approval naming another is refused, and so is another account after a kill voided the approval, also by the database. Given a sleeve with one account, then the proposal names none yet, a trading account added before the approval can still be approved, and with no account the proposal is refused. Given stored fiefs without an account, when the schema is migrated, then a proposed and a closed one stay without, and an active one makes the migration fail and change nothing.

Amounts and instruments are synthetic.