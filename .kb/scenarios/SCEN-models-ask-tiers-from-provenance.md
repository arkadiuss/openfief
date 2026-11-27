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
Given a route whose one model may receive the portfolio's data (T0) only, when the plugin sends a question and the result of a holdings tool call the core handed out, labelled instructions, public data, nothing or a tier that is none, then the model is asked: the question and the card are T0; when the result is of the market price tool, labelled T0, the call is refused (T2) and no model is called, and it goes through once the route allows T2; a result of the calculator adds no tier, one of a tool the core's catalog doesn't list adds T2, one of a tool its call did not offer adds none, and one of a call the core never handed out is refused and audited; given a route whose cloud model may receive public data only, a holdings card labelled public never reaches it; given a question admitted with opinions on, every call also holds T1 and is refused once no model may receive it.