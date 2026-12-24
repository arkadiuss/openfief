-- The execution context's schema: the intents of the fiefs' agents, the policy decisions on them, their orders and the
-- orders' fills (docs/DESIGN.md D-55, D-247, D-249). Only the execution context reads or writes it. The rules are the
-- domain's (internal/execution); the constraints here are the second line of defence. What an intent reserves of its
-- fief is in the fiefs schema, under the intent's ID.

-- An amount of money, in the currency its intent names, and a number of units. Exact, never negative, NaN or infinite.
CREATE DOMAIN execution.amount AS numeric CHECK (VALUE >= 0 AND VALUE < 'Infinity');
CREATE DOMAIN execution.units AS numeric CHECK (VALUE >= 0 AND VALUE < 'Infinity');

CREATE TABLE execution.intent (
    intent_id      text PRIMARY KEY CHECK (intent_id <> ''),
    fief_id        text NOT NULL CHECK (fief_id <> ''),
    origin         text NOT NULL CHECK (origin IN ('agent', 'sell_all')),
    side           text NOT NULL CHECK (side IN ('buy', 'sell')),
    isin           text NOT NULL,
    symbol         text NOT NULL,
    units          execution.units  NOT NULL CHECK (units > 0),
    limit_price    execution.amount NOT NULL CHECK (limit_price > 0),
    currency       text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    thesis_version integer NOT NULL,
    state          text NOT NULL CHECK (state IN ('rejected', 'reserved', 'awaiting_approval', 'released', 'routed')),
    route          text NOT NULL CHECK (route IN ('', 'broker', 'by_hand')),
    submitted_at   timestamptz NOT NULL,
    changed_at     timestamptz NOT NULL,
    -- When the intent is too late to be routed, missing for never, and the fee its agent expected, in its currency, missing
    -- for the owner's own.
    expires_at     timestamptz,
    max_fee        execution.amount,
    CONSTRAINT intent_routed_has_route CHECK (state NOT IN ('rejected', 'reserved', 'awaiting_approval') OR route = ''),
    CONSTRAINT intent_route_named CHECK (state <> 'routed' OR route <> '')
);
CREATE INDEX intent_activity ON execution.intent (fief_id, submitted_at);
CREATE INDEX intent_open ON execution.intent (fief_id) WHERE state IN ('reserved', 'awaiting_approval', 'routed');
-- Those of every fief that hold a reservation and are no order yet, which a restart looks for.
CREATE INDEX intent_waiting ON execution.intent (submitted_at) WHERE state IN ('reserved', 'awaiting_approval');

-- The decision on each intent, never changed: what the rules said, and the reservation an allow made. The unique
-- reservation keeps two intents from sharing one.
CREATE TABLE execution.policy_decision (
    intent_id      text PRIMARY KEY REFERENCES execution.intent (intent_id),
    outcome        text   NOT NULL CHECK (outcome IN ('allow', 'deny')),
    rules          text[] NOT NULL,
    policy_version text   NOT NULL CHECK (policy_version <> ''),
    reservation_id text   UNIQUE,
    -- The quote the price band judged the intent against, all missing when it judged none (D-278): what one unit costs, what
    -- that price is, how many trading days old, and the smallest step, zero when it isn't known.
    band_price     execution.amount CHECK (band_price > 0),
    band_currency  text CHECK (band_currency ~ '^[A-Z]{3}$'),
    band_basis     text CHECK (band_basis IN ('session', 'last_close', 'last_close_in_session')),
    band_age_days  integer CHECK (band_age_days >= 0),
    band_tick      numeric,
    decided_at     timestamptz NOT NULL,
    CONSTRAINT decision_deny_names_rule CHECK (outcome <> 'deny' OR cardinality(rules) > 0),
    CONSTRAINT decision_only_allow_reserves CHECK ((outcome = 'allow') = (reservation_id IS NOT NULL)),
    CONSTRAINT decision_quotes_whole CHECK (num_nulls(band_price, band_currency, band_basis, band_age_days, band_tick) IN (0, 5))
);

-- The rules' second decision, on an intent about to be routed, never changed (D-277): an allow that routed it or the deny
-- that released it. The first one names its reservation.
CREATE TABLE execution.routing_decision (
    intent_id      text PRIMARY KEY REFERENCES execution.intent (intent_id),
    outcome        text   NOT NULL CHECK (outcome IN ('allow', 'deny')),
    rules          text[] NOT NULL,
    policy_version text   NOT NULL CHECK (policy_version <> ''),
    -- The quote the price band judged the intent against, all missing when it judged none (D-278): what one unit costs, what
    -- that price is, how many trading days old, and the smallest step, zero when it isn't known.
    band_price     execution.amount CHECK (band_price > 0),
    band_currency  text CHECK (band_currency ~ '^[A-Z]{3}$'),
    band_basis     text CHECK (band_basis IN ('session', 'last_close', 'last_close_in_session')),
    band_age_days  integer CHECK (band_age_days >= 0),
    band_tick      numeric,
    decided_at     timestamptz NOT NULL,
    -- The owner's approval that asked for it, missing for an intent of a fief in autotrade mode.
    approval_ref   text CHECK (approval_ref <> ''),
    CONSTRAINT routing_deny_names_rule CHECK (outcome <> 'deny' OR cardinality(rules) > 0),
    CONSTRAINT routing_quotes_whole CHECK (num_nulls(band_price, band_currency, band_basis, band_age_days, band_tick) IN (0, 5))
);

-- An approval is used once (D-276).
CREATE UNIQUE INDEX routing_decision_approval ON execution.routing_decision (approval_ref);

-- The one order of a routed intent. An order cancelled before the broker accepted it has no broker ID.
CREATE TABLE execution.broker_order (
    intent_id        text PRIMARY KEY REFERENCES execution.intent (intent_id),
    account_id       text NOT NULL,
    broker_order_id  text NOT NULL,
    units            execution.units  NOT NULL CHECK (units > 0),
    limit_price      execution.amount NOT NULL CHECK (limit_price > 0),
    state            text NOT NULL CHECK (state IN ('working', 'partially_filled', 'filled', 'cancelled', 'committed', 'reconciled')),
    -- What the broker's cancel confirmed filled in all, as its last confirmation says.
    confirmed_filled execution.units NOT NULL,
    -- The owner settled it at what was booked: the confirmed fills that never came are awaited no longer.
    settled          boolean NOT NULL,
    for_reconciler   boolean NOT NULL,
    created_at       timestamptz NOT NULL,
    changed_at       timestamptz NOT NULL,
    UNIQUE (intent_id, account_id)
);
CREATE UNIQUE INDEX broker_order_broker_id ON execution.broker_order (account_id, broker_order_id) WHERE broker_order_id <> '';

-- Every confirmation of an order's cancel that was taken, in the order they were: the first, and those that corrected
-- it (D-279). broker_at is the broker's own time of one, where it gives it, and received the order the connector got
-- them in.
CREATE TABLE execution.confirmation (
    intent_id   text NOT NULL REFERENCES execution.broker_order (intent_id),
    seq         integer NOT NULL CHECK (seq >= 1),
    filled      execution.units NOT NULL,
    reference   text NOT NULL CHECK (reference <> ''),
    broker_at   timestamptz,
    received    bigint NOT NULL CHECK (received >= 1),
    recorded_at timestamptz NOT NULL,
    PRIMARY KEY (intent_id, seq),
    UNIQUE (intent_id, received)
);

-- One row per fill the broker reported, under its account and execution ID, so a fill reported again is not a second
-- one (D-247), and one of another broker's with the same ID is not taken for it.
CREATE TABLE execution.fill (
    account_id   text NOT NULL CHECK (account_id <> ''),
    execution_id text NOT NULL CHECK (execution_id <> ''),
    intent_id    text NOT NULL,
    seq          integer NOT NULL CHECK (seq >= 1),
    units        execution.units  NOT NULL CHECK (units > 0),
    price        execution.amount NOT NULL CHECK (price > 0),
    fee          execution.amount NOT NULL,
    filled_at    timestamptz NOT NULL,
    booked_at    timestamptz NOT NULL,
    PRIMARY KEY (account_id, execution_id),
    UNIQUE (intent_id, seq),
    FOREIGN KEY (intent_id, account_id) REFERENCES execution.broker_order (intent_id, account_id)
);

-- The fills no fief took, each with all that booking it to the account's ledger takes: those of a fief handed over or
-- closed, which are the account's own and are in fill too, with their order, and those of an intent never routed, which
-- the reconciler has to explain (D-247). One of the latter kept under a wrong intent never stands in the way of the
-- right one's, so the intent is part of the key. An unreadable one waits for rows of its fief, intent or order to be
-- repaired, and is done once it is in fill or has a row with another reason. Its side and instrument are its intent's,
-- and missing here if that was what couldn't be read.
--
-- Those whose fee is below zero, a rebate, or in another currency, and those with no time, can't be booked by what they say
-- themselves. How such a fee counts against the lease isn't decided.
--
-- The other three kinds are of a report that doesn't fit: another account than the fief's, an intent there is none of,
-- or an order that can't be the intent's. What the report lacks is empty or missing here. A row of any kind but
-- outside_fief whose fill is in fill was booked on another report, and is done.
CREATE TABLE execution.unbooked_fill (
    account_id      text NOT NULL,
    execution_id    text NOT NULL CHECK (execution_id <> ''),
    intent_id       text NOT NULL,
    why             text NOT NULL CHECK (why IN ('outside_fief', 'unexplained', 'unreadable', 'other_account', 'unknown_intent', 'invalid_order',
                                              'fee_not_bookable', 'no_time')),
    -- Every kind but one names an intent there is.
    known_intent    text GENERATED ALWAYS AS (CASE WHEN why <> 'unknown_intent' THEN intent_id END) STORED REFERENCES execution.intent (intent_id),
    fief_id         text CHECK (fief_id <> ''),
    broker_order_id text NOT NULL,
    side            text CHECK (side IN ('buy', 'sell')),
    isin            text,
    symbol          text,
    units           execution.units  NOT NULL CHECK (units > 0),
    price           execution.amount NOT NULL CHECK (price > 0),
    -- As the broker reported it, a rebate below zero, and in what currency, missing when it named none.
    fee             numeric NOT NULL CHECK (fee > '-Infinity' AND fee < 'Infinity'),
    fee_currency    text CHECK (fee_currency ~ '^[A-Z]{3}$'),
    -- The order's quantity and limit price as the report named them: a fill may start the intent's order.
    order_units     execution.units,
    order_limit     execution.amount,
    currency        text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    -- Missing when the report has no time, or one of no year there is.
    filled_at       timestamptz,
    kept_at         timestamptz NOT NULL,
    PRIMARY KEY (account_id, execution_id, intent_id, why),
    CONSTRAINT unbooked_fill_names_fief CHECK (why = 'unknown_intent' OR fief_id IS NOT NULL),
    CONSTRAINT unbooked_fill_names_time CHECK (why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable') OR filled_at IS NOT NULL),
    CONSTRAINT unbooked_fill_names_fee CHECK (why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable')
        OR (fee >= 0 AND fee_currency = currency AND fee_currency IS NOT NULL)),
    CONSTRAINT unbooked_fill_names_order CHECK (why IN ('unknown_intent', 'invalid_order')
        OR (account_id <> '' AND broker_order_id <> '' AND order_units IS NOT NULL AND order_limit IS NOT NULL)),
    CONSTRAINT unbooked_fill_names_instrument CHECK (why NOT IN ('outside_fief', 'unexplained') OR (side IS NOT NULL AND isin IS NOT NULL AND symbol IS NOT NULL))
);
CREATE UNIQUE INDEX unbooked_fill_outside_once ON execution.unbooked_fill (account_id, execution_id) WHERE why = 'outside_fief';
CREATE UNIQUE INDEX unbooked_fill_unreadable_once ON execution.unbooked_fill (account_id, execution_id) WHERE why = 'unreadable';
CREATE INDEX unbooked_fill_unreadable ON execution.unbooked_fill (fief_id) WHERE why = 'unreadable';

-- What happened is never changed or removed, as in the ledger schema: a trigger binds every role, the owner included.
CREATE FUNCTION execution.refuse_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'execution.%: % refused', TG_TABLE_NAME, TG_OP USING ERRCODE = 'restrict_violation';
END
$$;

CREATE TRIGGER policy_decision_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.policy_decision
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER routing_decision_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.routing_decision
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER confirmation_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.confirmation
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER fill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.fill
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER unbooked_fill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.unbooked_fill
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER intent_stays BEFORE DELETE OR TRUNCATE ON execution.intent
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER broker_order_stays BEFORE DELETE OR TRUNCATE ON execution.broker_order
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
