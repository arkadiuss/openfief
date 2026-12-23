---
title: The owner alone turns opinions on or off, over HTTP
status: active
sourceFile: internal/modelrouter/connectapi/opinions_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Implement D-225 and D-229: opinions and draft theses (design session brief, 2026-11-21)'
  recorded_at: '2026-11-21T15:00:00.000Z'
id: TEST-models-opinions-api
type: test
---
The ModelSettingsService over HTTP: SetOpinionsEnabled by owner, viewer, no session and a demo. What the Ask box is told, on, off or route-ineligible by asker, is tested in the model router's own tests and in the loop's.