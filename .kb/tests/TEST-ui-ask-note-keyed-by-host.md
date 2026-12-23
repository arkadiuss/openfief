---
title: With opinions on the Ask box's note names a model evaluated only when it was served where it passed the opinions set; with opinions off it goes by the model's name, whatever the host
status: active
sourceFile: internal/views/ui/askevalnote_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Host-keyed eval label for opinions (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231; the author chose opinions answers only and the wording, 2026-12-23
  recorded_at: '2026-12-23T16:25:26.516Z'
id: TEST-ui-ask-note-keyed-by-host
type: test
---
TestTheNoteIsKeyedByHostOnlyWithOpinionsOn: a table over result files and answer cards. With opinions on, passed on host A and served from A (also with the base URL written in other case or with a trailing slash), or passed on a server of its own and served from it: evaluated; served from B, from a host where the opinions run failed, by default routing, from another server, or from a provider instance that does not say where: not evaluated for opinions. With opinions off, a model the eval covered is evaluated from any host. TestAnOpinionsAnswerNamesTheModelNotEvaluatedForOpinions shows the wording through the page, and TestModelAnswersShowWhoAnsweredWithADisclaimerAndTheEvalLink the answer without opinions, served from another host. TestAModelsCardKeepsWhereItWasServed: the page reads base_url and hosts off the core's answer. TestResultsOfTheOpinionsSetNeverCountForTheEvalsOwnCases: a failed opinions run leaves an opinion not evaluated.