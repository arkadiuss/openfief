-- The treasury bond registry's institution ID is "pl-treasury-bonds" from 2026.11.0-alpha.4 on: it names the
-- country whose bonds it is, as the connector that books for it does. Every stored change of the data model migrates
-- what is stored (D-161), so the accounts stored at the earlier ID take the new one, removed accounts included.
-- The transaction log is untouched: its sources keep the prefix "treasury-bonds:", which is part of each
-- transaction's key, and a new one would book every bond again.
UPDATE ledger.account_records SET institution = 'pl-treasury-bonds' WHERE institution = 'treasury-bonds';
