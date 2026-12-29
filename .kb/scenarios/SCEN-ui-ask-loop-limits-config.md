---
title: The core's flags set the limits of one question
status: active
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
id: SCEN-ui-ask-loop-limits-config
type: scenario
---
Given a core started with --ask-tool-rounds, --ask-tool-calls, --ask-output-tokens, --ask-deadline or --ask-call-timeout, when a question runs, then it is held to those limits; a value outside its range (1 to 10 rounds, 1 to 50 tool calls, 1 to 16000 output tokens, 10 seconds to 5 minutes for the question and for one call) stops the core at start; with no flag the limits are D-208's, five rounds, ten tool calls, 800 output tokens and two minutes, and 45 seconds for one call.