---
title: A fief's rule set has every parameter or is none, and one loosened parameter needs the owner's approval
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-240
  - decision:D-242
  - decision:D-243
  - decision:D-244
  - decision:D-265
  - decision:D-270
  - decision:D-273
origin:
  kind: agent
  ref: Author decisions D-240, D-242, D-243, D-244, D-265, D-270, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-25T06:00:36.093Z'
semantic_text: A rule set names its instruments, each by its ISIN and its symbol, its sides, the maximum notional of one intent, its expiry, the price band, the number of intents in a window, the window of at most seven days and the minimum turnover; one with a parameter missing or out of range is refused, and no parameter has a default; its amounts are in the currency of the fief's lease; a rule set never changes once it is made; two that say the same have the same canonical text; the canonical text of a change has the version of the rule set the owner saw as well; a change that loosens a parameter is refused without the owner's approval, whatever its other parameters tighten; a fief's first rule set loosens every parameter; a suspended fief's rule set is only tightened.
rationale: A default would allow something the owner never said, and a change that tightens one parameter while it loosens another still lets more happen.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 949b4b3ab45aa9b4b189a52e0d31472248a7878c32871941184e1691a836dfcc
semantic_inventory:
  - claim_key: CLAIM-1A0F37B305EE7EF7
    claim_text: A rule set names its instruments, each by its ISIN and its symbol, its sides, the maximum notional of one intent, its expiry, the price band, the number of intents in a window, the window of at most seven days and the minimum turnover
    role: descriptive
    status: missing
    span:
      start: 0
      end: 234
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-3B0F79D4D6FAB4DB
    claim_text: one with a parameter missing or out of range is refused, and no parameter has a default
    role: descriptive
    status: missing
    span:
      start: 236
      end: 323
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-F0898DEBB488D0EF
    claim_text: its amounts are in the currency of the fief's lease
    role: descriptive
    status: missing
    span:
      start: 325
      end: 376
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-217AB284D080D2EB
    claim_text: a rule set never changes once it is made
    role: descriptive
    status: missing
    span:
      start: 378
      end: 418
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-F364865869ABC337
    claim_text: two that say the same have the same canonical text
    role: descriptive
    status: missing
    span:
      start: 420
      end: 470
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-9E0A83D3925FDB65
    claim_text: the canonical text of a change has the version of the rule set the owner saw as well
    role: descriptive
    status: missing
    span:
      start: 472
      end: 556
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-675E5A6FCBF51B36
    claim_text: a change that loosens a parameter is refused without the owner's approval, whatever its other parameters tighten
    role: descriptive
    status: missing
    span:
      start: 558
      end: 670
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-E54DFE451D425048
    claim_text: a fief's first rule set loosens every parameter
    role: descriptive
    status: missing
    span:
      start: 672
      end: 719
    subjects:
      - fiefs.rule_set
  - claim_key: CLAIM-EF9DBB437A27E6C1
    claim_text: a suspended fief's rule set is only tightened
    role: descriptive
    status: missing
    span:
      start: 721
      end: 766
    subjects:
      - fiefs.rule_set
logic_claims:
  - CLAIM-1A0F37B305EE7EF7
  - CLAIM-3B0F79D4D6FAB4DB
  - CLAIM-F0898DEBB488D0EF
  - CLAIM-217AB284D080D2EB
  - CLAIM-F364865869ABC337
  - CLAIM-9E0A83D3925FDB65
  - CLAIM-675E5A6FCBF51B36
  - CLAIM-E54DFE451D425048
  - CLAIM-EF9DBB437A27E6C1
id: REQ-fiefs-rule-set
type: req
---
A rule set names its instruments, each by its ISIN and its symbol, its sides, the maximum notional of one intent, its expiry, the price band, the number of intents in a window, the window of at most seven days and the minimum turnover; one with a parameter missing or out of range is refused, and no parameter has a default; its amounts are in the currency of the fief's lease; a rule set never changes once it is made; two that say the same have the same canonical text; the canonical text of a change has the version of the rule set the owner saw as well; a change that loosens a parameter is refused without the owner's approval, whatever its other parameters tighten; a fief's first rule set loosens every parameter; a suspended fief's rule set is only tightened.

## Context

A default would allow something the owner never said, and a change that tightens one parameter while it loosens another still lets more happen. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-242, D-243, D-244, D-265, D-270, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.