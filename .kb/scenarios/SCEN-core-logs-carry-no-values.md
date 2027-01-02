---
title: Every service's failures are logged by their kind only
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, GR-12
  recorded_at: '2027-01-02T03:15:45.000Z'
id: SCEN-core-logs-carry-no-values
type: scenario
---
Given failures whose text carries an amount, an ISIN and an account number, when a Connect service of the ledger, valuation, views, identity, portfolio or attention context, the built-in UI the core's attention sweep or a core command's last line logs one, then the line names only the known errors in its chain or its innermost errors' types, and none of those values (GR-12).