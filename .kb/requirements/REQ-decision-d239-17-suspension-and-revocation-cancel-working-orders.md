---
title: When a fief is suspended or revoked, the working orders of its agent are cancelled, and the owner's own open sale goes on.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#17
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: When a fief is suspended or revoked, the working orders of its agent are cancelled, and the owner's own open sale goes on.
origin:
  kind: import
  ref: design-decisions:D-239#17
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-C447C562374BF8C3
    claim_text: When a fief is suspended or revoked, the working orders of its agent are cancelled, and the owner's own open sale goes on
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 121
    subjects:
      - fiefs.suspension_and_revocation_cancel_working_orders
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1034c6a7c2cb6ab003d88d3f8c7059f308ff6031b657cdb9eeadfd2a5f5161df
logic_claims:
  - CLAIM-C447C562374BF8C3
id: REQ-decision-d239-17-suspension-and-revocation-cancel-working-orders
type: req
---
When a fief is suspended or revoked, the working orders of its agent are cancelled, and the owner's own open sale goes on.

## Context

The owner's own sale only sheds risk, and they can cancel it themselves.

## Source

> A fief's lifecycle: ```mermaid stateDiagram-v2 [*] --> proposed: owner or agent proposes thesis and lease proposed --> approved: owner approves proposed --> closed: rejected or withdrawn approved --> active: scope set, lease opened in the budget ledger approved --> closed: not activated before expiry approved --> proposed: a kill, the passkey that approved it is removed, or the approvals are taken back active --> active: lease, mode or setting changed active --> suspended: kill, lease breach, drawdown limit, reconciliation mismatch suspended --> active: owner re-approves suspended --> suspended: mode lowered or setting tightened active --> revoked: owner revokes suspended --> revoked: owner revokes active --> closed: thesis done, holdings sold, capital returned suspended --> closed: holdings sold, capital returned revoked --> [*] closed --> [*] ``` - **proposed:** no scope, no reservation. A new fief always needs the owner's approval (D-229). - **approved:** signed and not yet active, as while agents are switched off (D-212). It lasts seven days, as a request does (D-276), and then the fief is closed. - **active:** the only state in which the agent's intents are accepted. - **suspended:** intents refused, working orders cancelled, holdings kept. Every transition out needs the owner, and the fief returns to active only once the broker has confirmed every order done. - **revoked:** authority withdrawn for good. Revoking takes the owner's passkey: a signature bound to exactly that fief, used once. The agent's working orders are cancelled, and a sale the owner ordered goes on. A fill that arrives first is still booked, and once the broker has confirmed every order done the remaining holdings pass to the owner, outside any fief. - **closed:** the orderly end once every holding is sold, since closing never sells; the capital is back in the offensive sleeve.

docs/DESIGN.md, D-239.