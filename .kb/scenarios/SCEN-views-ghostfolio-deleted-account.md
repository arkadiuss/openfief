---
title: Given a synced account, when it is gone from the record, then the next sync leaves its Ghostfolio account empty
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:47:02.999Z'
id: SCEN-views-ghostfolio-deleted-account
type: scenario
---
Given an account the view created in Ghostfolio with activities and a cash balance, when the record no longer has the account and the view syncs, then its activities are deleted and its balance is zero, while an account of the user with a similar name is left as it is.