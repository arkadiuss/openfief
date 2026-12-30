---
title: Given an import that has booked into an account and not committed, when the owner deletes the account, then the deletion waits and is refused; the other way round the import is refused
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:32.859Z'
id: SCEN-ledger-account-removal-race
type: scenario
---
Given an import that has inserted a version and not committed, when the owner deletes the account, then the deletion waits for it and is refused once it commits. Given a deletion that has not committed, when an import books into the account, then it waits and fails with an unknown account, and nothing of it is stored.