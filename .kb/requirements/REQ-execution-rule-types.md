---
title: 'Six rule types ship with OpenFief: an instrument allow-list, limit orders only, a price band, a rate limit, no leverage and minimum liquidity'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-243
  - decision:D-248
  - proposal:P-79
  - proposal:P-80
semantic_text: 'A fief''s policy has every one of six rule types, each a pure function with the owner''s parameters: the instrument allow-list allows a listed ISIN; limit orders only allows an intent with a limit price above zero; the price band allows a limit at most a percentage of the latest quote above or below it, edges included; the rate limit allows an intent when fewer than the maximum of the fief''s earlier intents were submitted in the window that ends now, one exactly a window old included; no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved, and cannot tell an instrument leveraged in itself, which only the allow-list keeps out; minimum liquidity allows an instrument whose average daily turnover, each day''s volume times its close, over its last 20 completed trading days is at least the minimum, denies with fewer than 20 days, and with a minimum of zero is off and needs no turnover; a rule whose state is missing, unusable or in another currency denies and names itself, so a price band without a quote from the current trading day denies and never measures from the last close; a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed.'
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-243 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the rule types and its ruling that a price band with no current quote denies (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T10:25:52.792Z'
semantic_inventory:
  - claim_key: CLAIM-0BF5BFE4F6956D9B
    claim_text: 'A fief''s policy has every one of six rule types, each a pure function with the owner''s parameters: the instrument allow-list allows a listed ISIN'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 145
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-60E9D56426F9E53F
    claim_text: limit orders only allows an intent with a limit price above zero
    role: descriptive
    status: missing
    span:
      start: 147
      end: 211
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-DEE1DC8230005A04
    claim_text: the price band allows a limit at most a percentage of the latest quote above or below it, edges included
    role: descriptive
    status: missing
    span:
      start: 213
      end: 317
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-C134963C99BADE77
    claim_text: the rate limit allows an intent when fewer than the maximum of the fief's earlier intents were submitted in the window that ends now, one exactly a window old included
    role: normative
    status: ontology_gap
    span:
      start: 319
      end: 486
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-4A88E4F5FE8CC23C
    claim_text: no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved, and cannot tell an instrument leveraged in itself, which only the allow-list keeps out
    role: normative
    status: missing
    span:
      start: 488
      end: 733
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-37EFE4744B3E8813
    claim_text: minimum liquidity allows an instrument whose average daily turnover, each day's volume times its close, over its last 20 completed trading days is at least the minimum, denies with fewer than 20 days, and with a minimum of zero is off and needs no turnover
    role: descriptive
    status: missing
    span:
      start: 735
      end: 991
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-B25AE145C1D76FDD
    claim_text: a rule whose state is missing, unusable or in another currency denies and names itself, so a price band without a quote from the current trading day denies and never measures from the last close
    role: descriptive
    status: missing
    span:
      start: 993
      end: 1187
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-EFD09F6249CBA80D
    claim_text: a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed
    role: descriptive
    status: missing
    span:
      start: 1189
      end: 1293
    subjects:
      - execution.rule_types
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 106f737ab53a8bfc9f6c0d93d0012d7d8954163ae8f077fc02a2d1bd5967efc8
logic_claims:
  - CLAIM-0BF5BFE4F6956D9B
  - CLAIM-60E9D56426F9E53F
  - CLAIM-DEE1DC8230005A04
  - CLAIM-C134963C99BADE77
  - CLAIM-4A88E4F5FE8CC23C
  - CLAIM-37EFE4744B3E8813
  - CLAIM-B25AE145C1D76FDD
  - CLAIM-EFD09F6249CBA80D
id: REQ-execution-rule-types
type: req
---
A fief's policy has every one of six rule types, each a pure function with the owner's parameters: the instrument allow-list allows a listed ISIN; limit orders only allows an intent with a limit price above zero; the price band allows a limit at most a percentage of the latest quote above or below it, edges included; the rate limit allows an intent when fewer than the maximum of the fief's earlier intents were submitted in the window that ends now, one exactly a window old included; no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved, and cannot tell an instrument leveraged in itself, which only the allow-list keeps out; minimum liquidity allows an instrument whose average daily turnover, each day's volume times its close, over its last 20 completed trading days is at least the minimum, denies with fewer than 20 days, and with a minimum of zero is off and needs no turnover; a rule whose state is missing, unusable or in another currency denies and names itself, so a price band without a quote from the current trading day denies and never measures from the last close; a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists, limit orders only, price bands, rate limits, no leverage and minimum liquidity. The owner sets each fief's parameters and writes no rule. Each policy decision names the rules that matched and the rule set's version. A rule allows or denies; none asks for the owner's approval, which only the fief's mode does (D-235). Rules the owner writes come in a later milestone, and the rule interface leaves room for them.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.
>
> If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.
>
> Minimum liquidity. The rule compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close. A threshold of zero switches the rule off. With a threshold set and fewer than 20 days of volume, the rule denies. The market-data connector contract carries only a close today, so it gains a day's volume.
>
> What no leverage covers. The rule keeps a fief from borrowing and from selling what it doesn't hold. It can't tell that a product is leveraged in itself, such as a 3x fund or a certificate: only the fief's instrument list keeps those out, and the approval screen flags one on that list where the instrument's data says so.

D-242, D-243, D-248, P-79, P-80, docs/DESIGN.md and docs/proposals/control-plane.md.