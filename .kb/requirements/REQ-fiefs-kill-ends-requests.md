---
title: A kill ends the requests about the fiefs in its scope
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - kill
semantic_text: A kill must end every request about a fief in its scope that waits for the owner's approval, proposed fiefs included, and every request to approve an order whose intent it releases, must stay unfinished until it has, and must leave a request to clear a kill open.
rationale: 'Without it a change asked for before the emergency could be approved right after the kill is cleared, though the owner stopped everything since. Whoever wanted the change asks again. That a request to make a suspended fief active again ends too is the agent''s choice: D-275''s list doesn''t name it.'
origin:
  kind: agent
  ref: Coordinator session's brief on what a kill and a sign-out end, 2026-12-25
  recorded_at: '2026-12-25T16:34:44.388Z'
semantic_inventory:
  - claim_key: CLAIM-A572E1555555DBD0
    claim_text: A kill must end every request about a fief in its scope that waits for the owner's approval, proposed fiefs included
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 116
    subjects:
      - fiefs.kill_requests
  - claim_key: CLAIM-6AF03AFD3DAD203E
    claim_text: every request to approve an order whose intent it releases, must stay unfinished until it has, and must leave a request to clear a kill open
    role: normative
    status: ontology_gap
    span:
      start: 122
      end: 262
    subjects:
      - fiefs.kill_requests
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d07520721bf5ed153fb75f251ef08317595277971ee916bd2858e56d34b2fd0a
logic_claims:
  - CLAIM-A572E1555555DBD0
  - CLAIM-6AF03AFD3DAD203E
id: REQ-fiefs-kill-ends-requests
type: req
---
A kill must end every request about a fief in its scope that waits for the owner's approval, proposed fiefs included, and every request to approve an order whose intent it releases, must stay unfinished until it has, and must leave a request to clear a kill open.

## Context

Without it a change asked for before the emergency could be approved right after the kill is cleared, though the owner stopped everything since. Whoever wanted the change asks again. That a request to make a suspended fief active again ends too is the agent's choice: D-275's list doesn't name it.

## Source

> A kill also ends every request in its scope that the owner hasn't signed yet, for a new fief, a lease change, a mode change or a looser setting (D-276): whoever wanted the change asks again once the kill is cleared.
>
> A request for an order that stays open though a kill released its intent: end it too if it's cheap, since an approval that does nothing misleads the owner

Coordinator session's brief on what a kill and a sign-out end, 2026-12-25; D-275, docs/DESIGN.md at 9bcfdb17.