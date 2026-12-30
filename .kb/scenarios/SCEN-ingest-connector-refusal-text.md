---
title: Given a file whose reading fails with an error that quotes a row, when the owner uploads it, then the connector answers with a written sentence and nothing of the row
status: active
origin:
  kind: agent
  ref: Author's message of 2026-12-29 after the first real deployment, that errors be typed and their messages better everywhere, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T22:38:43.494Z'
id: SCEN-ingest-connector-refusal-text
type: scenario
---
Given a file or a bond lot whose reading fails with a wrapped error that quotes an amount, an ISIN and an account number (synthetic), when the connector refuses it, then its message is the sentence written for that error, or the connector's general one, and holds nothing of the error. Given a connector whose reason holds such values, then the owner reads the reason and no log line holds it.