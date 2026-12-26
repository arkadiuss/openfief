---
title: A fief's page shows the value its drawdown limit is checked by
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-246
  - decision:D-278
semantic_text: A fief's page must show the value that the fief's drawdown limit is checked by with the day of its oldest price, apart from the value that raises the peak, and must say in words why the value isn't known when it isn't.
rationale: The limit is checked by the latest closes however old they are, and a page without a value would look as if nothing checked it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2be7adf919e0672be4580a576e6d17fb31259b44336c8fcc9a058aee2a399824
semantic_inventory:
  - claim_key: CLAIM-0F9BF25733DF27A5
    claim_text: A fief's page must show the value that the fief's drawdown limit is checked by with the day of its oldest price, apart from the value that raises the peak, and must say in words why the value isn't known when it isn't
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 217
    subjects:
      - ui.fief_worth
logic_claims:
  - CLAIM-0F9BF25733DF27A5
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T04:59:05.356Z'
id: REQ-ui-fief-value-by-latest
type: req
---
A fief's page must show the value that the fief's drawdown limit is checked by with the day of its oldest price, apart from the value that raises the peak, and must say in words why the value isn't known when it isn't.

## Context

The limit is checked by the latest closes however old they are, and a page without a value would look as if nothing checked it. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26