---
title: A run keeps why the box turned down each reply that was no valid answer, a retried one included; its report, a re-grading and the case carry them, and the summary lists them by case
status: active
sourceFile: tools/askbench/turneddown_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Opinions eval code parts (D-230): rejection reasons and T4''s seed, coordinator brief 2026-12-22, rebuilt on D-231 2026-12-23'
  recorded_at: '2026-12-23T15:30:53.475Z'
id: TEST-askbench-rejection-reasons
type: test
---
TestTheBenchSaysWhyTheBoxTurnedAReplyDown: a fake model suggests a thesis with an amount, is turned down, and answers on its retry; the run answers, counts one invalid reply and keeps the box's reason in its fixed words; RunReport.fill and a re-grading (runDataOf) carry it. TestACaseAddsUpWhyTheBoxTurnedItsRepliesDown: caseReport counts each reason over the case's runs, and writeRejections lists them by case and writes nothing for a model with none.