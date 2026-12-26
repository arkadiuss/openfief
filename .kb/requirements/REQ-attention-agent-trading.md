---
title: Each thing of agent trading that stopped or went past the agents has one attention item, found from what is stored, until its cause is gone
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
  - decision:D-292
  - decision:D-294
semantic_text: 'Each thing of agent trading that stopped or went past the agents has one attention item, found from what is stored: a direct trade, a fill after its fief ended, an order whose fees came to more than was reserved for it though the fee schedule explains them, a report nobody can book, a suspended fief with its cause, an order nobody can account for, a fill that is kept, an account not compared for longer than a comparison is good for, a confirmed difference, a fief whose value when cash left it isn''t known 15 minutes later, and a kill that stands; of the direct trades of an account''s day ten have an item each and keep it, and one more says in steps of ten, a hundred and so on how many the rest are and names the symbols that came last, and so for the reports nobody can book; a confirmed difference in an account that nobody compares any more is the owner''s to resolve; an item says it again only when its detail changes; it clears once the cause is gone, but for the first four, which the owner resolves; a fief that a standing kill suspended has none of its own.'
rationale: Agents trade unattended, so what stops them, or trades past them, must reach the owner whatever process saw it.
origin:
  kind: agent
  ref: The sentence added to D-247 of docs/DESIGN.md on 2026-12-26 on fees that pass their reservation, and the coordinator session's rulings on its bound
  recorded_at: '2026-12-26T08:35:03.695Z'
semantic_inventory:
  - claim_key: CLAIM-4CCE78D231A38749
    claim_text: 'Each thing of agent trading that stopped or went past the agents has one attention item, found from what is stored: a direct trade, a fill after its fief ended, an order whose fees came to more than was reserved for it though the fee schedule explains them, a report nobody can book, a suspended fief with its cause, an order nobody can account for, a fill that is kept, an account not compared for longer than a comparison is good for, a confirmed difference, a fief whose value when cash left it isn''t known 15 minutes later, and a kill that stands'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 550
    subjects:
      - attention.agent_trading
  - claim_key: CLAIM-983F0147456B3AC1
    claim_text: of the direct trades of an account's day ten have an item each and keep it, and one more says in steps of ten, a hundred and so on how many the rest are and names the symbols that came last, and so for the reports nobody can book
    role: descriptive
    status: missing
    span:
      start: 552
      end: 781
    subjects:
      - attention.agent_trading
  - claim_key: CLAIM-DC44B906BDBDA743
    claim_text: a confirmed difference in an account that nobody compares any more is the owner's to resolve
    role: descriptive
    status: missing
    span:
      start: 783
      end: 875
    subjects:
      - attention.agent_trading
  - claim_key: CLAIM-CDB1C413C901E9EC
    claim_text: an item says it again only when its detail changes
    role: normative
    status: ontology_gap
    span:
      start: 877
      end: 927
    subjects:
      - attention.agent_trading
  - claim_key: CLAIM-A4AC4E46BE49EA81
    claim_text: it clears once the cause is gone, but for the first four, which the owner resolves
    role: descriptive
    status: missing
    span:
      start: 929
      end: 1011
    subjects:
      - attention.agent_trading
  - claim_key: CLAIM-A168EBAEA7695E84
    claim_text: a fief that a standing kill suspended has none of its own
    role: descriptive
    status: missing
    span:
      start: 1013
      end: 1070
    subjects:
      - attention.agent_trading
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 20b98893b77549a6106504394dca341ca794b99ae3e9797495e194bbf2f1f460
logic_claims:
  - CLAIM-4CCE78D231A38749
  - CLAIM-983F0147456B3AC1
  - CLAIM-DC44B906BDBDA743
  - CLAIM-CDB1C413C901E9EC
  - CLAIM-A4AC4E46BE49EA81
  - CLAIM-A168EBAEA7695E84
id: REQ-attention-agent-trading
type: req
---
Each thing of agent trading that stopped or went past the agents has one attention item, found from what is stored: a direct trade, a fill after its fief ended, an order whose fees came to more than was reserved for it though the fee schedule explains them, a report nobody can book, a suspended fief with its cause, an order nobody can account for, a fill that is kept, an account not compared for longer than a comparison is good for, a confirmed difference, a fief whose value when cash left it isn't known 15 minutes later, and a kill that stands; of the direct trades of an account's day ten have an item each and keep it, and one more says in steps of ten, a hundred and so on how many the rest are and names the symbols that came last, and so for the reports nobody can book; a confirmed difference in an account that nobody compares any more is the owner's to resolve; an item says it again only when its detail changes; it clears once the cause is gone, but for the first four, which the owner resolves; a fief that a standing kill suspended has none of its own.

## Context

Agents trade unattended, so what stops them, or trades past them, must reach the owner whatever process saw it.

## Source

> A fill that passes its reservation by its fee alone, as when a broker charges its minimum fee on each part of an order, doesn't suspend the fief where the fee schedule explains the fee of each part: it is booked, and an attention item (D-130) tells the owner.

D-247, docs/DESIGN.md; the coordinator session's rulings on the plan for it, 2026-12-26.