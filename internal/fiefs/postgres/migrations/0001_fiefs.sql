-- The fiefs context's schema: the fiefs and the budget ledger of their leases (docs/DESIGN.md D-55, D-241). Only the
-- fiefs context reads or writes it. The rules are the domain's (internal/fiefs); the constraints here are the second
-- line of defence, for a bug or a hand-made change. A fief's usage may pass its lease by a fill, the broker's fact
-- (D-247), so no constraint holds it below the lease: the reservation's update does (Store.Reserve).

-- An amount of money, in the currency its fief names, and a number of units. Exact, never negative, NaN or infinite.
CREATE DOMAIN fiefs.amount AS numeric CHECK (VALUE >= 0 AND VALUE < 'Infinity');
CREATE DOMAIN fiefs.units AS numeric CHECK (VALUE >= 0 AND VALUE < 'Infinity');

CREATE TABLE fiefs.fief (
    fief_id   text   PRIMARY KEY CHECK (fief_id <> ''),
    agent_id  text   NOT NULL CHECK (agent_id <> ''),
    sleeve_id text   NOT NULL CHECK (sleeve_id <> ''),
    thesis_id text   NOT NULL CHECK (thesis_id <> ''),
    -- Counts the changes, so that one computed from an earlier state is refused.
    version   bigint NOT NULL CHECK (version >= 1),
    state     text   NOT NULL CHECK (state IN ('proposed', 'approved', 'active', 'suspended', 'revoked', 'closed')),
    -- Empty until the owner approves the fief.
    mode       text NOT NULL CHECK (mode IN ('', 'draft_only', 'manual', 'approve_each', 'autotrade')),
    suspension text NOT NULL CHECK (suspension IN ('', 'kill', 'lease_breach', 'drawdown_limit', 'reconciliation_mismatch')),
    drawdown_limit numeric NOT NULL CHECK (drawdown_limit BETWEEN 0 AND 100),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    lease    fiefs.amount NOT NULL CHECK (lease > 0),
    gains    text NOT NULL CHECK (gains IN ('', 'sweep', 'compound')),
    ceiling  fiefs.amount,
    -- The usage's four parts (D-236). reserved is the sum over the open reservations and exit_reserve over the
    -- holdings, kept here so that a reservation is one conditional update of this row.
    reserved     fiefs.amount NOT NULL,
    cost         fiefs.amount NOT NULL,
    exit_reserve fiefs.amount NOT NULL,
    shortfall    fiefs.amount NOT NULL,
    -- Why the last approval was voided before the fief was activated, by a kill or because the passkey that signed it was
    -- removed (D-239, D-275, D-276). It is kept until the fief leaves proposed again. The approval's terms are gone then:
    -- only the lease asked for stays.
    voided text NOT NULL DEFAULT '' CHECK (voided IN ('', 'kill', 'passkey_removed')),
    -- What a revoked fief handed over to the owner, and when (D-239).
    handed_over_at   timestamptz,
    handed_over_cost fiefs.amount,
    handed_over_exit fiefs.amount,
    created_at timestamptz NOT NULL,
    changed_at timestamptz NOT NULL,
    CONSTRAINT fief_approved_has_terms CHECK (state IN ('proposed', 'closed') OR (mode <> '' AND gains <> '' AND drawdown_limit > 0)),
    CONSTRAINT fief_voided_has_no_terms CHECK (voided = '' OR (state = 'proposed' AND mode = '' AND drawdown_limit = 0 AND ceiling IS NULL)),
    CONSTRAINT fief_suspended_has_cause CHECK ((state = 'suspended') = (suspension <> '')),
    CONSTRAINT fief_compounds_to_ceiling CHECK ((gains = 'compound') = (ceiling IS NOT NULL) AND (ceiling IS NULL OR ceiling >= lease)),
    CONSTRAINT fief_unopened_uses_nothing CHECK (state NOT IN ('proposed', 'approved', 'closed') OR reserved + cost + exit_reserve = 0),
    CONSTRAINT fief_handed_over_whole CHECK (
        (handed_over_at IS NULL) = (handed_over_cost IS NULL) AND (handed_over_at IS NULL) = (handed_over_exit IS NULL)
        AND (handed_over_at IS NULL OR (state = 'revoked' AND reserved + cost + exit_reserve = 0)))
);
CREATE INDEX fief_sleeve ON fiefs.fief (sleeve_id);

-- One row per reservation, named by the intent it is held for: an intent reserves once, so it never has two open. A
-- released one stays, as it was when it was released, and is never opened again.
CREATE TABLE fiefs.reservation (
    reservation_id text   PRIMARY KEY CHECK (reservation_id <> ''),
    fief_id        text   NOT NULL REFERENCES fiefs.fief (fief_id),
    made           bigint GENERATED ALWAYS AS IDENTITY,
    side           text   NOT NULL CHECK (side IN ('buy', 'sell')),
    isin           text   NOT NULL,
    symbol         text   NOT NULL,
    -- What is still to buy or sell, and what is still held of the lease for it.
    units          fiefs.units  NOT NULL,
    limit_price    fiefs.amount NOT NULL CHECK (limit_price > 0),
    notional       fiefs.amount NOT NULL,
    exit_reserve   fiefs.amount NOT NULL,
    -- A sale's alone: the units a cancel gave back, and the exit-fee reserve it claimed for how many units.
    unsold         fiefs.units  NOT NULL,
    claimed        fiefs.amount NOT NULL,
    claimed_units  fiefs.units  NOT NULL,
    made_at        timestamptz  NOT NULL,
    released_at    timestamptz,
    CONSTRAINT reservation_buy_claims_nothing CHECK (side = 'sell' OR unsold + claimed + claimed_units = 0)
);
CREATE INDEX reservation_open ON fiefs.reservation (fief_id) WHERE released_at IS NULL;

CREATE TABLE fiefs.holding (
    fief_id        text NOT NULL REFERENCES fiefs.fief (fief_id),
    isin           text NOT NULL,
    symbol         text NOT NULL,
    units          fiefs.units  NOT NULL CHECK (units > 0),
    -- The units the open sales still sell. It may pass units only after a sale filled past the fief's holdings.
    reserved_units fiefs.units  NOT NULL,
    -- The exit-fee reserve of the units no sale claimed, and what it lacks (D-241).
    exit_reserve   fiefs.amount NOT NULL,
    lacks          fiefs.amount NOT NULL,
    PRIMARY KEY (fief_id, isin, symbol)
);

-- The lots of a fief's holdings, each opened by the fill of a buy. Their cost adds up to the fief's.
CREATE TABLE fiefs.lot (
    execution_id text NOT NULL CHECK (execution_id <> ''),
    fief_id      text NOT NULL,
    isin         text NOT NULL,
    symbol       text NOT NULL,
    opened       date NOT NULL,
    units        fiefs.units  NOT NULL CHECK (units > 0),
    cost         fiefs.amount NOT NULL,
    -- When the broker filled the buy. Nothing sorts by it yet: two lots of one day are sold by their IDs, as the account's
    -- ledger sells them.
    opened_at    timestamptz,
    PRIMARY KEY (fief_id, execution_id),
    FOREIGN KEY (fief_id, isin, symbol) REFERENCES fiefs.holding (fief_id, isin, symbol) DEFERRABLE INITIALLY DEFERRED
);

-- One row per fill booked, under its account and the broker's execution ID, so a fill is booked once (D-247) and two
-- brokers may use the same ID, with what it sold that the fief didn't hold. What it swept or compounded is in
-- cash_flow. A fief trades on one account, so the ID alone names a fill within it.
CREATE TABLE fiefs.booking (
    account_id            text NOT NULL CHECK (account_id <> ''),
    execution_id          text NOT NULL CHECK (execution_id <> ''),
    fief_id               text NOT NULL REFERENCES fiefs.fief (fief_id),
    reservation_id        text NOT NULL REFERENCES fiefs.reservation (reservation_id),
    unattributed_units    fiefs.units  NOT NULL,
    unattributed_proceeds fiefs.amount NOT NULL,
    booked_at             timestamptz  NOT NULL,
    PRIMARY KEY (account_id, execution_id),
    CONSTRAINT booking_fief_fill UNIQUE (fief_id, execution_id)
);

-- Every breach on a fief's history, numbered from 1. execution_id is empty for one raised outside a fill.
CREATE TABLE fiefs.breach (
    fief_id      text    NOT NULL REFERENCES fiefs.fief (fief_id),
    seq          integer NOT NULL CHECK (seq >= 1),
    kind         text    NOT NULL CHECK (kind IN ('past_limit', 'past_order', 'past_reservation', 'past_lease', 'past_holdings', 'past_fee_schedule', 'fee_not_checked')),
    execution_id text    NOT NULL,
    raised_at    timestamptz NOT NULL,
    PRIMARY KEY (fief_id, seq)
);

-- Every flow of cash between a fief and its sleeve, and every change of its lease, one dated row each: the lease it
-- opened with, each time the owner raised or lowered it, each gain compounded into it or swept out of it, and each
-- top-up, by what it filled of the shortfall. The lease is what opened, raised, lowered and compounded add up to.
CREATE TABLE fiefs.cash_flow (
    flow_id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id      text NOT NULL REFERENCES fiefs.fief (fief_id),
    kind         text NOT NULL CHECK (kind IN ('opened', 'raised', 'lowered', 'compounded', 'swept', 'topped_up')),
    amount       fiefs.amount NOT NULL CHECK (amount > 0),
    -- Whether it moved money into or out of an open fief, which moves the drawdown limit's peak too (D-272).
    moves_value  boolean NOT NULL GENERATED ALWAYS AS (kind IN ('raised', 'lowered', 'swept', 'topped_up')) STORED,
    -- The fill whose gain it is.
    execution_id text,
    at           timestamptz NOT NULL,
    FOREIGN KEY (fief_id, execution_id) REFERENCES fiefs.booking (fief_id, execution_id),
    CONSTRAINT cash_flow_gain_has_fill CHECK ((kind IN ('compounded', 'swept')) = (execution_id IS NOT NULL))
);
CREATE INDEX cash_flow_fief ON fiefs.cash_flow (fief_id, flow_id);

-- The fief's value just before and just after each flow that moved money, at the same prices, and the drawdown limit's
-- peak after it (D-272), given once. A sweep is stored without waiting for it, so one with no row here is still to be
-- valued, and until it is, nothing that needs the fief's peak goes through.
CREATE TABLE fiefs.flow_value (
    flow_id      bigint PRIMARY KEY REFERENCES fiefs.cash_flow (flow_id),
    value_before fiefs.amount NOT NULL,
    value_after  fiefs.amount NOT NULL,
    peak_after   fiefs.amount NOT NULL CHECK (peak_after > 0),
    valued_at    timestamptz NOT NULL
);

-- Every decision that set a fief's mode, settings or lease, with the approval it was made on and all of them as they
-- were after it (D-244, D-265, D-267): the fief's row has only the current ones.
CREATE TABLE fiefs.decision (
    decision_id  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id      text NOT NULL REFERENCES fiefs.fief (fief_id),
    event        text NOT NULL CHECK (event IN ('approve', 'change_lease', 'change_mode', 'change_settings', 'reapprove')),
    -- Empty for a decision that needed none, such as a lowered mode.
    approval_ref text NOT NULL CHECK (approval_ref <> '' OR event NOT IN ('approve', 'reapprove')),
    -- Whether the fief's account had a trading connection, for a decision that sets the mode (D-269).
    trading_connection boolean,
    mode           text NOT NULL,
    gains          text NOT NULL,
    ceiling        fiefs.amount,
    drawdown_limit numeric NOT NULL CHECK (drawdown_limit BETWEEN 0 AND 100),
    lease          fiefs.amount NOT NULL CHECK (lease > 0),
    decided_at     timestamptz NOT NULL,
    -- What was asked for, so that the same change asked for again on its approval is known from another one, and what of a
    -- reactivation's top-up stayed in the sleeve.
    asked          text NOT NULL DEFAULT '',
    top_up_rest    fiefs.amount,
    CONSTRAINT decision_mode_knows_connection CHECK ((event IN ('approve', 'change_mode', 'reapprove')) = (trading_connection IS NOT NULL))
);
CREATE INDEX decision_fief ON fiefs.decision (fief_id, decision_id);
-- An approval is used once (D-276). One the owner gave for clearing a kill and approving its one fief again (D-275) is
-- used once here and once in kill_clear.
CREATE UNIQUE INDEX decision_approval ON fiefs.decision (approval_ref) WHERE approval_ref <> '';

-- The units a revoked fief handed over to the owner, per instrument.
CREATE TABLE fiefs.handed_over (
    fief_id text NOT NULL REFERENCES fiefs.fief (fief_id),
    isin    text NOT NULL,
    symbol  text NOT NULL,
    units   fiefs.units NOT NULL CHECK (units > 0),
    PRIMARY KEY (fief_id, isin, symbol)
);

-- The kills (D-245), of everything, of a sleeve and of an agent, a row for each time one was asked for, also while one
-- of the same scope stands. A kill stands from the commit of its row until it has a row in kill_clear. The row is one
-- insert under an ID nobody else can take, so it waits for nobody. Whatever gives a fief authority reads those over it,
-- under a lock that the kill waits for once its row is there (Store.PassBarrier).
CREATE TABLE fiefs.kill (
    kill_id  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    scope    text NOT NULL CHECK (scope IN ('global', 'sleeve', 'agent')),
    -- The sleeve or the agent; empty for everything.
    scope_id text NOT NULL,
    -- The kills of its scope that stood when it was recorded, which clearing it clears too. An ID alone doesn't say it:
    -- one that commits late has a lower ID than a kill the owner saw without it.
    stood    bigint[] NOT NULL DEFAULT '{}',
    at       timestamptz NOT NULL,
    CONSTRAINT kill_names_scope CHECK ((scope = 'global') = (scope_id = ''))
);
CREATE INDEX kill_scope ON fiefs.kill (scope, scope_id);

-- How far a kill has come: its event is in the outbox (told), and no fief in its scope is active or approved any more nor
-- can become so (finished). One that stands without both is unfinished, and any replica goes on with it.
CREATE TABLE fiefs.kill_step (
    kill_id bigint NOT NULL REFERENCES fiefs.kill (kill_id),
    step    text   NOT NULL CHECK (step IN ('told', 'finished')),
    at      timestamptz NOT NULL,
    PRIMARY KEY (kill_id, step)
);

-- The kills the owner cleared, each once: the newest they saw and those that stood when it began. An approval clears one
-- kill it saw (D-276), and never one that came after.
CREATE TABLE fiefs.kill_clear (
    kill_id      bigint PRIMARY KEY REFERENCES fiefs.kill (kill_id),
    seen_kill_id bigint NOT NULL REFERENCES fiefs.kill (kill_id),
    approval_ref text   NOT NULL CHECK (approval_ref <> ''),
    at           timestamptz NOT NULL,
    CONSTRAINT kill_clear_was_seen CHECK (kill_id <= seen_kill_id)
);
CREATE UNIQUE INDEX kill_clear_approval ON fiefs.kill_clear (approval_ref) WHERE kill_id = seen_kill_id;

-- What happened is never changed or removed, as in the ledger schema: a trigger binds every role, the owner included.
CREATE FUNCTION fiefs.refuse_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'fiefs.%: % refused', TG_TABLE_NAME, TG_OP USING ERRCODE = 'restrict_violation';
END
$$;

CREATE TRIGGER booking_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.booking
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER breach_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.breach
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER handed_over_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.handed_over
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER cash_flow_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.cash_flow
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER flow_value_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.flow_value
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER kill_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.kill
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER kill_step_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.kill_step
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER kill_clear_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.kill_clear
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER decision_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.decision
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER fief_stays BEFORE DELETE OR TRUNCATE ON fiefs.fief
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER reservation_stays BEFORE DELETE OR TRUNCATE ON fiefs.reservation
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
CREATE TRIGGER reservation_released_stays BEFORE UPDATE ON fiefs.reservation
    FOR EACH ROW WHEN (OLD.released_at IS NOT NULL) EXECUTE FUNCTION fiefs.refuse_change();
