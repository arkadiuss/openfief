-- How many of a reason's missing prices are of instruments and indices the owner neither holds nor targets in the model
-- portfolio (docs/DESIGN.md D-93): a fief may trade them, or only the connector's own config lists them. When all are, the
-- owner reads that nothing they hold is missing. 0 for what was recorded before and for a connector that doesn't say.
ALTER TABLE ingest.missing_prices ADD COLUMN secondary integer NOT NULL DEFAULT 0;
ALTER TABLE ingest.missing_prices ADD CONSTRAINT missing_prices_secondary_check CHECK (secondary >= 0 AND secondary <= count);
