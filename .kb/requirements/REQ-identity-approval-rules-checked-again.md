---
title: The rules are checked again in the transaction that approves
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - P-85
semantic_text: 'When the owner approves, the core must have the context that asked check its rules again in the same transaction: a rule that denies must end the request as refused with the rule''s ID, and one that can''t be checked must leave the request open and its signature never accepted again.'
rationale: 'P-85, a proposal the author has not decided: a quote may have moved while the request waited. A refusal by a rule is neither the owner''s denial nor an approval. The port, its three answers and the entry of an approval not taken in the audit log are the agent''s design.'
origin:
  kind: agent
  ref: Proposals P-85 and P-86, docs/proposals/control-plane.md (commit 40fc4243, not decided), with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:18:46.840Z'
semantic_inventory:
  - claim_key: CLAIM-00AFF72B9832E567
    claim_text: 'When the owner approves, the core must have the context that asked check its rules again in the same transaction: a rule that denies must end the request as refused with the rule''s ID'
    role: condition
    status: missing
    span:
      start: 0
      end: 183
    subjects:
      - approval.rule_check
  - claim_key: CLAIM-5DDC48B281AD08E4
    claim_text: one that can't be checked must leave the request open and its signature never accepted again
    role: normative
    status: missing
    span:
      start: 189
      end: 281
    subjects:
      - approval.rule_check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 02fd6855c7d2917230c98c806ced7683d92cdf6a796f6120ce0a83d9557c02a1
logic_claims:
  - CLAIM-00AFF72B9832E567
  - CLAIM-5DDC48B281AD08E4
id: REQ-identity-approval-rules-checked-again
type: req
---
When the owner approves, the core must have the context that asked check its rules again in the same transaction: a rule that denies must end the request as refused with the rule's ID, and one that can't be checked must leave the request open and its signature never accepted again.

## Context

P-85, a proposal the author has not decided: a quote may have moved while the request waited. A refusal by a rule is neither the owner's denial nor an approval. The port, its three answers and the entry of an approval not taken in the audit log are the agent's design.

## Source

> If a rule can't be checked just then, because its data is missing, the approval isn't taken: the request keeps waiting, with the reason on the screen, and the owner approves again later.

P-85, docs/proposals/control-plane.md, not decided.