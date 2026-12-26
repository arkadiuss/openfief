-- Why a market-data connector's sync got no new prices of some instruments and indices (docs/DESIGN.md D-130, D-196): a
-- kind from the core's fixed list and how many, never a plugin's text and never which ones. Each stands as an attention
-- item until a day of syncs without it. Rows are only appended, with the batch they belong to.
CREATE TABLE ingest.missing_prices (
    batch_id text NOT NULL REFERENCES ingest.import_batches (id),
    kind     text NOT NULL CHECK (kind IN (
        'other', 'quota-used-up', 'too-many-requests', 'not-listed', 'several-listings', 'currency')),
    count    integer NOT NULL CHECK (count > 0),
    PRIMARY KEY (batch_id, kind)
);

CREATE TRIGGER missing_prices_append_only BEFORE UPDATE OR DELETE ON ingest.missing_prices
    FOR EACH ROW EXECUTE FUNCTION ingest.refuse_attempt_change();
CREATE TRIGGER missing_prices_no_truncate BEFORE TRUNCATE ON ingest.missing_prices
    FOR EACH STATEMENT EXECUTE FUNCTION ingest.refuse_attempt_change();

-- How many prices and index levels a sync brought, so a sync that brought none can say when the last one did. NULL for
-- batches completed before this column existed, for open ones and for batches that aren't syncs.
ALTER TABLE ingest.import_batches ADD COLUMN prices integer CHECK (prices >= 0);
CREATE INDEX import_batches_prices ON ingest.import_batches (instance, finished_at DESC) WHERE prices > 0;
