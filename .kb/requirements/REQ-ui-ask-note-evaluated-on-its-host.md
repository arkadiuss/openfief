---
title: With opinions on, the Ask box's note names the model as not evaluated for opinions unless it passed a full run of the opinions set on the host that served it, which each provider plugin reply says (its base URL and pinned hosts); with opinions off, the note goes by the model's name, whatever the host.
status: open
semantic_text: With opinions on, the Ask box's note names the model as not evaluated for opinions unless it passed a full run of the opinions set on the host that served it, which each provider plugin reply says (its base URL and pinned hosts); with opinions off, the note goes by the model's name, whatever the host.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 59023b3192919563cde496b821f0c8414db734745b856aa0c8db087c129097db
semantic_inventory:
  - claim_key: CLAIM-A2113DD46BB0E39B
    claim_text: With opinions on, the Ask box's note names the model as not evaluated for opinions unless it passed a full run of the opinions set on the host that served it, which each provider plugin reply says (its base URL and pinned hosts)
    role: exception
    status: ontology_gap
    subjects:
      - ui.ask_note_host_key
    span:
      start: 0
      end: 228
  - claim_key: CLAIM-C310BF2DDA03CE26
    claim_text: with opinions off, the note goes by the model's name, whatever the host
    role: descriptive
    status: missing
    subjects:
      - ui.ask_note_host_key
    span:
      start: 230
      end: 301
logic_claims:
  - CLAIM-A2113DD46BB0E39B
  - CLAIM-C310BF2DDA03CE26
rationale: 'D-225 holds the opinions label until the model has passed the opinions eval on its host. D-222 names no host, and the author kept its text: with opinions off the label goes by the model''s name (2026-12-23).'
origin:
  kind: agent
  ref: Host-keyed eval label for opinions (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231; the author chose opinions answers only and the wording, 2026-12-23
  recorded_at: '2026-12-23T16:26:11.629Z'
id: REQ-ui-ask-note-evaluated-on-its-host
type: req
---
With opinions on, the Ask box's note names the model as not evaluated for opinions unless it passed a full run of the opinions set on the host that served it, which each provider plugin reply says (its base URL and pinned hosts); with opinions off, the note goes by the model's name, whatever the host.

## Context

D-225 holds the label until the model has passed the opinions eval on its host, so a pass on another host, a failed run, a pass of the eval's own cases and a reply that does not say where it was served do not count. An eval result with no baseUrl is OpenRouter's. D-222 names a model the eval hasn't covered as not evaluated and names no host: the author kept its text on 2026-12-23, so with opinions off a run on any host covers the model on every host.

## Source

> Host-keyed eval label for opinions (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231; the author chose opinions answers only and the wording, 2026-12-23
