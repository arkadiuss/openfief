---
title: Given an open item of an account, when the owner deletes the account, then the next sweep resolves the item
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:47.460Z'
id: SCEN-attention-deleted-account
type: scenario
---
Given open and acknowledged items of an account, when the owner deletes the account and a sweep runs, then these items are resolved and those of other accounts and of none are left. Given that the accounts can't be read, then the sweep ends no item for it.