-- The treasury bond registry's institution ID is "pl-treasury-bonds" from 2026.11.0-alpha.4 on (D-161). A
-- market-data source keeps the institution it named, which places it in the default ranking (D-94), so the sources
-- stored at the earlier ID take the new one. A source's own name is the instance's, which stays, and the
-- institution is part of no key.
UPDATE valuation.sources SET institution = 'pl-treasury-bonds' WHERE institution = 'treasury-bonds';
