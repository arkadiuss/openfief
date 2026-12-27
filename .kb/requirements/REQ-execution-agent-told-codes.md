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
  ref: Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:35:12.000Z'
rationale: The text of an error can hold what the owner alone may read, and an agent that learns the quote or the version learns how far it can go.
semantic_text: An agent is told the state of its intent and the names of the rules that rejected it; an intent that wasn't taken is answered with one code of a fixed list; an error no code names fails the call, without its text and never as an intent that wasn't taken; an agent is never told the text of an error, the version of the rule set or the quote.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6b5ab628137afd2b8e30bc65af0ce09e8f45e6716255b855ce0675a127c67bb0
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
  - claim_key: CLAIM-BD4CA8F34711764A
    claim_text: an error no code names fails the call, without its text and never as an intent that wasn't taken
    role: descriptive
    status: missing
    span:
      start: 157
      end: 253
    subjects:
      - execution.agent_answer
  - claim_key: CLAIM-04FBCD36FF42EB47
    claim_text: an agent is never told the text of an error, the version of the rule set or the quote
    role: descriptive
    status: missing
    span:
      start: 255
      end: 340
    subjects:
      - execution.agent_answer
logic_claims:
  - CLAIM-EC3A1FB5DF79F8D5
  - CLAIM-C44A37625E5F34A6
  - CLAIM-BD4CA8F34711764A
  - CLAIM-04FBCD36FF42EB47
id: REQ-execution-agent-told-codes
type: req
---
An agent is told the state of its intent and the names of the rules that rejected it; an intent that wasn't taken is answered with one code of a fixed list; an error no code names fails the call, without its text and never as an intent that wasn't taken; an agent is never told the text of an error, the version of the rule set or the quote.

## Context

The text of an error can hold what the owner alone may read, and an agent that learns the quote or the version learns how far it can go.

## Source

Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27.