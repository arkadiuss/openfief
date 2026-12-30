---
title: Given an account an import booked into, when the owner deletes it, then neither the activity nor an attention item names it
status: active
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:55.399Z'
id: SCEN-views-deleted-account
type: scenario
---
Given import batches, sync attempts and attention items that name a deleted account beside a stored one, when the owner reads the activity, the sync attempts and the items, then only the stored account is named.