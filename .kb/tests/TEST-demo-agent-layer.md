---
title: The demo's agent layer is off, and builds when it is on
status: active
sourceFile: scripts/tests/demo-validate.test.sh
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-300, D-307, D-256, D-184 and D-17 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T16:25:30.000Z'
id: TEST-demo-agent-layer
type: test
---
validate.sh runs on copies of deploy/. The committed manifests pass, with the layer off. A part of the layer in the live demo, a layer that doesn't build, a Job that may read another Plugin, a grant that approves more than the agent asks for and a digest that isn't passed on each fail, naming the problem. With the layer switched on in the live demo, as its comment says, the manifests pass, and an agent's image that nothing would pin or the wrong order of the layers fails.