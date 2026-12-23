---
title: The owner installs a plugin whose name several releases share by naming the version
status: active
origin:
  kind: agent
  recorded_at: '2026-12-22T23:31:03.450Z'
id: SCEN-plugins-cli-install-picks-version
type: scenario
---
Given the CLI of release 2026.11.0-alpha.2, whose catalog holds the ui entries of alpha.1 and alpha.2, when the owner runs openfief plugin install ui, the CLI refuses, lists both versions and their images and names --version. When the owner runs openfief plugin install ui --version 2026.11.0-alpha.2, the CLI resolves the alpha.2 entry, verifies it and shows what it requests as for any install. A version given with an image reference is refused, since the digest names the version already.