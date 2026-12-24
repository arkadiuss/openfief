-- Every time a fief's agent sent an intent, whatever came of it (docs/DESIGN.md D-242, D-248). It is written before the
-- owner's market-data provider is asked anything and stays when the intent can't be checked and leaves no row of its own,
-- so the rate limit counts that one too. An attempt counts those before it by its ID, which one agent's attempts get in
-- the order they are committed, so what runs at the same time never lets more through than one after another.
--
-- What becomes of the intents already here (D-161): they stay as they are. One without an attempt is counted by its own
-- row, so nothing is filled in.
CREATE TABLE execution.attempt (
    attempt_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id      text NOT NULL CHECK (fief_id <> ''),
    -- The ID the agent gave the intent. More than one attempt may have it, and it needn't be an intent.
    intent_id    text NOT NULL CHECK (intent_id <> ''),
    attempted_at timestamptz NOT NULL
);
CREATE INDEX attempt_activity ON execution.attempt (fief_id, attempted_at);
CREATE INDEX attempt_intent ON execution.attempt (intent_id);
CREATE TRIGGER attempt_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.attempt
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
