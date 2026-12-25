---
title: The gateway's durations have to fit together
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-286
semantic_text: 'Each duration of the gateway has a default, and is used only within its bounds: the owner''s limit on the age of a comparison is no shorter than the time between comparisons, and neither an unexplained difference nor a fill in flight is given less time than a call to the broker, the wait after it and the lag of the broker''s lists take together; a duration outside its bounds is replaced by the nearest within them.'
rationale: The owner's two durations are promises. A slower schedule would leave every fief unable to trade between comparisons, and a shorter allowance would suspend fiefs for what is only on its way.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T02:23:33.643Z'
semantic_inventory:
  - claim_key: CLAIM-E39D6FD411DFED4B
    claim_text: 'Each duration of the gateway has a default, and is used only within its bounds: the owner''s limit on the age of a comparison is no shorter than the time between comparisons, and neither an unexplained difference nor a fill in flight is given less time than a call to the broker, the wait after it and the lag of the broker''s lists take together'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 344
    subjects:
      - execution.gateway_durations
  - claim_key: CLAIM-F5664D8C17DE6692
    claim_text: a duration outside its bounds is replaced by the nearest within them
    role: descriptive
    status: missing
    span:
      start: 346
      end: 414
    subjects:
      - execution.gateway_durations
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f9a35ff9210a122896d3b41ed4ab43d79bc0fccd103cc06c366f3326910c1178
logic_claims:
  - CLAIM-E39D6FD411DFED4B
  - CLAIM-F5664D8C17DE6692
id: REQ-execution-gateway-durations
type: req
---
Each duration of the gateway has a default, and is used only within its bounds: the owner's limit on the age of a comparison is no shorter than the time between comparisons, and neither an unexplained difference nor a fill in flight is given less time than a call to the broker, the wait after it and the lag of the broker's lists take together; a duration outside its bounds is replaced by the nearest within them.

## Context

The owner's two durations are promises. A slower schedule would leave every fief unable to trade between comparisons, and a shorter allowance would suspend fiefs for what is only on its way.

## Source

> **[D-286]** Two of the gateway's durations are promises to the owner, each with a default the owner can change in settings. … The gateway's other durations are settings of the install with defaults, described in the reference documentation … The settings refuse a schedule slower than the staleness limit.

docs/DESIGN.md, D-286; the bounds are from the coordinator session's brief, 2026-12-25.