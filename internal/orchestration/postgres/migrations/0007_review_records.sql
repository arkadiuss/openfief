-- The core's own figures of a fief as they stood when its agent's review was written (docs/DESIGN.md D-320), stored in
-- the review's transaction and guarded as it is. A figure that wasn't known then is null and has a row saying why,
-- never zero. A review from before this has no row at all.
CREATE TABLE orchestration.review_record (
    -- Its review's. No foreign key: a truncate of the reviews has to reach their trigger, which refuses it.
    wake_id bigint PRIMARY KEY CHECK (wake_id > 0),
    -- The value by the latest prices there were, with the peak it had, and the fall from it in percent.
    value          numeric,
    peak           numeric,
    currency       text,
    fall_percent   numeric,
    priced_on      date,
    by_old_prices  boolean NOT NULL,
    drawdown_limit numeric,
    CHECK ((value IS NULL) = (peak IS NULL) AND (value IS NULL) = (currency IS NULL))
);

CREATE TABLE orchestration.review_unknown (
    -- Its record's. No foreign key here or below: checking one takes the right to update the record's table, which its
    -- owner gives up at the end, and only a superuser would pass.
    wake_id bigint NOT NULL CHECK (wake_id > 0),
    figure  text NOT NULL CHECK (figure IN ('value', 'fall', 'drawdown_limit', 'holdings')),
    why     text NOT NULL CHECK (why <> ''),
    -- For a price that lacks: of which instrument, and on which day.
    isin   text,
    symbol text,
    day    date,
    PRIMARY KEY (wake_id, figure)
);

CREATE TABLE orchestration.review_holding (
    wake_id  bigint NOT NULL CHECK (wake_id > 0),
    isin     text NOT NULL,
    symbol   text NOT NULL,
    units    numeric NOT NULL,
    cost     numeric NOT NULL,
    currency text NOT NULL,
    PRIMARY KEY (wake_id, isin, symbol)
);

REVOKE ALL ON orchestration.review_record, orchestration.review_unknown, orchestration.review_holding FROM PUBLIC;
REVOKE UPDATE, DELETE, TRUNCATE ON orchestration.review_record, orchestration.review_unknown, orchestration.review_holding FROM CURRENT_USER;

CREATE TRIGGER review_record_append_only
    BEFORE UPDATE OR DELETE OR TRUNCATE ON orchestration.review_record
    FOR EACH STATEMENT EXECUTE FUNCTION orchestration.review_refuse();
CREATE TRIGGER review_unknown_append_only
    BEFORE UPDATE OR DELETE OR TRUNCATE ON orchestration.review_unknown
    FOR EACH STATEMENT EXECUTE FUNCTION orchestration.review_refuse();
CREATE TRIGGER review_holding_append_only
    BEFORE UPDATE OR DELETE OR TRUNCATE ON orchestration.review_holding
    FOR EACH STATEMENT EXECUTE FUNCTION orchestration.review_refuse();
