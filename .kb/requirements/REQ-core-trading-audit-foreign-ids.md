---
title: An ID somebody else chose puts no text in the audit log
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
semantic_text: An audit entry names a record by a hash of its ID when an agent or a broker chose one that is not a plain ID.
rationale: An agent names its intents, so an ID could carry a sentence into a log without free text, or keep the entry and with it the change from being made.
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:54:33.654Z'
semantic_inventory:
  - claim_key: CLAIM-8852C33000B632C4
    claim_text: An audit entry names a record by a hash of its ID when an agent or a broker chose one that is not a plain ID
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 108
    subjects:
      - core.trading_entry_foreign_id
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d64af01a6e0c0162b6584acff6f7476b43192de3be61cedaae7015008834ad09
logic_claims:
  - CLAIM-8852C33000B632C4
id: REQ-core-trading-audit-foreign-ids
type: req
---
An audit entry names a record by a hash of its ID when an agent or a broker chose one that is not a plain ID.

## Context

An agent names its intents, so an ID could carry a sentence into a log without free text, or keep the entry and with it the change from being made.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name.

docs/DESIGN.md, section 4, D-250