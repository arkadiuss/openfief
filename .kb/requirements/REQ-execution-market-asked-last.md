---
title: The market is asked only for an intent the other rules allow, and every attempt counts for the rate limit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-243
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-242, D-243, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:21.741Z'
rationale: An agent must not use up the quota of the owner's provider, nor tell it about instruments its fief may not trade.
semantic_text: An intent that its fief's scope, allow-list or rate limit denies is rejected without the owner's market data being asked; every intent an agent sends to a fief that takes intents is counted for the rate limit before anything is asked, whatever becomes of it; an intent sent again under the same ID counts again; intents sent at once are counted one after another; an intent that is approved or routed is checked against the scope and the allow-list before the market data is asked.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9e4ab284344e85652cbf1d1987b7c04828af59db2522b4799f443afd0805f563
semantic_inventory:
  - claim_key: CLAIM-7064B319EEB3F262
    claim_text: An intent that its fief's scope, allow-list or rate limit denies is rejected without the owner's market data being asked
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 120
    subjects:
      - execution.market_asked_last
  - claim_key: CLAIM-0B0E5051A3A05FAA
    claim_text: every intent an agent sends to a fief that takes intents is counted for the rate limit before anything is asked, whatever becomes of it
    role: normative
    status: ontology_gap
    span:
      start: 122
      end: 257
    subjects:
      - execution.market_asked_last
  - claim_key: CLAIM-E5D39D7742455AEE
    claim_text: an intent sent again under the same ID counts again
    role: descriptive
    status: missing
    span:
      start: 259
      end: 310
    subjects:
      - execution.market_asked_last
  - claim_key: CLAIM-5C8D84A91A71EB0F
    claim_text: intents sent at once are counted one after another
    role: descriptive
    status: missing
    span:
      start: 312
      end: 362
    subjects:
      - execution.market_asked_last
  - claim_key: CLAIM-0DC1DBDEACA2A9FB
    claim_text: an intent that is approved or routed is checked against the scope and the allow-list before the market data is asked
    role: normative
    status: ontology_gap
    span:
      start: 364
      end: 480
    subjects:
      - execution.market_asked_last
logic_claims:
  - CLAIM-7064B319EEB3F262
  - CLAIM-0B0E5051A3A05FAA
  - CLAIM-E5D39D7742455AEE
  - CLAIM-5C8D84A91A71EB0F
  - CLAIM-0DC1DBDEACA2A9FB
id: REQ-execution-market-asked-last
type: req
---
An intent that its fief's scope, allow-list or rate limit denies is rejected without the owner's market data being asked; every intent an agent sends to a fief that takes intents is counted for the rate limit before anything is asked, whatever becomes of it; an intent sent again under the same ID counts again; intents sent at once are counted one after another; an intent that is approved or routed is checked against the scope and the allow-list before the market data is asked.

## Context

An agent must not use up the quota of the owner's provider, nor tell it about instruments its fief may not trade. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-242, D-243, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24.