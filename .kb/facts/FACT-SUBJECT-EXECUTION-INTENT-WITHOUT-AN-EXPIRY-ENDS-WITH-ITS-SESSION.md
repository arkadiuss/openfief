---
title: Execution Intent Without An Expiry Ends With Its Session
status: active
fact_kind: subject
subject_key: execution.intent_without_an_expiry_ends_with_its_session
origin:
  kind: agent
  ref: design-decisions:D-306#1
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-EXECUTION-INTENT-WITHOUT-AN-EXPIRY-ENDS-WITH-ITS-SESSION
type: fact
---
What D-306 decides on this: An intent may carry an expiry of its own, and one that carries none expires at the close of the trading session it was meant for, which for an intent sent after the close is the next session.