---
title: Nothing kills without the owner's passkey signature, which is kept with the kill
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:13.841Z'
semantic_text: Whatever kills refuses a kill that lacks a part of the owner's passkey signature before it records or stops anything; the signature is stored in the statement that stores the kill and is never changed or deleted; one signature records one kill; an unfinished kill is finished without another signature; no part of a signature is written to a log.
rationale: A check only at the door would leave every other caller able to kill, and a kill whose signature is kept can be verified later, when its passkey may be gone.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e93cbf06d953cb2034750968bd23502695d7829de483907d05c94f74db8cbca3
semantic_inventory:
  - claim_key: CLAIM-A9262A008D28047F
    claim_text: Whatever kills refuses a kill that lacks a part of the owner's passkey signature before it records or stops anything
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 116
    subjects:
      - fiefs.kill_signature
  - claim_key: CLAIM-ACF0E734BE0219DF
    claim_text: the signature is stored in the statement that stores the kill and is never changed or deleted
    role: descriptive
    status: missing
    span:
      start: 118
      end: 211
    subjects:
      - fiefs.kill_signature
  - claim_key: CLAIM-20BF415BF82FDFF9
    claim_text: one signature records one kill
    role: descriptive
    status: missing
    span:
      start: 213
      end: 243
    subjects:
      - fiefs.kill_signature
  - claim_key: CLAIM-2FF0E3F12595604B
    claim_text: an unfinished kill is finished without another signature
    role: descriptive
    status: missing
    span:
      start: 245
      end: 301
    subjects:
      - fiefs.kill_signature
  - claim_key: CLAIM-452AFC4940F6020F
    claim_text: no part of a signature is written to a log
    role: descriptive
    status: missing
    span:
      start: 303
      end: 345
    subjects:
      - fiefs.kill_signature
logic_claims:
  - CLAIM-A9262A008D28047F
  - CLAIM-ACF0E734BE0219DF
  - CLAIM-20BF415BF82FDFF9
  - CLAIM-2FF0E3F12595604B
  - CLAIM-452AFC4940F6020F
id: REQ-fiefs-kill-signed
type: req
---
Whatever kills refuses a kill that lacks a part of the owner's passkey signature before it records or stops anything; the signature is stored in the statement that stores the kill and is never changed or deleted; one signature records one kill; an unfinished kill is finished without another signature; no part of a signature is written to a log.

## Context

A check only at the door would leave every other caller able to kill, and a kill whose signature is kept can be verified later, when its passkey may be gone. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26.