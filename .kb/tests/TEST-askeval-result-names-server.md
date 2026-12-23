---
title: A trimmed eval result names the server the bench called when it was not OpenRouter's, and the results page shows it
status: active
sourceFile: tools/docgen/askeval_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Host-keyed eval labels (D-222, D-225), coordinator brief 2026-12-22, rebuilt on D-231 2026-12-23
  recorded_at: '2026-12-23T15:38:40.590Z'
id: TEST-askeval-result-names-server
type: test
---
TestTrimReportKeepsTheServerOfAModelNotOnOpenRouter: a report whose model the bench called at another server keeps that base URL in the result and the page names it; OpenRouter's is left out, as in the results from before the field existed.