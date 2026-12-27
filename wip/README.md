# Unfinished: the owner's fee rule and the sale of a fief's holdings

Pieces of code saved from a machine that is gone. Nothing here is built or tested, and none of it
goes to main as it is. Patches are against 59691b565.

- fee-rule (D-291): about half. Two patches don't apply any more and are for reading:
  fiefs/app/fiefs.go, ingest/app/accounts.go. Missing: cmd/core (the rules as a fee schedule,
  wiring), the jurisdiction's fee, the attention item, asking and refusal, migration fiefs 0014,
  the contract, the words in the UI, docs and all tests.
- owner-sale (D-266, D-271): the migration (execution 0015), most of execution/app/selling.go
  (doesn't apply any more), a part of ledger.go, a test's fix. Missing: the passkey ceremony and
  its migration (identity 0028), the service, the preview, the page, the contract, docs, tests.
- Manual mode on a core that doesn't serve it: no code. It is to be refused as the mode is
  offered, approved and set (ErrManualNotServed, Fiefs.ServesMode, rule "manual_mode").
