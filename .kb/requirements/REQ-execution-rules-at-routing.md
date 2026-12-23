---
title: An intent that waited for the owner is checked against the pre-trade rules again when they approve it
status: open
semantic_text: The owner's approval of an agent's intent routes it only when the fief's rules, evaluated again on the state as it is then, allow it; a deny releases it, naming the rules that denied, and the intent keeps both decisions; the rules see the fief without the intent's own reservation, and the rate limit leaves the intent itself out and counts every other one the agent sent in the window; an evaluation that fails leaves the intent waiting; an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time.
tags:
  - control-plane
  - proposal:P-85
firmness: exploratory
origin:
  kind: agent
  ref: Proposals P-82 and P-85 in docs/proposals/control-plane.md (commit e175d54f), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T17:24:36.509Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 312d67bb460f74086258fd748b8dff6c5a8357902357ce790241fa9aea1b1f9c
semantic_inventory:
  - claim_key: CLAIM-3530DA58D5D8FB95
    claim_text: The owner's approval of an agent's intent routes it only when the fief's rules, evaluated again on the state as it is then, allow it
    role: normative
    status: missing
    span:
      start: 0
      end: 132
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-F61A05F9FF0FFA31
    claim_text: a deny releases it, naming the rules that denied, and the intent keeps both decisions
    role: normative
    status: missing
    span:
      start: 134
      end: 219
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-78D2C8CF83E27453
    claim_text: the rules see the fief without the intent's own reservation, and the rate limit leaves the intent itself out and counts every other one the agent sent in the window
    role: descriptive
    status: missing
    span:
      start: 221
      end: 385
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-816A68C6EE26E9BD
    claim_text: an evaluation that fails leaves the intent waiting
    role: descriptive
    status: missing
    span:
      start: 387
      end: 437
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-F89C351BF68F65B4
    claim_text: an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time
    role: descriptive
    status: missing
    span:
      start: 439
      end: 551
    subjects:
      - execution.second_rule_check
logic_claims:
  - CLAIM-3530DA58D5D8FB95
  - CLAIM-F61A05F9FF0FFA31
  - CLAIM-78D2C8CF83E27453
  - CLAIM-816A68C6EE26E9BD
  - CLAIM-F89C351BF68F65B4
id: REQ-execution-rules-at-routing
type: req
---
The owner's approval of an agent's intent routes it only when the fief's rules, evaluated again on the state as it is then, allow it; a deny releases it, naming the rules that denied, and the intent keeps both decisions; the rules see the fief without the intent's own reservation, and the rate limit leaves the intent itself out and counts every other one the agent sent in the window; an evaluation that fails leaves the intent waiting; an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Rules are checked again at routing. An intent that waited for the owner is checked against the pre-trade rules once more when it is routed, since the quote and the day's order count may have moved while it waited (D-242, D-243). A denial then releases its reservation and tells the agent and the owner which rule it was.

P-85, docs/DESIGN.md and docs/proposals/control-plane.md.