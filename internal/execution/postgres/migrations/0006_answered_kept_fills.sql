-- What the owner says of a kept fill (docs/DESIGN.md D-294), and what the broker said was traded, which a fill of nobody's
-- order needs to be booked on its account.

-- What the report itself says was traded, missing where it says nothing that names one. side, isin and symbol are the
-- intent's.
ALTER TABLE execution.broker_event
    ADD COLUMN said_side   text CHECK (said_side IN ('buy', 'sell')),
    ADD COLUMN said_isin   text CHECK (said_isin <> ''),
    ADD COLUMN said_symbol text CHECK (said_symbol <> ''),
    ADD CONSTRAINT broker_event_said_instrument CHECK ((said_isin IS NULL) = (said_symbol IS NULL));
ALTER TABLE execution.unbooked_fill
    ADD COLUMN said_side   text CHECK (said_side IN ('buy', 'sell')),
    ADD COLUMN said_isin   text CHECK (said_isin <> ''),
    ADD COLUMN said_symbol text CHECK (said_symbol <> ''),
    ADD CONSTRAINT unbooked_fill_said_instrument CHECK ((said_isin IS NULL) = (said_symbol IS NULL));

-- The owner's answer to a fill that is kept, for one fief it may be of: "it isn't this fief's". It ends the keeping for
-- that fief. The fill stays as it was kept, and once every fief it may be of has the answer it is booked in outside_fill,
-- if it can be as it stands.
CREATE TABLE execution.kept_fill_answer (
    account_id   text NOT NULL,
    execution_id text NOT NULL,
    intent_id    text NOT NULL,
    why          text NOT NULL,
    fief_id      text NOT NULL CHECK (fief_id <> ''),
    answer       text NOT NULL CHECK (answer = 'not_the_fiefs'),
    -- Whose answer it is.
    session_id   text NOT NULL CHECK (session_id <> ''),
    answered_at  timestamptz NOT NULL,
    -- The approval that made the fief active again and named the fill, missing until there is one.
    approval_id  text CHECK (approval_id <> ''),
    PRIMARY KEY (account_id, execution_id, intent_id, why, fief_id),
    FOREIGN KEY (account_id, execution_id, intent_id, why) REFERENCES execution.unbooked_fill (account_id, execution_id, intent_id, why)
);
CREATE INDEX kept_fill_answer_unnamed ON execution.kept_fill_answer (fief_id) WHERE approval_id IS NULL;
CREATE TRIGGER kept_fill_answer_named_once BEFORE UPDATE ON execution.kept_fill_answer
    FOR EACH ROW EXECUTE FUNCTION execution.named_once();
CREATE TRIGGER kept_fill_answer_stays BEFORE DELETE OR TRUNCATE ON execution.kept_fill_answer
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
