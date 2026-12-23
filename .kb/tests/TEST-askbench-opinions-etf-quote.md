---
title: The opinions set's connector quotes the world ETF under its symbol and synthetic ISIN with the read API's last close; the eval's connector does not
status: active
sourceFile: tools/askbench/opinions_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Opinions eval code parts (D-230): T4 root cause and the ETF case, coordinator brief 2026-12-22'
  recorded_at: '2026-12-22T23:47:38.542Z'
id: TEST-askbench-opinions-etf-quote
type: test
---
TestTheOpinionsSetsConnectorQuotesTheWorldETFItsCasesAskAbout: the read API names the Demo World ETF DWLD under a synthetic ISIN; the opinions seed's market-data connector quotes it by symbol, in any case, and by that ISIN, with the read API's last close on the bench's day and its recent closes; the eval's own seed's connector answers NotFound for it.