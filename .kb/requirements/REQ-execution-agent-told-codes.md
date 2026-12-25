---
title: An agent is told an intent's state, the rules that rejected it or a fixed code, and nothing else
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-242, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:29.522Z'
rationale: The text of an error can hold what the owner alone may read, and an agent that learns the quote or the version learns how far it can go.
semantic_text: An agent is told the state of its intent and the names of the rules that rejected it; an intent that wasn't taken is answered with one code of a fixed list; an error no code names is answered as a failure without its text; an agent is never told the text of an error, the version of the rule set or the quote.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2999923f57cda19b0ce0618fd002504ff33bd4c42296f63bbc9e1c9353e3ed7d
semantic_inventory:
  - claim_key: CLAIM-EC3A1FB5DF79F8D5
    claim_text: An agent is told the state of its intent and the names of the rules that rejected it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 84
    subjects:
      - execution.agent_answer
  - claim_key: CLAIM-C44A37625E5F34A6
    claim_text: an intent that wasn't taken is answered with one code of a fixed list
    role: descriptive
    status: missing
    span:
      start: 86
      end: 155
    subjects:
      - execution.agent_answer
  - claim_key: CLAIM-4B84502645E013BD
    claim_text: an error no code names is answered as a failure without its text
    role: descriptive
    status: missing
    span:
      start: 157
      end: 221
    subjects:
      - execution.agent_answer
  - claim_key: CLAIM-04FBCD36FF42EB47
    claim_text: an agent is never told the text of an error, the version of the rule set or the quote
    role: descriptive
    status: missing
    span:
      start: 223
      end: 308
    subjects:
      - execution.agent_answer
logic_claims:
  - CLAIM-EC3A1FB5DF79F8D5
  - CLAIM-C44A37625E5F34A6
  - CLAIM-4B84502645E013BD
  - CLAIM-04FBCD36FF42EB47
id: REQ-execution-agent-told-codes
type: req
---
An agent is told the state of its intent and the names of the rules that rejected it; an intent that wasn't taken is answered with one code of a fixed list; an error no code names is answered as a failure without its text; an agent is never told the text of an error, the version of the rule set or the quote.

## Context

The text of an error can hold what the owner alone may read, and an agent that learns the quote or the version learns how far it can go. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-242, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24.