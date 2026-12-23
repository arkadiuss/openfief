---
title: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all and two minutes, each a configurable limit with these defaults.
status: open
origin:
  kind: agent
  ref: EV1 brief from the author's M2 corrections and D-208, 2026-11-13
  recorded_at: '2026-11-13T20:00:54.006Z'
firmness: default
semantic_text: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all and two minutes, each a configurable limit with these defaults.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4ce31c21399402a34b96944eb0e336b408ce58b7ccc5c3edc0218e8fce2946f0
semantic_inventory:
  - claim_key: CLAIM-8860A60F12348B61
    claim_text: One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all and two minutes, each a configurable limit with these defaults
    role: descriptive
    status: missing
    span:
      start: 0
      end: 209
logic_claims:
  - CLAIM-8860A60F12348B61
id: REQ-ui-ask-model-loop-limits
type: req
---
One question the Ask box sends a model runs at most five rounds that may call tools and one last without, ten tool calls, 800 output tokens in all and two minutes, each a configurable limit with these defaults.

## Context

D-208 bounds a question; the EV1 cases assume these limits. The author asked for them as configuration with D-208's defaults. Since D-231 the core runs the loop and enforces them, so they are the core's flags (--ask-tool-rounds, --ask-tool-calls, --ask-output-tokens, --ask-deadline) and no longer the UI plugin's config.

## Source

> EV1 brief from the author's M2 corrections and D-208, 2026-11-13