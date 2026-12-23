---
title: The core's flags set the limits of one question
status: active
origin:
  kind: agent
  ref: 'M5 brief from the design session: the demo''s spend guards (D-208), plus the M4 follow-ups, 2026-11-14'
  recorded_at: '2026-11-14T20:38:11.931Z'
id: SCEN-ui-ask-loop-limits-config
type: scenario
---
Given a core started with --ask-tool-rounds, --ask-tool-calls, --ask-output-tokens or --ask-deadline, when a question runs, then it is held to those limits; a value outside its range (1 to 10 rounds, 1 to 50 tool calls, 1 to 4000 output tokens, 10 seconds to 5 minutes) stops the core at start; with no flag the limits are D-208's: five rounds, ten tool calls, 800 output tokens and two minutes.