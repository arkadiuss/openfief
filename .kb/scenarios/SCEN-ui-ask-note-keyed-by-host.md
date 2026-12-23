---
title: Given a model that passed the opinions set on host A, when it answers with opinions on served from host B, then the note names it not evaluated for opinions, and served from A, evaluated; with opinions off its name alone decides
status: active
origin:
  kind: agent
  ref: Host-keyed eval label for opinions (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231; the author chose opinions answers only and the wording, 2026-12-23
  recorded_at: '2026-12-23T16:25:26.410Z'
id: SCEN-ui-ask-note-keyed-by-host
type: scenario
---
Given a full run of the opinions set that a model passed at one server and one OpenRouter routing (the result's baseUrl, OpenRouter's when empty, and its pinned hosts), when the model answers with opinions on and the provider plugin says it served it from host B, or does not say where, then the note names the model as not evaluated for opinions by OpenFief; when it served it from host A, the note names it evaluated. Given a model a full run of the eval's own cases covered on any host, when it answers with opinions off, then the note names it evaluated, whatever host served it, and a model no run covered as not evaluated by OpenFief.