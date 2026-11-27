---
title: A caller's tier labels decide nothing at the Ask box's door
status: active
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:42.999Z'
id: SCEN-models-ask-tiers-from-provenance
type: scenario
---
Given a route whose first model may receive public data (T2) only and whose second may receive T0 and T2, when the plugin sends a question with holdings labelled instructions, public data, nothing or a tier that is none, then only the second model is asked; given no model allowed T0 and T2 together, the call is refused, audited and no model is called; given a question admitted with opinions on, every call also holds T1 and is refused once no model may receive it.