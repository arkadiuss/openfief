-- An account with a trading connection is kept for agents (docs/DESIGN.md D-280, D-281): the gateway compares all that is
-- in it with the ledger, so a trade somebody made there directly is in the books as well.

-- The fills on an account that no fief's order has, as the broker reported them: a trade made directly at the broker,
-- which carries no reference of ours. The units and the cash are the account's, outside any fief. A fill has one booking: an
-- execution ID in here is in execution.fill for no order of the account, and the other way round (one_booking).
CREATE TABLE execution.outside_fill (
    account_id      text NOT NULL CHECK (account_id <> ''),
    execution_id    text NOT NULL CHECK (execution_id <> ''),
    broker_order_id text NOT NULL,
    side            text NOT NULL CHECK (side IN ('buy', 'sell')),
    isin            text NOT NULL CHECK (isin <> ''),
    symbol          text NOT NULL CHECK (symbol <> ''),
    units           execution.units  NOT NULL CHECK (units > 0),
    price           execution.amount NOT NULL CHECK (price > 0),
    currency        text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    -- As the broker charged it, in the currency it took: a rebate is below zero.
    fee             numeric NOT NULL CHECK (fee > '-Infinity' AND fee < 'Infinity'),
    fee_currency    text NOT NULL CHECK (fee_currency ~ '^[A-Z]{3}$'),
    filled_at       timestamptz NOT NULL,
    booked_at       timestamptz NOT NULL,
    PRIMARY KEY (account_id, execution_id)
);
CREATE INDEX outside_fill_booked ON execution.outside_fill (account_id, booked_at);
CREATE TRIGGER outside_fill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.outside_fill
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();

-- Refuses a fill that the other table has, as the primary key of execution.fill refuses one of another order. Two
-- transactions that book the same one at the same time wait for each other here.
CREATE FUNCTION execution.one_booking() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    taken boolean;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtextextended(NEW.account_id || E'\n' || NEW.execution_id, 280));
    EXECUTE format('SELECT EXISTS (SELECT FROM execution.%I WHERE account_id = $1 AND execution_id = $2)', TG_ARGV[0])
        INTO taken USING NEW.account_id, NEW.execution_id;
    IF taken THEN
        RAISE EXCEPTION 'the fill is booked elsewhere' USING ERRCODE = 'unique_violation', CONSTRAINT = 'fill_pkey';
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER fill_booked_once BEFORE INSERT ON execution.fill
    FOR EACH ROW EXECUTE FUNCTION execution.one_booking('outside_fill');
CREATE TRIGGER outside_fill_booked_once BEFORE INSERT ON execution.outside_fill
    FOR EACH ROW EXECUTE FUNCTION execution.one_booking('fill');

-- What a comparison finds of the account itself, which is no fief's, and of an order nobody sent from here, which has
-- the broker's ID alone.
ALTER TABLE execution.difference
    ADD COLUMN broker_order_id text NOT NULL DEFAULT '',
    DROP CONSTRAINT difference_kind_check,
    ADD CONSTRAINT difference_kind_check CHECK (kind IN ('unreported_fill', 'missing_fill', 'unreported_end', 'overbooked', 'unknown_order',
        'still_open', 'other_terms', 'duplicate_order', 'missing_units', 'missing_cash', 'other_units', 'other_cash', 'direct_order'));
