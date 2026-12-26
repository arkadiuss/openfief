---
title: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent or its fief isn't active, nor while any of these isn't known
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-212
  - decision:D-239
  - decision:D-260
  - decision:D-261
  - decision:D-275
semantic_text: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent, its fief isn't active, or it isn't the install its fief is leased to or SpiceDB doesn't let it act on the fief, nor while any of these isn't known; this is asked before a wake is recorded and again before it starts; while one of them holds, scheduled wakes are skipped, for a switch, missing permissions or a fief SpiceDB doesn't have yet only once they are later than one waits for prices, and events go with the next wake without causing one, but for that a fief became active, which waits for the switch, the permissions or SpiceDB; while one isn't known, both wait; an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, or the fief no longer to be its own, and its wake ends as failed for that.
rationale: Clearing a kill re-activates nothing, so what piled up behind it must not start an agent either.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26
  recorded_at: '2026-12-26T14:32:16.000Z'
semantic_inventory:
  - claim_key: CLAIM-F475A2F4AAC3CC8C
    claim_text: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent, its fief isn't active, or it isn't the install its fief is leased to or SpiceDB doesn't let it act on the fief, nor while any of these isn't known
    role: descriptive
    status: missing
    span:
      start: 0
      end: 284
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-C9F8280A137FAE33
    claim_text: this is asked before a wake is recorded and again before it starts
    role: normative
    status: ontology_gap
    span:
      start: 286
      end: 352
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-47539D2D742520AF
    claim_text: while one of them holds, scheduled wakes are skipped, for a switch, missing permissions or a fief SpiceDB doesn't have yet only once they are later than one waits for prices, and events go with the next wake without causing one, but for that a fief became active, which waits for the switch, the permissions or SpiceDB
    role: descriptive
    status: missing
    span:
      start: 354
      end: 672
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-1468E10092A3A979
    claim_text: while one isn't known, both wait
    role: descriptive
    status: missing
    span:
      start: 674
      end: 706
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-09113E61BC022E75
    claim_text: an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, or the fief no longer to be its own, and its wake ends as failed for that
    role: descriptive
    status: missing
    span:
      start: 708
      end: 910
    subjects:
      - orchestration.asleep
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f5598492e1b39fe26a0748f3dfaf155f7341f5945922b2930ec2df8cf914e7c4
logic_claims:
  - CLAIM-F475A2F4AAC3CC8C
  - CLAIM-C9F8280A137FAE33
  - CLAIM-47539D2D742520AF
  - CLAIM-1468E10092A3A979
  - CLAIM-09113E61BC022E75
id: REQ-orchestration-asleep
type: req
---
No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent, its fief isn't active, or it isn't the install its fief is leased to or SpiceDB doesn't let it act on the fief, nor while any of these isn't known; this is asked before a wake is recorded and again before it starts; while one of them holds, scheduled wakes are skipped, for a switch, missing permissions or a fief SpiceDB doesn't have yet only once they are later than one waits for prices, and events go with the next wake without causing one, but for that a fief became active, which waits for the switch, the permissions or SpiceDB; while one isn't known, both wait; an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, or the fief no longer to be its own, and its wake ends as failed for that.

## Context

Clearing a kill re-activates nothing, so what piled up behind it must not start an agent either.

## Source

Author decisions D-212, D-239, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on a fief that isn't its agent's, 2026-12-26.