---
title: AskModelService ignores the caller's labels, needs the ticket and says which cap refused
status: active
sourceFile: internal/modelrouter/connectapi/ask_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:48.066Z'
id: TEST-models-ask-service-tiers-and-tickets
type: test
---
Over a Connect server and the router: the messages reach the model without the caller's labels; holdings labelled instructions, public, nothing or T0 are refused alike from a route allowed public data only; no ticket, another session's and one never issued are FAILED_PRECONDITION; a sixth round with tools is RESOURCE_EXHAUSTED with Openfief-Refusal question and Openfief-Cap tool-rounds; a call asking for no output limit gets 800; and no text reaches an error or a log.