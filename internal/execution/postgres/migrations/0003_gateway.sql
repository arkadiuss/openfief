-- What the order gateway keeps of the broker's side of an order (docs/DESIGN.md D-247, D-248): the attempts to place it,
-- what the broker reported, the cancels asked for, and the comparisons with the broker's figures. The tables of
-- 0001_execution.sql stay the ledger's own; nothing here changes what is stored in them.

-- One row per intent the gateway tried to place, or stopped before it did. It is written before the broker is called, so
-- a crash leaves the attempt on record, and the primary key is what makes one replica alone make it: whoever adds the
-- row places the order, or withdraws it. An attempt that got no answer by its deadline is looked up at the broker, and
-- another follows only once the broker has shown that it made no order, while it would still know one.
CREATE TABLE execution.placement (
    intent_id  text PRIMARY KEY REFERENCES execution.intent (intent_id),
    fief_id    text NOT NULL CHECK (fief_id <> ''),
    account_id text NOT NULL CHECK (account_id <> ''),
    client_ref text NOT NULL CONSTRAINT placement_client_ref_key UNIQUE CHECK (client_ref <> ''),
    -- sending: the broker is being called, or its answer never came. withdrawn: no order was ever placed. unknown: the
    -- answer never came and the broker may have forgotten the order, so none is placed again and the owner settles it.
    state      text NOT NULL CHECK (state IN ('sending', 'placed', 'rejected', 'withdrawn', 'unknown')),
    attempt    integer NOT NULL CHECK (attempt >= 1),
    -- When the latest attempt began: the broker is asked whether it still remembers what it had then.
    started_at timestamptz NOT NULL,
    -- No call of the attempt is made after it.
    deadline   timestamptz NOT NULL,
    -- The ledger and the broker are both done with the order and agree on it.
    matched_at timestamptz,
    created_at timestamptz NOT NULL,
    changed_at timestamptz NOT NULL
);
CREATE INDEX placement_sending ON execution.placement (created_at) WHERE state = 'sending';
CREATE INDEX placement_unmatched ON execution.placement (account_id) WHERE matched_at IS NULL;

-- How far each account's events were read, in the broker connection's own words.
CREATE TABLE execution.broker_cursor (
    account_id text PRIMARY KEY CHECK (account_id <> ''),
    cursor     text NOT NULL,
    -- When the latest reading that went well began: everything the broker had reported by then is stored.
    read_at    timestamptz
);

-- Every event the broker reported of one of our orders, once, however often it came. received is the order in which the
-- gateway got an order's events, from 1. An event is stored first and booked to the ledger after, so that none is lost
-- between the two; outcome is empty until it is. A not_sent and a done one are the gateway's own: the order was never placed,
-- or the broker's list shows that it is done with it, or the owner says so.
CREATE TABLE execution.broker_event (
    account_id      text NOT NULL,
    client_ref      text NOT NULL CHECK (client_ref <> ''),
    received        bigint NOT NULL CHECK (received >= 1),
    -- What makes it this event: all that a fill or a confirmation says, so a report repeated with a change is another one.
    event_key       text NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('accepted', 'rejected', 'fill', 'cancelled', 'not_sent', 'done')),
    -- The intent whose order it is, missing when we have no record of having sent it.
    intent_id       text REFERENCES execution.intent (intent_id),
    broker_order_id text NOT NULL,
    order_units     execution.units  NOT NULL,
    order_limit     execution.amount NOT NULL,
    -- The limit price's. Only a fill's event may leave it out, with the limit price.
    currency        text NOT NULL CHECK (currency ~ '^[A-Z]{3}$' OR (kind = 'fill' AND currency = '')),
    execution_id    text,
    units           execution.units,
    price           execution.amount,
    fill_currency   text CHECK (fill_currency ~ '^[A-Z]{3}$'),
    -- As the broker reported it, a rebate below zero, and in what currency, empty when it named none: the ledger keeps a
    -- fill whose fee it can't book.
    fee             numeric CHECK (fee > '-Infinity' AND fee < 'Infinity'),
    fee_currency    text CHECK (fee_currency ~ '^[A-Z]{3}$' OR fee_currency = ''),
    -- What a cancel confirms filled in all, under the broker's reference of the confirmation.
    filled          execution.units,
    reference       text,
    -- Missing when the broker gives none, or one of no year there is.
    broker_at       timestamptz,
    received_at     timestamptz NOT NULL,
    booked_at       timestamptz,
    outcome         text NOT NULL DEFAULT '' CHECK (outcome IN ('', 'booked', 'kept', 'repeated', 'stale', 'refused')),
    PRIMARY KEY (account_id, client_ref, received),
    UNIQUE (account_id, client_ref, event_key),
    CONSTRAINT broker_event_fill_whole CHECK ((kind = 'fill') = (num_nulls(execution_id, units, price, fee, fee_currency, fill_currency) = 0)),
    CONSTRAINT broker_event_cancel_whole CHECK ((kind IN ('cancelled', 'not_sent', 'done')) = (num_nulls(filled, reference) = 0)),
    CONSTRAINT broker_event_booked_once CHECK ((outcome = '') = (booked_at IS NULL))
);
CREATE INDEX broker_event_waiting ON execution.broker_event (received_at) WHERE outcome = '';

-- An event of one of our orders that says nothing that can be booked, such as a fill of no units, once: what it says, cut
-- to a length and to what a text can hold, and the hash of all of it. The owner is told of each.
CREATE TABLE execution.unreadable_event (
    account_id  text NOT NULL CHECK (account_id <> ''),
    event_hash  text NOT NULL CHECK (event_hash <> ''),
    client_ref  text NOT NULL,
    kind        text NOT NULL,
    says        text NOT NULL,
    received_at timestamptz NOT NULL,
    PRIMARY KEY (account_id, event_hash)
);

-- What the gateway looks for in the ledger's own tables: intents to place, and fills booked lately.
CREATE INDEX intent_routed ON execution.intent (submitted_at) WHERE state = 'routed';
CREATE INDEX fill_booked ON execution.fill (account_id, booked_at);

-- The cancels asked for, each kept until the broker says the order is done.
CREATE TABLE execution.cancel_request (
    account_id   text NOT NULL,
    client_ref   text NOT NULL CHECK (client_ref <> ''),
    event        text NOT NULL CHECK (event IN ('cancel', 'kill', 'expire')),
    requested_at timestamptz NOT NULL,
    done_at      timestamptz,
    PRIMARY KEY (account_id, client_ref)
);
CREATE INDEX cancel_request_open ON execution.cancel_request (requested_at) WHERE done_at IS NULL;

-- One row per comparison of an account with the broker's figures. A failed one could not read one side or the other, and
-- stands for those after it that failed the same way.
CREATE TABLE execution.reconciliation (
    reconciliation_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id        text NOT NULL CHECK (account_id <> ''),
    -- When it began to read, so it is no newer than that.
    started_at        timestamptz NOT NULL,
    finished_at       timestamptz NOT NULL,
    failed            text NOT NULL CHECK (failed IN ('', 'ledger', 'broker'))
);
CREATE INDEX reconciliation_latest ON execution.reconciliation (account_id, reconciliation_id DESC);
CREATE INDEX reconciliation_complete ON execution.reconciliation (account_id, reconciliation_id DESC) WHERE failed = '';

-- What a comparison found to differ, one row per fief it touches, with both numbers: units, or cash in currency. The
-- events that announce one name its row and never a number (GR-12).
CREATE TABLE execution.difference (
    reconciliation_id bigint  NOT NULL REFERENCES execution.reconciliation (reconciliation_id),
    seq               integer NOT NULL CHECK (seq >= 1),
    kind              text NOT NULL CHECK (kind IN ('unreported_fill', 'missing_fill', 'unreported_end', 'overbooked', 'unknown_order',
        'still_open', 'other_terms', 'duplicate_order', 'missing_units', 'missing_cash')),
    -- Missing for an order that has our reference and no fief we know.
    fief_id           text CHECK (fief_id <> ''),
    intent_id         text CHECK (intent_id <> ''),
    client_ref        text NOT NULL,
    isin              text,
    symbol            text,
    currency          text CHECK (currency ~ '^[A-Z]{3}$'),
    ledger_has        numeric NOT NULL,
    broker_has        numeric NOT NULL,
    since             timestamptz NOT NULL,
    -- It stayed as it was for long enough, so its fief is suspended.
    confirmed         boolean NOT NULL,
    PRIMARY KEY (reconciliation_id, seq)
);

CREATE TRIGGER placement_stays BEFORE DELETE OR TRUNCATE ON execution.placement
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER broker_event_stays BEFORE DELETE OR TRUNCATE ON execution.broker_event
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER unreadable_event_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.unreadable_event
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER cancel_request_stays BEFORE DELETE OR TRUNCATE ON execution.cancel_request
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER reconciliation_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.reconciliation
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER difference_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.difference
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
