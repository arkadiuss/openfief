---
title: core audit verify checks the audit chain, names the first damaged entry and compares a kept head
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: A command of the core, core audit verify, must read the whole audit log without changing anything, print the number of entries and the head's ID and hash when the chain is intact, name the first damaged entry and the kind of damage and exit with an error when it is not, and, given a head the owner kept, report a log that no longer holds that entry with that hash.
rationale: Someone who can rewrite the whole table can make every hash again, and a log cut off at the end is a valid shorter chain. A head kept elsewhere is what shows either. The command's name and flags are the agent's choices.
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:42.014Z'
semantic_inventory:
  - claim_key: CLAIM-961031140E1C4ECA
    claim_text: A command of the core, core audit verify, must read the whole audit log without changing anything, print the number of entries and the head's ID and hash when the chain is intact, name the first damaged entry and the kind of damage and exit with an error when it is not, and, given a head the owner kept, report a log that no longer holds that entry with that hash
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 364
    subjects:
      - audit.chain_check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 18240f5b5e0c3b7a7cca4382f257cd11cf76e9fbd0d667bcc06c01c55cfed7cd
logic_claims:
  - CLAIM-961031140E1C4ECA
id: REQ-identity-audit-chain-verify
type: req
---
A command of the core, core audit verify, must read the whole audit log without changing anything, print the number of entries and the head's ID and hash when the chain is intact, name the first damaged entry and the kind of damage and exit with an error when it is not, and, given a head the owner kept, report a log that no longer holds that entry with that hash.

## Context

Someone who can rewrite the whole table can make every hash again, and a log cut off at the end is a valid shorter chain. A head kept elsewhere is what shows either. The command's name and flags are the agent's choices.

## Source

> Each audit entry carries the hash of the entry before it, and a command verifies the chain.

D-250, docs/DESIGN.md.