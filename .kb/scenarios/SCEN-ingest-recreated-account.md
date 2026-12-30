---
title: Given a deleted account, when the owner creates one with its name and enters the same lot, then only the new account and its lot show
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:39.758Z'
id: SCEN-ingest-recreated-account
type: scenario
---
Given an account that was deleted with its history kept, when the owner creates an account with the same name and enters the same bond lot, then the account has an ID of its own, the lot is booked in it and nothing of the deleted account shows. Given an account deleted while its settings change, a connector is bound or a broker account is remapped, then that change fails as for an unknown account and nothing of it is stored.