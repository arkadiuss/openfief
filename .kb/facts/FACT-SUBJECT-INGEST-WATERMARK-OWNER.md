---
title: 'Subject: whom a market-data connector''s watermark belongs to'
status: active
fact_kind: subject
subject_key: ingest.watermark_owner
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25
  recorded_at: '2026-12-25T22:08:35.021Z'
id: FACT-SUBJECT-INGEST-WATERMARK-OWNER
type: fact
---
Which plugin may get the watermark kept for a market-data connector's instance: the plugin that returned it, known by the repository and signer of its image, together with what its grant approved it to know then. It is about the watermark as a whole, never what is in it, which only the plugin reads. It is not whether an instance's state survives an uninstall, which D-58 settles for every connector.