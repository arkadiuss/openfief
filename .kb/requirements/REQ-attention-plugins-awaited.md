---
title: Attention checks wait for the installed plugins at a start
status: open
firmness: exploratory
tags:
  - attention
semantic_text: An attention check that cannot tell for want of the installed plugins must be left undecided, and logged as no failure, for the first five minutes after the core starts, and after that its failure must be logged with its cause.
rationale: The core runs the checks from its start, before it has read the installed plugins, and warned at every start. Five minutes is what the fiefs' checks already allow. This requirement is exploratory, for the author to confirm or change.
origin:
  kind: agent
  ref: The review of alpha.4 found a warning of an unclassified error at every start of the core, from checks that ran before the installed plugins were read
  recorded_at: '2027-01-01T21:22:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-8587A7988ADAAB39
    claim_text: An attention check that cannot tell for want of the installed plugins must be left undecided, and logged as no failure, for the first five minutes after the core starts, and after that its failure must be logged with its cause
    role: normative
    status: missing
    span:
      start: 0
      end: 226
    subjects:
      - FACT-attention-plugins-awaited
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e372bc239039f35a5976f842cf4303e1e2f2fc318206a147879e60a313c471c7
logic_claims:
  - CLAIM-8587A7988ADAAB39
id: REQ-attention-plugins-awaited
type: req
---
An attention check that cannot tell for want of the installed plugins must be left undecided, and logged as no failure, for the first five minutes after the core starts, and after that its failure must be logged with its cause.

## Context

The core runs the checks from its start, before it has read the installed plugins, and warned at every start. Five minutes is what the fiefs' checks already allow. This requirement is exploratory, for the author to confirm or change.

## Source

The review of alpha.4 found a warning of an unclassified error at every start of the core, from checks that ran before the installed plugins were read.