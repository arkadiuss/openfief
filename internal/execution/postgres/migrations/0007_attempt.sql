-- The times a fief's agent sent an intent, whatever came of it (docs/DESIGN.md D-242, D-248). Each is written before the
-- owner's market-data provider is asked anything and stays when the intent can't be checked and leaves no row of its own,
-- so the rate limit counts that one too. One fief's attempts are written one after another, each seeing those before it, so
-- what runs at the same time never lets more through than one after another.
--
-- An agent can't fill the table. Once its window is full, the first intent over the limit is rejected as any other, and
-- what comes after it isn't written here. An attempt that no rate limit counts any more is deleted by a later one.
--
-- What becomes of the intents already here (D-161): they stay as they are, and each an agent sent gets its attempt, so it
-- counts. The window it was sent under isn't known, so its own is written as over at once: the store deletes no attempt
-- that the window of today counts either way.
CREATE TABLE execution.attempt (
    attempt_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id      text NOT NULL CHECK (fief_id <> ''),
    -- The ID the agent gave the intent. More than one attempt may have it, and it needn't be an intent.
    intent_id    text NOT NULL CHECK (intent_id <> ''),
    attempted_at timestamptz NOT NULL,
    -- The end of the window it was written under.
    counts_until timestamptz NOT NULL CHECK (counts_until > attempted_at),
    -- Whether the window was full already.
    over_limit   boolean NOT NULL
);
CREATE INDEX attempt_activity ON execution.attempt (fief_id, attempted_at);
CREATE INDEX attempt_over_limit ON execution.attempt (fief_id, attempted_at) WHERE over_limit;
INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, counts_until, over_limit)
    SELECT fief_id, intent_id, submitted_at, submitted_at + interval '1 second', false FROM execution.intent WHERE origin = 'agent'
    ORDER BY submitted_at, intent_id;
CREATE TRIGGER attempt_never_changes BEFORE UPDATE OR TRUNCATE ON execution.attempt
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();

-- The one deletion there is: of an attempt whose window is over, which a later attempt of the same fief proves.
CREATE FUNCTION execution.refuse_deleting_counted_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT FROM execution.attempt a WHERE a.fief_id = OLD.fief_id AND a.attempted_at > OLD.counts_until) THEN
        RAISE EXCEPTION 'execution.attempt: DELETE of one that counts refused' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN OLD;
END
$$;
CREATE TRIGGER attempt_deleted_once_over BEFORE DELETE ON execution.attempt
    FOR EACH ROW EXECUTE FUNCTION execution.refuse_deleting_counted_attempt();

-- The open orders, which a kill looks for: it must not take longer for all the intents that never became one.
CREATE INDEX broker_order_open ON execution.broker_order (intent_id) WHERE state IN ('working', 'partially_filled');
