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

-- The transaction that is the order's fill: one for an order, and one order for it, for good. says is what the import said
-- of it then, to tell when it says something else.
CREATE TABLE execution.hand_fill (
    account_id text NOT NULL,
    trade_id   text NOT NULL CHECK (trade_id <> ''),
    intent_id  text NOT NULL UNIQUE REFERENCES execution.placed_by_hand (intent_id),
    says       text NOT NULL CHECK (says <> ''),
    matched_at timestamptz NOT NULL,
    PRIMARY KEY (account_id, trade_id)
);

-- The owner's answer to whether a transaction is the order of an intent that waited for them.
CREATE TABLE execution.hand_answer (
    account_id   text NOT NULL,
    trade_id     text NOT NULL CHECK (trade_id <> ''),
    intent_id    text NOT NULL REFERENCES execution.intent (intent_id),
    is_the_order boolean NOT NULL,
    session_id   text NOT NULL CHECK (session_id <> ''),
    answered_at  timestamptz NOT NULL,
    PRIMARY KEY (account_id, trade_id, intent_id)
);

-- What the owner was told of an order and a transaction, each once. trade_id is empty for an order with none, and says is
-- what the import says of one that changed, empty for one it lost.
CREATE TABLE execution.hand_told (
    account_id text NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('by_hand.held', 'by_hand.missing', 'by_hand.import_changed')),
    intent_id  text NOT NULL REFERENCES execution.intent (intent_id),
    trade_id   text NOT NULL,
    says       text NOT NULL,
    told_at    timestamptz NOT NULL,
    PRIMARY KEY (account_id, kind, intent_id, trade_id, says)
);

CREATE TRIGGER placed_by_hand_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.placed_by_hand
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_fill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_fill
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_answer_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_answer
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER hand_told_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.hand_told
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
