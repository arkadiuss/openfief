---
title: An entry sets reasoning on any server, and pins hosts on OpenRouter only
status: active
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
id: SCEN-models-entry-hosts-reasoning
type: scenario
---
Given an instance at openrouter.ai with one entry that lists hosts and another that sets reasoning low, when each sends a request, then the body holds provider.order with that entry's hosts, allow_fallbacks false and require_parameters, or reasoning effort low, for that entry alone. Given an instance at another server whose entry sets reasoning off, then the body holds reasoning_effort none. An entry with neither sends what it always did and the shared client is not changed. A config that sets hosts on another base URL, a host that is no slug, a host twice, too many hosts or an unknown reasoning value is refused, as the manifest's schema refuses the last four.