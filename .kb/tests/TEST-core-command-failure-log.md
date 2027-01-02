---
title: A core command's last log line names a fixed text or the error's type, never a database's message
status: active
sourceFile: cmd/core/failurelog_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, GR-12
  recorded_at: '2027-01-02T03:15:45.000Z'
id: TEST-core-command-failure-log
type: test
---
Runs core's main in a child process on a connection string that the driver quotes back, and finds the value nowhere in the log. Tables a database error that quotes a value, alone and joined after a fixed text, through LogSafe with the commands' known errors: the type or the fixed text, and the SQLSTATE.