---
title: '--export writes YAML and changes nothing, upgrades included'
status: active
sourceFile: internal/plugins/cli/export_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:07:36.000Z'
id: TEST-plugins-cli-export
type: test
---
Runs cli.Run over a fake cluster and registry. --export, --print and both write the same; upgrade --export writes the resources to standard output and the permissions' and settings' changes to standard error and stores nothing; ca-bundle unset refuses the flag.