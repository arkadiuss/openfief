---
title: Only the plugin that serves browsers may call the Ask box's door
status: active
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:45.056Z'
id: SCEN-core-ask-only-the-built-in-ui
type: scenario
---
Given the built-in UI, whose grant approves a browser path, another view plugin with none, and a connector with a browser path, when each presents its token to the Ask box's door, then only the built-in UI is admitted; the other view plugin, still admitted to the view plugins' services, the connector, the core's own account and a token nobody issued are refused, and outside a cluster everyone is.