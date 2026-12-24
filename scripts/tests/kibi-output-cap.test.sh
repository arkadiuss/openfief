#!/usr/bin/env bash
# Test of the part of the kibi patches that raises the output one Prolog query may return from 8 MiB to 64 MiB
# (patches/kibi-cli+*.patch and patches/kibi-runtime+*.patch; docs/dev/kibi.md#setup-notes). kibi's check asks for every
# symbol in one query, and that answer passed 8 MiB. Runs kibi-cli's own PrologProcess on a query that writes 9 MiB,
# and checks the same constant in kibi-runtime's two bundles, whose copies of the class can't be imported.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
cli="$root/node_modules/kibi-cli/dist/prolog.js"
[ -f "$cli" ] || { echo "kibi-output-cap.test: kibi-cli is not installed (task kibi:install)" >&2; exit 1; }

for bundle in index.js engine-daemon.js; do
  file="$root/node_modules/kibi-runtime/dist/$bundle"
  if ! grep -qE 'DEFAULT_PROLOG_OUTPUT_MAX_BUFFER_BYTES = 64 \* 1024 \* 1024;' "$file"; then
    echo "kibi-output-cap.test: kibi-runtime's $bundle caps a query's output below 64 MiB: carry the patch forward" >&2
    exit 1
  fi
done

node --input-type=module - "$cli" <<'JS'
import { pathToFileURL } from "node:url";

const { PrologProcess } = await import(pathToFileURL(process.argv[2]).href);
const bytes = 9 * 1024 * 1024;
const prolog = new PrologProcess({ timeout: 60000 });
let failure = null;
try {
  await prolog.start();
  const result = await prolog.query(`(length(L, ${bytes}), maplist(=(0'a), L), atom_codes(A, L))`);
  if (!result.success) failure = `a query with ${bytes} bytes of output failed: ${result.error}`;
  else if (JSON.stringify(result.bindings ?? {}).length < bytes) failure = "the query's output came back cut short";
} catch (error) {
  failure = `a query with ${bytes} bytes of output failed: ${error}`;
} finally {
  await prolog.terminate();
}
if (failure) {
  console.error(`kibi-output-cap.test: ${failure}`);
  process.exit(1);
}
JS
echo "kibi-output-cap.test: a query can return more than 8 MiB"
