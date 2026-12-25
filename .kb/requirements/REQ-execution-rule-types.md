---
title: 'Six rule types ship with OpenFief: an instrument allow-list, limit orders only, a price band, a rate limit, no leverage and minimum liquidity'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-243
  - decision:D-248
  - decision:D-273
  - decision:D-274
  - decision:D-278
semantic_text: 'A fief''s policy has every one of six rule types, each a pure function with the owner''s parameters: the instrument allow-list allows a buy of a listed instrument, whose ISIN and symbol both match, and every sale; limit orders only allows an intent with a limit price above zero; the price band allows a limit at most a percentage of the latest quote above or below it, edges included; the rate limit allows an intent when fewer than the maximum of the agent''s other intents in the fief were submitted in the window that ends now, one exactly a window old included; no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved; minimum liquidity allows an instrument whose average daily turnover is exactly the minimum, and with a minimum of zero needs no turnover; a rule whose state is missing, unusable or in another currency denies an intent that is sent and names itself, so a price band without a quote denies, as it does when the latest price is more than five trading days old; a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed.'
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-243 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the rule types and its ruling that a price band with no current quote denies (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-25T09:46:29.212Z'
semantic_inventory:
  - claim_key: CLAIM-81AE4413620ADFAF
    claim_text: 'A fief''s policy has every one of six rule types, each a pure function with the owner''s parameters: the instrument allow-list allows a buy of a listed instrument, whose ISIN and symbol both match, and every sale'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 210
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-60E9D56426F9E53F
    claim_text: limit orders only allows an intent with a limit price above zero
    role: descriptive
    status: missing
    span:
      start: 212
      end: 276
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-DEE1DC8230005A04
    claim_text: the price band allows a limit at most a percentage of the latest quote above or below it, edges included
    role: descriptive
    status: missing
    span:
      start: 278
      end: 382
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-80CC111B66067B61
    claim_text: the rate limit allows an intent when fewer than the maximum of the agent's other intents in the fief were submitted in the window that ends now, one exactly a window old included
    role: normative
    status: ontology_gap
    span:
      start: 384
      end: 562
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-B99C1EFDE80EAA50
    claim_text: no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved
    role: descriptive
    status: missing
    span:
      start: 564
      end: 721
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-B31DA4211E3D8862
    claim_text: minimum liquidity allows an instrument whose average daily turnover is exactly the minimum, and with a minimum of zero needs no turnover
    role: descriptive
    status: missing
    span:
      start: 723
      end: 859
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-47C5209EF1CFB0EF
    claim_text: a rule whose state is missing, unusable or in another currency denies an intent that is sent and names itself, so a price band without a quote denies, as it does when the latest price is more than five trading days old
    role: normative
    status: ontology_gap
    span:
      start: 861
      end: 1079
    subjects:
      - execution.rule_types
  - claim_key: CLAIM-EFD09F6249CBA80D
    claim_text: a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed
    role: descriptive
    status: missing
    span:
      start: 1081
      end: 1185
    subjects:
      - execution.rule_types
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 580e4799b0a721e24b2a95a3d55d03bc6cb39f7e9c6d15f97b1e18abd5a13ba9
logic_claims:
  - CLAIM-81AE4413620ADFAF
  - CLAIM-60E9D56426F9E53F
  - CLAIM-DEE1DC8230005A04
  - CLAIM-80CC111B66067B61
  - CLAIM-B99C1EFDE80EAA50
  - CLAIM-B31DA4211E3D8862
  - CLAIM-47C5209EF1CFB0EF
  - CLAIM-EFD09F6249CBA80D
id: REQ-execution-rule-types
type: req
---
A fief's policy has every one of six rule types, each a pure function with the owner's parameters: the instrument allow-list allows a buy of a listed instrument, whose ISIN and symbol both match, and every sale; limit orders only allows an intent with a limit price above zero; the price band allows a limit at most a percentage of the latest quote above or below it, edges included; the rate limit allows an intent when fewer than the maximum of the agent's other intents in the fief were submitted in the window that ends now, one exactly a window old included; no leverage allows a buy whose notional at its limit is at most what the lease has available and a sale of at most the units held that no other sale reserved; minimum liquidity allows an instrument whose average daily turnover is exactly the minimum, and with a minimum of zero needs no turnover; a rule whose state is missing, unusable or in another currency denies an intent that is sent and names itself, so a price band without a quote denies, as it does when the latest price is more than five trading days old; a rule whose parameters are missing, unreadable, out of range or not its own fails the evaluation closed.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists, limit orders only, price bands, rate limits, no leverage and minimum liquidity. The owner sets each fief's parameters and writes no rule. Each policy decision names the rules that matched and the rule set's version. A rule allows or denies; none asks for the owner's approval, which only the fief's mode does (D-235). When a rule can't be checked as the owner approves, the approval isn't taken and the request waits (D-277). Rules the owner writes come in a later milestone, and the rule interface leaves room for them.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.
>
> If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.
>
> Minimum liquidity (D-242) compares the owner's threshold with the instrument's average daily turnover over the last 20 completed trading days, a day's turnover being its volume times its close. A threshold of zero switches the rule off. With a threshold set and fewer than 20 days of volume, the rule denies. For this, a market-data connector delivers each day's volume with its close.
>
> No leverage (D-242) keeps a fief from borrowing and from selling what it doesn't hold. It can't tell that a product is leveraged in itself, such as a 3x fund or a certificate: only the fief's list of instruments keeps those out, and the approval screen flags one on that list where the instrument's data says so.
>
> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

D-242, D-243, D-248, D-273, D-274, D-278, docs/DESIGN.md.