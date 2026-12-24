---
title: A kill leaves the owner's own sales open and lists them
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
semantic_text: A kill cancels only the orders of agents' intents, and it leaves every order of the owner's own sale open and returns those sales.
rationale: The owner confirmed the sale apart from the kill, and a cancel would put back the risk they chose to shed.
origin:
  kind: agent
  ref: 'Coordinator session''s brief for the order gateway: a kill spares the owner''s open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24'
  recorded_at: '2026-12-24T06:47:16.182Z'
semantic_inventory:
  - claim_key: CLAIM-57D60104248D0B1C
    claim_text: A kill cancels only the orders of agents' intents, and it leaves every order of the owner's own sale open and returns those sales
    role: descriptive
    status: missing
    span:
      start: 0
      end: 129
    subjects:
      - execution.kill_spares_sales
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a1a00af01a021c0f378258afe3cfa6502660ccce201c90ac1f70cad1a61d0045
logic_claims:
  - CLAIM-57D60104248D0B1C
id: REQ-execution-kill-spares-sales
type: req
---
A kill cancels only the orders of agents' intents, and it leaves every order of the owner's own sale open and returns those sales.

## Context

The owner confirmed the sale apart from the kill, and a cancel would put back the risk they chose to shed.

## Why this changed

The superseded requirement had any core go on cancelling the owner's open sales after a kill, while it wasn't decided whether a kill reaches them at all. The coordinator's brief says that a kill spares them, so nothing is left to go on with, and the kill returns the sales instead for its screen to list.

## Source

> **[D-245]** A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.

Coordinator session's brief for the order gateway: a kill spares the owner's open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24.