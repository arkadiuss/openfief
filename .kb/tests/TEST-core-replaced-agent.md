---
title: What becomes of the orders of an agent that was installed again
status: active
sourceFile: cmd/core/replacedagent_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:31:50.000Z'
id: TEST-core-replaced-agent
type: test
---
Over PostgreSQL and the simulated broker: the agent installed again, uninstalled, installed again with the fief leased to the new install, and an intent of which no install is known. An order waiting to be routed, waiting for the owner, approved then, routed and not sent, tried without an order, at the broker, placed by hand and of the owner's own sale; and nobody able to tell which agents are installed. An intent without an install, and two installs that use one ID.