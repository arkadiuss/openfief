---
title: An entry of a model-openai instance may set its reasoning to off, low, medium or high on any server and may pin its model to hosts, in order and with no fallback, on OpenRouter only.
status: open
firmness: default
semantic_text: An entry of a model-openai instance may set its reasoning to off, low, medium or high on any server and may pin its model to hosts, in order and with no fallback, on OpenRouter only.
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 877e19a10e07427258886a8c9171aa7de7b22dc0840cc20a57b9d14a1af403b8
semantic_inventory:
  - claim_key: CLAIM-72C3327B567CC5BD
    claim_text: An entry of a model-openai instance may set its reasoning to off, low, medium or high on any server and may pin its model to hosts, in order and with no fallback, on OpenRouter only
    role: descriptive
    status: missing
    span:
      start: 0
      end: 181
    subjects:
      - models.entry_request_options
logic_claims:
  - CLAIM-72C3327B567CC5BD
id: REQ-models-entry-hosts-reasoning
type: req
tags:
  - models
rationale: 'The plugin sends each option only with that entry''s requests. OpenRouter gets its own reasoning member; any other server gets OpenAI''s reasoning_effort, with none for off, which Ollama reads too. Reasoning was OpenRouter''s alone until the author found that a local model spent every output token of a question on hidden thinking and that nothing in the config could stop it. Hosts stay OpenRouter''s: other servers refuse the member, so a config that sets them there is refused at start. The demo''s model is pinned to one host because the eval passed on that host only (D-207, D-221).'
---
An entry of a model-openai instance may set its reasoning to off, low, medium or high on any server and may pin its model to hosts, in order and with no fallback, on OpenRouter only.

## Context

The plugin sends each option only with that entry's requests. OpenRouter gets its own reasoning member; any other server gets OpenAI's reasoning_effort, with none for off, which Ollama reads too. Reasoning was OpenRouter's alone until the author found that a local model spent every output token of a question on hidden thinking and that nothing in the config could stop it. Hosts stay OpenRouter's: other servers refuse the member, so a config that sets them there is refused at start. The demo's model is pinned to one host because the eval passed on that host only (D-207, D-221).

## Source

The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29.