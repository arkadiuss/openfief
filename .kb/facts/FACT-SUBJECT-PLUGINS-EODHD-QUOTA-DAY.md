---
title: 'Subject: how eodhd shares a day''s quota between its syncs'
status: active
fact_kind: subject
subject_key: plugins.eodhd_quota_day
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:37:46.543Z'
id: FACT-SUBJECT-PLUGINS-EODHD-QUOTA-DAY
type: fact
---
The eodhd plugin's split of the requests EODHD allows in one day, midnight to midnight GMT, over all the syncs of that day: what a sync may spend on instruments and indices the owner neither holds nor targets, and what it leaves for later syncs. It includes how the plugin learns what is left and how many syncs still come. It is not the order within one sync, nor what a refusal ends (plugins.eodhd_quota).