---
title: MCP lists its tools without SpiceDB's key, and each call says rights can't be checked
status: active
sourceFile: cmd/core/mcpnokey_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief on a missing SpiceDB key, 2026-12-24
  recorded_at: '2026-12-25T14:57:07.586Z'
id: TEST-core-mcp-without-key
type: test
---
Under task test:pg, over the real core with a key file that isn't there: the tools are listed, the calls that read the record fail with the reason and without a word of SpiceDB, its key or its Secret, and calc answers.