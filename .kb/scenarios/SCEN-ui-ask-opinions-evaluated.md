---
title: Given a model that passed the Ask box eval and has no pass of the opinions set, when it answers with opinions on, then the note says not evaluated for opinions; with opinions off it says evaluated
status: active
origin:
  kind: agent
  ref: Opinions eval set design answers, rounds 1 and 2 (design session, 2026-11-21)
  recorded_at: '2026-11-21T22:30:00.000Z'
id: SCEN-ui-ask-opinions-evaluated
type: scenario
---
Given a model with a passing verdict on the Ask box eval and no pass of the opinions set, when it answers a question with opinions on, then the note names it as not evaluated for opinions; when it answers with opinions off it is evaluated; given a pass of the opinions set for the model on the host that served it, the opinions answer is evaluated. Assumes the committed result files hold a set field that tells the opinions set's runs from the eval's.