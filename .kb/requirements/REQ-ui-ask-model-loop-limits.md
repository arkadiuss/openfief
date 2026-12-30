---
title: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all, two minutes in all and 45 seconds for one call, each a configurable limit with these defaults.
status: open
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
firmness: default
semantic_text: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all, two minutes in all and 45 seconds for one call, each a configurable limit with these defaults.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 83bb4ee21ffd467c803bdc3ac9dc3ab3cc683c329fddb870de13cc54a9ff61f5
semantic_inventory:
  - claim_key: CLAIM-D50F2BC476868D03
    claim_text: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all, two minutes in all and 45 seconds for one call, each a configurable limit with these defaults
    role: descriptive
    status: missing
    span:
      start: 0
      end: 241
    subjects:
      - ask.question_limits
logic_claims:
  - CLAIM-D50F2BC476868D03
id: REQ-ui-ask-model-loop-limits
type: req
tags:
  - ask
rationale: 'D-208 bounds a question; the EV1 cases assume these limits. Since D-231 the core enforces them, so they are its flags: --ask-tool-rounds, --ask-tool-calls, --ask-output-tokens, --ask-deadline and --ask-call-timeout. The most output tokens leaves room for a model that thinks, and the time of a call can be raised for a model that is loaded on first use.'
---
One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all, two minutes in all and 45 seconds for one call, each a configurable limit with these defaults.

## Context

D-208 bounds a question; the EV1 cases assume these limits. Since D-231 the core enforces them, so they are its flags: --ask-tool-rounds, --ask-tool-calls, --ask-output-tokens, --ask-deadline and --ask-call-timeout. The most output tokens leaves room for a model that thinks, and the time of a call can be raised for a model that is loaded on first use.

## Source

The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29.