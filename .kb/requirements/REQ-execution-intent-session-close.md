---
title: An intent without an expiry ends with its trading session
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-276
semantic_text: An agent's intent without an expiry of its own expires at the close of the trading session it was meant for, and is refused while that close isn't known.
rationale: After an outage of days its order would otherwise go out at its old limit. An approval of it ends at the same time.
origin:
  kind: agent
  ref: Coordinator session's brief for the end of an agent's order without an end date, 2026-12-26
  recorded_at: '2026-12-26T02:09:00.279Z'
semantic_inventory:
  - claim_key: CLAIM-92F7E63D147D65C7
    claim_text: An agent's intent without an expiry of its own expires at the close of the trading session it was meant for, and is refused while that close isn't known
    role: descriptive
    status: missing
    span:
      start: 0
      end: 152
    subjects:
      - execution.intent_session_close
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5309d476e168d6b1376d2bf848d83e34f51de8311df73c44319048c1e67352cb
logic_claims:
  - CLAIM-92F7E63D147D65C7
id: REQ-execution-intent-session-close
type: req
---
An agent's intent without an expiry of its own expires at the close of the trading session it was meant for, and is refused while that close isn't known.

## Context

After an outage of days its order would otherwise go out at its old limit. An approval of it ends at the same time.

## Source

> **[D-276]** How long an approval request lives depends on what it asks. A request to approve an order lives until the close of the trading session the order would trade in, or until the intent's own expiry if that comes first; for an intent sent after the close, that session is the next one.

docs/DESIGN.md, D-276, with the author's answer of 2026-12-25 on orders without an end date.