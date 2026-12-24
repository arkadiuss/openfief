---
title: A kill's unfinished cancels of the owner's sales are gone on with by any core
status: closed
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
semantic_text: A kill that stands is recorded without waiting for the owner's open sales, and until it is stored of each that it is to be cancelled, any core goes on with those submitted before the kill was recorded.
rationale: A crash would lose the cancels otherwise, and nobody would be told. Whether a kill is to reach the owner's open sale at all isn't decided.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24
  recorded_at: '2026-12-24T05:03:30.517Z'
semantic_inventory:
  - claim_key: CLAIM-6EC669A1F553AD83
    claim_text: A kill that stands is recorded without waiting for the owner's open sales, and until it is stored of each that it is to be cancelled, any core goes on with those submitted before the kill was recorded
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 200
    subjects:
      - execution.kill_sales_resumed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4d77fb43e549794cb106a26d03cb376c6eb235edc522b878acdc38d2e2483d80
logic_claims:
  - CLAIM-6EC669A1F553AD83
id: REQ-execution-kill-sales-resumed
type: req
---
A kill that stands is recorded without waiting for the owner's open sales, and until it is stored of each that it is to be cancelled, any core goes on with those submitted before the kill was recorded.

## Context

A crash would lose the cancels otherwise, and nobody would be told. Whether a kill is to reach the owner's open sale at all isn't decided.

## Why this changed

The third review of the gateway showed that a crash after the kill is recorded lost the cancel of the owner's sales, and nobody was told to repeat the kill. The superseded requirement held that no later run could tell a sale confirmed after the kill. It can: the kill and the intent both have the database's time, so only sales submitted before the kill was recorded are cancelled, and the kill stores that its sales aren't seen to yet.

## Source

> **[D-245]** A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.

Coordinator session's brief for the order gateway after its third review, decisions D-245, D-247 and D-248, docs/DESIGN.md at bef2ffa5, 2026-12-24.