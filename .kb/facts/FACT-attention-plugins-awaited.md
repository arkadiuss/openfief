---
title: Attention checks wait for the installed plugins at a start
status: active
fact_kind: subject
subject_key: FACT-attention-plugins-awaited
origin:
  kind: agent
  ref: The review of alpha.4 found a warning of an unclassified error at every start of the core, from checks that ran before the installed plugins were read
  recorded_at: '2027-01-01T21:22:50.000Z'
id: FACT-attention-plugins-awaited
type: fact
---
An attention check that cannot tell for want of the installed plugins must be left undecided, and logged as no failure, for the first five minutes after the core starts, and after that its failure must be logged with its cause.