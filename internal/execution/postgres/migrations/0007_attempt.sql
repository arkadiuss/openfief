-- The times a fief's agent sent an intent, whatever came of it (docs/DESIGN.md D-242, D-248). Each is written before the
-- owner's market-data provider is asked anything and stays when the intent can't be checked and leaves no row of its own,
-- so the rate limit counts that one too. One fief's attempts are written one after another, each seeing those before it, so
-- what runs at the same time never lets more through than one after another.
--
-- An agent can't fill the table. Once its window is full, the first intent over the limit is rejected as any other, and
-- what comes after it isn't written here. An attempt older than the longest window a rate limit can have, seven days
-- (fiefs.MaxRateWindow), is deleted by a later one. A younger one is kept, however short the window is: the owner may
-- lengthen it, and that has to hold at once.
--
-- What becomes of the intents already here (D-161): they stay as they are, and each an agent sent gets its attempt, so it
-- counts. An ID longer than an attempt may have is stood in for by its hash, which only has to be there.
CREATE TABLE execution.attempt (
    attempt_id   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id      text NOT NULL CHECK (fief_id <> ''),
    -- The ID the agent gave the intent, no longer than kernel.IsRecordID takes. More than one attempt may have it, and it
    -- needn't be an intent.
    intent_id    text NOT NULL CONSTRAINT attempt_id_short CHECK (octet_length(intent_id) BETWEEN 1 AND 128),
    attempted_at timestamptz NOT NULL,
    -- Whether the window was full already.
    over_limit   boolean NOT NULL
);
CREATE INDEX attempt_activity ON execution.attempt (fief_id, attempted_at);
CREATE INDEX attempt_sent ON execution.attempt (fief_id, intent_id);
CREATE INDEX attempt_over_limit ON execution.attempt (fief_id, attempted_at) WHERE over_limit;
INSERT INTO execution.attempt (fief_id, intent_id, attempted_at, over_limit)
    SELECT fief_id, CASE WHEN octet_length(intent_id) <= 128 THEN intent_id ELSE md5(intent_id) END, submitted_at, false
    FROM execution.intent WHERE origin = 'agent' ORDER BY submitted_at, intent_id;
CREATE TRIGGER attempt_never_changes BEFORE UPDATE OR TRUNCATE ON execution.attempt
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();

-- The two deletions there are: of an attempt that is too old for any window, which a later one of the same fief proves, and
-- of one over the limit that no intent came of. The latter would keep out the one the owner is to be told of.
CREATE FUNCTION execution.refuse_deleting_counted_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT FROM execution.attempt a WHERE a.fief_id = OLD.fief_id AND a.attempted_at > OLD.attempted_at + interval '7 days')
        OR (OLD.over_limit AND NOT EXISTS (SELECT FROM execution.intent i WHERE i.intent_id = OLD.intent_id)) THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'execution.attempt: DELETE of one that counts refused' USING ERRCODE = 'restrict_violation';
END
$$;
CREATE TRIGGER attempt_deleted_once_over BEFORE DELETE ON execution.attempt
    FOR EACH ROW EXECUTE FUNCTION execution.refuse_deleting_counted_attempt();

-- The open orders, which a kill looks for: it must not take longer for all the intents that never became one.
CREATE INDEX broker_order_open ON execution.broker_order (intent_id) WHERE state IN ('working', 'partially_filled');
