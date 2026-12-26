---
title: Being told what fiefs may trade is a permission of its own
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: A market-data connector must be told the instruments the owner's fiefs may trade only when its manifest declares fiefInstruments and its grant approves that, apart from the list of what the owner holds; its install and an upgrade that adds it must say that the plugin will learn what the owner's fiefs may trade.
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:29:08.234Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 112da2e5067b6cb0a1787dcf1ee1844f9a5eb41774ec216f011453503083063e
semantic_inventory:
  - claim_key: CLAIM-49DF80A87819AF7F
    claim_text: A market-data connector must be told the instruments the owner's fiefs may trade only when its manifest declares fiefInstruments and its grant approves that, apart from the list of what the owner holds
    role: exception
    status: missing
    span:
      start: 0
      end: 201
    subjects:
      - plugins.fief_instruments_permission
  - claim_key: CLAIM-064D3580499BC2F2
    claim_text: its install and an upgrade that adds it must say that the plugin will learn what the owner's fiefs may trade
    role: normative
    status: missing
    span:
      start: 203
      end: 311
    subjects:
      - plugins.fief_instruments_permission
logic_claims:
  - CLAIM-49DF80A87819AF7F
  - CLAIM-064D3580499BC2F2
id: REQ-plugins-fief-instruments-permission
type: req
---
A market-data connector must be told the instruments the owner's fiefs may trade only when its manifest declares fiefInstruments and its grant approves that, apart from the list of what the owner holds; its install and an upgrade that adds it must say that the plugin will learn what the owner's fiefs may trade.

## Context

D-123 makes it a part of the list that is declared and approved on its own, since what an agent may buy says something else than what the owner has. A new version that asks for it waits as a whole, as any that asks for more (D-16). This requirement is exploratory, for the author to confirm or change.

## Source

D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25