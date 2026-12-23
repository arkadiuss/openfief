---
title: The core forgets expired admission tickets without waiting for another question
status: active
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 6: tickets swept only on the next Admit), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:24:05.344Z'
id: SCEN-models-ask-expired-tickets-swept
type: scenario
---
Given an Ask box question whose admission ticket has expired, with the IDs of the tool calls the model wrote held in it, when no other question is admitted afterwards, then the core's own sweep, which runs when the core starts and every five minutes after, deletes the ticket and those IDs, while a ticket still valid at the sweep's time stays; a sweep that fails is logged by its kind alone, never its text, and the next one tries again. Every replica sweeps, and a row another replica already deleted is simply gone. It assumes the tickets live in PostgreSQL, as cmd/core wires them.