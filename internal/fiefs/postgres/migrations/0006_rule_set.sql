-- The rule sets of the fiefs (docs/DESIGN.md D-240, D-242): the scope and the parameters of the pre-trade rules that the
-- owner set for each, every version kept. The latest is the one that holds, and none is ever changed: a policy decision
-- names the version it was made with. The rules are the domain's (internal/fiefs); the constraints here are the second
-- line of defence.
--
-- What becomes of the fiefs already here (D-161): each stays as it is, without a rule set, since nothing here may choose
-- one for the owner. No intent of such a fief can be checked, so none is taken, until the owner approves its first.
CREATE TABLE fiefs.rule_set (
    fief_id  text    NOT NULL REFERENCES fiefs.fief (fief_id),
    version  integer NOT NULL CHECK (version >= 1),
    -- The instruments the agent may trade, each an ISIN and, at the same place in the other list, the symbol of the one
    -- listing of it that is meant. Another listing of the ISIN isn't allowed by it.
    isins       text[] NOT NULL CHECK (cardinality(isins) > 0 AND array_position(isins, NULL) IS NULL),
    symbols     text[] NOT NULL CHECK (array_position(symbols, NULL) IS NULL AND array_position(symbols, '') IS NULL),
    -- The sides it may trade on.
    sides       text[] NOT NULL CHECK (cardinality(sides) > 0 AND sides <@ ARRAY['buy', 'sell']),
    -- The lease's, which both amounts are in.
    currency     text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    -- The most one intent is worth at its limit.
    max_notional fiefs.amount NOT NULL CHECK (max_notional > 0),
    -- The first moment nothing is accepted any more.
    expires_at   timestamptz NOT NULL CHECK (isfinite(expires_at)),
    -- The price band on each side of the latest quote, in percent of it (D-243).
    band_percent numeric NOT NULL CHECK (band_percent > 0 AND band_percent < 100),
    -- The rate limit: so many intents in a window of so many seconds.
    max_intents    bigint NOT NULL CHECK (max_intents >= 1),
    window_seconds bigint NOT NULL CHECK (window_seconds >= 1),
    -- The lowest average daily turnover, zero for the rule switched off (D-273).
    min_turnover fiefs.amount NOT NULL,
    -- The owner's approval of it, empty for one that only tightened the one before.
    approval_ref text NOT NULL,
    set_at       timestamptz NOT NULL,
    PRIMARY KEY (fief_id, version),
    CONSTRAINT rule_set_instruments_are_whole CHECK (cardinality(symbols) = cardinality(isins)),
    CONSTRAINT rule_set_first_is_approved CHECK (version > 1 OR approval_ref <> '')
);
CREATE TRIGGER rule_set_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.rule_set
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();

-- A change of the rule set is a decision of the fief too, so that its approval is used once among all of them (D-276).
ALTER TABLE fiefs.decision
    DROP CONSTRAINT decision_event_check,
    ADD CONSTRAINT decision_event_check CHECK (event IN ('approve', 'change_lease', 'change_mode', 'change_settings', 'change_rules', 'reapprove'));
