---
title: The pl-treasury-bonds connector plugin must map bond lots the core hands it into the account its config names, serve only the core, reach only GUS's public API and NBP's published archive, and answer a sync with the index readings after its watermark.
status: open
text_ref: docs/DESIGN.md#D-9
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-design-md-d-9
  - lane:strict
semantic_text: The pl-treasury-bonds connector plugin must map bond lots the core hands it into the account its config names, serve only the core, reach only GUS's public API and NBP's published archive, and answer a sync with the index readings after its watermark.
logic_claims:
  - CLAIM-843D38DD1DE70DE5
semantic_clauses:
  - The pl-treasury-bonds connector plugin must map bond lots the core hands it into the account its config names, serve only the core, reach only GUS's public API and NBP's published archive, and answer a sync with the index readings after its watermark.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2d98725a54d633b51d3a4a2dfe33408d653e7b0a535e420ad1c1e850dbef02be
semantic_inventory:
  - claim_key: CLAIM-843D38DD1DE70DE5
    claim_text: The pl-treasury-bonds connector plugin must map bond lots the core hands it into the account its config names, serve only the core, reach only GUS's public API and NBP's published archive, and answer a sync with the index readings after its watermark
    role: normative
    status: modeled
    span:
      start: 0
      end: 250
origin:
  kind: agent
  recorded_at: '2026-10-29T01:14:49.088Z'
id: REQ-plugins-treasury-bonds-connector
type: req
---
The pl-treasury-bonds connector plugin must map bond lots the core hands it into the account its config names, serve only the core, reach only GUS's public API and NBP's published archive, and answer a sync with the index readings after its watermark.

## Context

D-9 and GR-3 call for a treasury bonds connector; D-49 says the core hands manual entries to it; D-48 gives each instance its own config, so one instance serves one account. Neither the registry nor the bank offers an API (R-5), so lots are entered by hand; CPI and the reference rate are public, so the plugin needs egress but no secret. Modeled by Claude Code for the bond indices task; the author has not reviewed it yet.

## Source

> **[D-9]** M0 data paths: XTB through uploaded xStation export files; treasury bonds through manual lot entry (series, quantity, purchase date) with valuation computed; an import of the bond service's own export is added if one exists (OQ-22).

docs/DESIGN.md#D-9