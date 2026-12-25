-- The orders settled on the owner's word (docs/DESIGN.md D-279, D-292): that an order nobody can account for didn't fill
-- further than is booked. One can be settled again when the broker says something new of it.
CREATE TABLE execution.settled_by_owner (
    settlement_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    intent_id     text NOT NULL REFERENCES execution.intent (intent_id),
    fief_id       text NOT NULL CHECK (fief_id <> ''),
    -- Whose word it is.
    session_id    text NOT NULL CHECK (session_id <> ''),
    settled_at    timestamptz NOT NULL,
    -- The approval that made the fief active again and named the order, missing until there is one.
    approval_id   text CHECK (approval_id <> '')
);
CREATE INDEX settled_by_owner_unnamed ON execution.settled_by_owner (fief_id) WHERE approval_id IS NULL;

-- Lets a row change only by the approval that names it, once.
CREATE FUNCTION execution.named_once() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.approval_id IS NOT NULL OR NEW.approval_id IS NULL
        OR to_jsonb(NEW) - 'approval_id' IS DISTINCT FROM to_jsonb(OLD) - 'approval_id' THEN
        RAISE EXCEPTION 'execution.%: % refused', TG_TABLE_NAME, TG_OP USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER settled_by_owner_named_once BEFORE UPDATE ON execution.settled_by_owner
    FOR EACH ROW EXECUTE FUNCTION execution.named_once();
CREATE TRIGGER settled_by_owner_stays BEFORE DELETE OR TRUNCATE ON execution.settled_by_owner
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
