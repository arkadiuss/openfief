---
title: Given a model whose reply the box turns down, when the bench reports the run, then it says why, by run in report.json and by case in summary.md
status: active
origin:
  kind: agent
  ref: 'Opinions eval code parts (D-230): rejection reasons and T4''s seed, coordinator brief 2026-12-22, rebuilt on D-231 2026-12-23'
  recorded_at: '2026-12-23T15:30:53.328Z'
id: SCEN-askbench-rejection-reasons
type: scenario
---
Given a run in which the Ask box turned down a reply of the model as no valid answer (a schema failure, a thesis with a size, a clarifying answer with no choices), when the bench reports it, then report.json holds the reasons in the box's own fixed words, never the reply, under the run's rejections, the case adds them up with their counts, and summary.md lists them by case, even for a run that answered on its retry.