---
title: The kernel's LogSafe names known errors only, else the innermost type
status: active
verification_scope: unit
sourceFile: internal/kernel/logsafe_test.go
origin:
  kind: agent
  ref: docs/DESIGN.md, GR-12
  recorded_at: '2027-01-02T03:15:45.000Z'
id: TEST-kernel-logsafe
type: test
---
Tables errors that wrap synthetic values (an amount, an ISIN, an account number) through kernel.LogSafe with two known errors: known ones in the chain are named, joined; an unknown one is described only by its innermost type, each branch of joined errors by its own, and a database error in the chain by its SQLSTATE too, under a known one as well; nil is empty. A description that quoted the error's text fails it.