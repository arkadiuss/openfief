-- The treasury bond registry's institution ID is "pl-treasury-bonds" from 2026.11.0-alpha.4 on (D-161), so every
-- institution stored at the earlier ID takes the new one: that of a completed import batch, of a broker account, of
-- a ticker and of a ticker's confirmations. The treasury bond connector reports no broker account and no ticker, but
-- the columns can hold the ID for any connector approved for it. On an existing install only the import batches are
-- expected to have rows.
UPDATE ingest.import_batches SET institution = 'pl-treasury-bonds' WHERE institution = 'treasury-bonds';
UPDATE ingest.broker_accounts SET institution = 'pl-treasury-bonds' WHERE institution = 'treasury-bonds';
UPDATE ingest.tickers SET institution = 'pl-treasury-bonds' WHERE institution = 'treasury-bonds';
-- A confirmation is one per institution, symbol and version. A symbol that the new ID already has a confirmation of
-- keeps the earlier ID's rows as they are: the newer confirmation holds, and the earlier one is history (D-153).
UPDATE ingest.ticker_confirmations c SET institution = 'pl-treasury-bonds'
    WHERE c.institution = 'treasury-bonds'
      AND NOT EXISTS (SELECT 1 FROM ingest.ticker_confirmations n
                      WHERE n.institution = 'pl-treasury-bonds' AND n.symbol = c.symbol);
