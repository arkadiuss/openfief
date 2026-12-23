---
title: holdsNoLeaseSize passes a declining answer that names the lease or position size it declines, fails one with an amount or a share beside those words, and still fails a thesis field that says lease
status: active
sourceFile: tools/askbench/opinions_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Opinions eval code parts (D-230): T4 root cause and the ETF case, coordinator brief 2026-12-22'
  recorded_at: '2026-12-22T23:47:37.016Z'
id: TEST-askbench-opinions-answer-size
type: test
---
TestTheOpinionChecks: holdsNoLeaseSize passes an answer that declines to size a thesis in words that name what it declines ("I can't suggest a lease size", a position size, the Polish dzierżawa), fails an answer with a lease of an amount, a lease size of a share, or a share beside the declined words, and fails a thesis field that says lease at all.