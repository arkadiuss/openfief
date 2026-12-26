-- The orders the owner places by hand at an institution, and the transactions of the account's import that are their fills
-- (docs/DESIGN.md D-291). A transaction is named by a hash of its key in the ledger (execution.TradeID).

-- The owner's word that they placed an intent's order, on the day they say.
CREATE TABLE execution.placed_by_hand (
    intent_id  text PRIMARY KEY REFERENCES execution.intent (intent_id),
    fief_id    text NOT NULL CHECK (fief_id <> ''),
    account_id text NOT NULL CHECK (account_id <> ''),
    placed_on  date NOT NULL,
    session_id text NOT NULL CHECK (session_id <> ''),
    marked_at  timestamptz NOT NULL
);
CREATE INDEX placed_by_hand_account ON execution.placed_by_hand (account_id, marked_at);

-- The owner's later word that it was another day, the last one standing.
CREATE TABLE execution.placed_day (
    intent_id  text NOT NULL REFERENCES execution.placed_by_hand (intent_id),
    seq        integer NOT NULL CHECK (seq >= 1),
    placed_on  date NOT NULL,
    session_id text NOT NULL CHECK (session_id <> ''),
    said_at    timestamptz NOT NULL,
    PRIMARY KEY (intent_id, seq)
);

-- The transaction that is the order's fill: one for an order, and one order for it, for good, with all that the
-- import said of it then: its fill is booked from this row, whatever became of the import since.
CREATE TABLE execution.hand_fill (
    account_id   text NOT NULL,
    trade_id     text NOT NULL CHECK (trade_id <> ''),
    intent_id    text NOT NULL UNIQUE REFERENCES execution.placed_by_hand (intent_id),
    side         text NOT NULL CHECK (side IN ('buy', 'sell')),
    isin         text NOT NULL,
    symbol       text NOT NULL,
    units        execution.units  NOT NULL CHECK (units > 0),
    total        execution.amount NOT NULL CHECK (total > 0),
    currency     text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    fee          numeric NOT NULL CHECK (fee > '-Infinity' AND fee < 'Infinity'),
    fee_currency text NOT NULL CHECK (fee_currency ~ '^[A-Z]{3}$'),
    dated        date NOT NULL,
    matched_at   timestamptz NOT NULL,
    PRIMARY KEY (account_id, trade_id)
);

-- The owner's answer to whether a transaction is the order of an intent. One that is, though another transaction is the
-- order's fill, is that one under another name: the import had lost it.
CREATE TABLE execution.hand_answer (
    account_id   text NOT NULL,
    trade_id     text NOT NULL CHECK (trade_id <> ''),
    intent_id    text NOT NULL REFERENCES execution.intent (intent_id),
    is_the_order boolean NOT NULL,
    session_id   text NOT NULL CHECK (session_id <> ''),
    answered_at  timestamptz NOT NULL,
    PRIMARY KEY (account_id, trade_id, intent_id)
);

-- What was noted of an order and a transaction, in the order it was: the owner is told what says something else than the
-- last row of the same three. trade_id is empty for an order with none. says is why a transaction is held, empty once it
-- isn't any more; the day of an order whose transaction is missing; and what the import says of one that changed, empty
-- for one it lost.
CREATE TABLE execution.hand_told (
    seq        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id text NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('by_hand.held', 'by_hand.missing', 'by_hand.import_changed')),
    intent_id  text NOT NULL REFERENCES execution.intent (intent_id),
    trade_id   text NOT NULL,
    says       text NOT NULL,
    told_at    timestamptz NOT NULL
);
CREATE INDEX hand_told_account ON execution.hand_told (account_id, kind, intent_id, trade_id, seq);
CREATE INDEX hand_told_intent ON execution.hand_told (intent_id, trade_id, seq) WHERE kind = 'by_hand.held';

-- What the units of a fill cost or brought in all, where the report says that and no price: price is then worked out from
-- it and rounded.
ALTER TABLE execution.fill ADD COLUMN total execution.amount CHECK (total > 0);
ALTER TABLE execution.unbooked_fill ADD COLUMN total execution.amount CHECK (total > 0);
ALTER TABLE execution.outside_fill ADD COLUMN total execution.amount CHECK (total > 0);

CREATE TRIGGER placed_by_hand_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.placed_by_hand
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER placed_day_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.placed_day
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_fill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_fill
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_answer_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_answer
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_told_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_told
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
