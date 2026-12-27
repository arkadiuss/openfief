---
title: The owner can kill while trading is off, which cancels nothing at a broker and says so
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-275
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:55.119Z'
semantic_text: On a core whose trading is off a kill is recorded, suspends the fiefs in its scope and ends the requests that wait for the owner; it cancels nothing at a broker and tells which orders may still be open there; an unfinished kill is gone on with.
rationale: A kill stands until it is cleared, so it has to be possible also before trading is on again, and the owner has to know which orders they cancel themselves.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e5f20b74a5560e1cdf7bcadb6cedd0d2fc18fd51a778839d58e2b4884730d78e
semantic_inventory:
  - claim_key: CLAIM-6C735546ED28125E
    claim_text: On a core whose trading is off a kill is recorded, suspends the fiefs in its scope and ends the requests that wait for the owner
    role: descriptive
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - execution.kill_trading_off
  - claim_key: CLAIM-96AD5092D1DFA5A2
    claim_text: it cancels nothing at a broker and tells which orders may still be open there
    role: descriptive
    status: missing
    span:
      start: 130
      end: 207
    subjects:
      - execution.kill_trading_off
  - claim_key: CLAIM-C6E8E8549CFA186B
    claim_text: an unfinished kill is gone on with
    role: descriptive
    status: missing
    span:
      start: 209
      end: 243
    subjects:
      - execution.kill_trading_off
logic_claims:
  - CLAIM-6C735546ED28125E
  - CLAIM-96AD5092D1DFA5A2
  - CLAIM-C6E8E8549CFA186B
id: REQ-execution-kill-trading-off
type: req
---
On a core whose trading is off a kill is recorded, suspends the fiefs in its scope and ends the requests that wait for the owner; it cancels nothing at a broker and tells which orders may still be open there; an unfinished kill is gone on with.

## Context

A kill stands until it is cleared, so it has to be possible also before trading is on again, and the owner has to know which orders they cancel themselves. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26.