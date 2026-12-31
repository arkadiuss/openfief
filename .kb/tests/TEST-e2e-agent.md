---
title: End to end, an agent in a pod trades within its lease until the owner kills it
status: active
sourceFile: test/e2e/agent_test.go
verification_scope: end_to_end
origin:
  kind: agent
  ref: Author decisions D-12, D-233, D-240, D-275 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on an agent's pod in the end-to-end suite, 2026-12-31
  recorded_at: '2026-12-31T12:40:00.000Z'
id: TEST-e2e-agent
type: test
proof_contract:
  version: kibi.proof-contract.v1
  integration: e2e
  required_proofs:
    - symbol_id: SYM-m1-test-e2e-agent-test-testagenttradesuntilitiskilled
      target: default
  success_policy: all_required_first_attempt
---
A Go test with the e2e build tag, run in task e2e's demo run on kind and k3d. The owner's pages are driven in Chrome with a virtual authenticator, the agent is the scripted one from the suite's registry, installed with the CLI, and what the core stored is read from its database. A false pass would be an agent that was never woken, which the wake that ended well for the activation rules out, or a gateway that sent or denied everything, which one order of each kind rules out.

What it proves depends on the day. On a trading day of the simulated market the orders are filled and booked before the kill, so it doesn't show that a kill cancels; on another day none fills and the kill cancels them, so it doesn't show a fill. TestKillEndsEveryIntentWhereverItIs in cmd/core proves on any day that a kill cancels at the broker.

After the kill it checks only that a wake that is over takes no order, which would be so without a kill, and, as a smoke check, that no wake starts for 75 seconds, when there may be nothing to wake the agent for. TestARefusedCallSaysWhy in cmd/core proves that a kill refuses an order in a wake that still runs, and TestDecide in internal/orchestration that a kill holds what would wake an agent.