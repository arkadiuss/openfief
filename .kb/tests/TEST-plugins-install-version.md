---
title: An install by catalog name and --version resolves the entry of that version, and nothing else
status: active
sourceFile: internal/plugins/install_test.go
verification_scope: unit
origin:
  kind: agent
  recorded_at: '2026-12-22T23:30:58.579Z'
id: TEST-plugins-install-version
type: test
---
TestResolveInstallVersion resolves against a synthetic catalog in which two releases share the name twice: the version picks each release's image, a version the catalog never reviewed, an entry with no version and an unknown name are ErrNotInCatalog, an image or a tag given with a version is ErrVersionOfImage, and two entries of one name and one version are still refused as ambiguous. TestAmbiguousNameNamesTheVersionFlag checks that refusing a shared name lists both versions and names --version. TestRun in internal/plugins/cli checks that the flag reaches the resolver. A false pass would be a bare name or a version silently picking an entry; the ambiguous and not-in-catalog rows catch it.