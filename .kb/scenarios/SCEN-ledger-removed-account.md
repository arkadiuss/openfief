---
title: Given an account whose only lot was deleted, when the owner deletes the account, then no list names it and its versions are still stored
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:25.798Z'
id: SCEN-ledger-removed-account
type: scenario
---
Given an account whose transactions were all deleted and that a balance assertion was checked on, when the owner deletes it, then the accounts, the recorded changes and every query leave it out, its versions and checks are still stored, and the whole-log check counts them as those of a removed account. Given an account with one current transaction, then it is refused with the number of its transactions.