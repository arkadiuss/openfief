---
title: Each piece of the Ask box's conversation is tiered by where it came from, never by the caller's label
status: active
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:42.999Z'
id: SCEN-models-ask-tiers-from-provenance
type: scenario
---
Given a route whose one model may receive the portfolio's data (T0) only, when a question runs, then the question with the tab's earlier turns is T0, the role's instructions and the box's own fixed texts carry no tier, and a tool's result has the tier of what the tool reads, which the core knows because it ran it: a holdings card T0, a market price T2, the calculator none; the price's result is withheld from that model and goes once the route allows T2; given a route whose model may receive public data only, the question is refused and no model is called; given a question with opinions on, every call also holds T1 and is refused when no model may receive it; and the model router refuses a call that names no tier.