---
title: An intent that waited for the owner is checked against the pre-trade rules again when they approve it
status: open
semantic_text: The owner's approval of an agent's intent routes it at once only when the fief's rules, evaluated again on the state at that moment, allow it; a deny releases it, naming the rules that denied, whatever data another rule lacks, and the intent keeps both decisions; the rules see the fief without the intent's own reservation, and the rate limit, judged when the intent was sent, is not evaluated again; an evaluation that fails leaves the intent waiting; an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time.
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
semantic_source_hash: fe5a929983ebbaf7b868cc797c038890edc816bcb6321e0b0ed3c48f740c6f05
semantic_inventory:
  - claim_key: CLAIM-FDC4E510C6404DE8
    claim_text: The owner's approval of an agent's intent routes it at once only when the fief's rules, evaluated again on the state at that moment, allow it
    role: normative
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-8B073B22A42C6EBC
    claim_text: a deny releases it, naming the rules that denied, whatever data another rule lacks, and the intent keeps both decisions
    role: normative
    status: missing
    span:
      start: 143
      end: 262
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-0716F2377C0AEEF8
    claim_text: the rules see the fief without the intent's own reservation, and the rate limit, judged when the intent was sent, is not evaluated again
    role: normative
    status: missing
    span:
      start: 264
      end: 400
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-816A68C6EE26E9BD
    claim_text: an evaluation that fails leaves the intent waiting
    role: descriptive
    status: missing
    span:
      start: 402
      end: 452
    subjects:
      - execution.second_rule_check
  - claim_key: CLAIM-F89C351BF68F65B4
    claim_text: an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time
    role: descriptive
    status: missing
    span:
      start: 454
      end: 566
    subjects:
      - execution.second_rule_check
logic_claims:
  - CLAIM-FDC4E510C6404DE8
  - CLAIM-8B073B22A42C6EBC
  - CLAIM-0716F2377C0AEEF8
  - CLAIM-816A68C6EE26E9BD
  - CLAIM-F89C351BF68F65B4
id: REQ-execution-rules-at-routing
type: req
---
The owner's approval of an agent's intent routes it at once only when the fief's rules, evaluated again on the state at that moment, allow it; a deny releases it, naming the rules that denied, whatever data another rule lacks, and the intent keeps both decisions; the rules see the fief without the intent's own reservation, and the rate limit, judged when the intent was sent, is not evaluated again; an evaluation that fails leaves the intent waiting; an intent routed at once in autotrade, one placed by hand and the owner's sell-all are not checked a second time.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Rules are checked again when the owner approves. An intent that waited for the owner is checked against the pre-trade rules once more at the moment of approval, since the quote may have moved while it waited (D-242, D-243). If a rule now denies, the reservation is released and the agent and the owner are told which rule. If a rule can't be checked just then, because its data is missing, the approval isn't taken: the request keeps waiting, with the reason on the screen, and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker, so an intent never waits in an approved state. The rate limit is judged when an intent is sent and not again.

P-85, docs/DESIGN.md and docs/proposals/control-plane.md.