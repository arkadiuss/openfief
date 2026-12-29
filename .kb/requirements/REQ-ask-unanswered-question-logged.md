---
title: The core must log a question that the model was asked and did not answer with its outcome, its calls and its output tokens, and nothing of its text.
status: open
firmness: exploratory
tags:
  - ask
  - privacy
semantic_text: The core must log a question that the model was asked and did not answer with its outcome, its calls and its output tokens, and nothing of its text.
rationale: Each call of such a question can succeed on its own, so the calls' own entries read as if it had been answered.
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
semantic_inventory:
  - claim_key: CLAIM-AE1166EA8A610D16
    claim_text: The core must log a question that the model was asked and did not answer with its outcome, its calls and its output tokens, and nothing of its text
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 147
    subjects:
      - ask.unanswered_question_log
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d121720c0466cdfbb85e567af270659a703e0756a1e0e4e6e1b2085d5afc486d
logic_claims:
  - CLAIM-AE1166EA8A610D16
id: REQ-ask-unanswered-question-logged
type: req
---
The core must log a question that the model was asked and did not answer with its outcome, its calls and its output tokens, and nothing of its text.

## Context

Each call of such a question can succeed on its own, so the calls' own entries read as if it had been answered.

## Source

The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29.