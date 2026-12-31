---
title: The demo's agent layer is off, and builds when it is on
status: active
sourceFile: scripts/tests/demo-validate.test.sh
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
id: TEST-demo-agent-layer
type: test
---
validate.sh runs on copies of deploy/. The committed manifests pass. The layer left out of the live demo, a layer that doesn't build, a Job that may read another Plugin, a grant that approves more than the agent asks for and a digest that isn't passed on each fail, naming the problem, as do an agent's image that nothing would pin and the wrong order of the layers.