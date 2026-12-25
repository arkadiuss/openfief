-- A fief's history (docs/DESIGN.md D-239): one row for each time its state changed, or what suspended it or voided its
-- approval did, with the state it came from and why. The fief's row has only the state it is in now.
--
-- A trigger on that row writes it, in the change's own transaction, so that no way to change a fief's state can leave it
-- out: a save and a stop write the row each on its own. What happened to a fief before this migration isn't known and
-- isn't made up (D-161). No release has a way to make a fief, so none is expected.
CREATE TABLE IF NOT EXISTS fiefs.transition (
    transition_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id       text NOT NULL REFERENCES fiefs.fief (fief_id),
    -- Empty for the fief's proposal, which came from nothing.
    from_state    text NOT NULL,
    to_state      text NOT NULL CHECK (to_state <> ''),
    -- Why it is suspended, or why it is proposed again, empty for any other change.
    suspension    text NOT NULL,
    voided        text NOT NULL,
    at            timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS transition_fief ON fiefs.transition (fief_id, transition_id);

CREATE OR REPLACE FUNCTION fiefs.keep_transition() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO fiefs.transition (fief_id, from_state, to_state, suspension, voided, at)
            VALUES (NEW.fief_id, '', NEW.state, NEW.suspension, NEW.voided, NEW.changed_at);
    ELSIF NEW.state <> OLD.state OR NEW.suspension <> OLD.suspension OR (NEW.voided <> OLD.voided AND NEW.voided <> '') THEN
        INSERT INTO fiefs.transition (fief_id, from_state, to_state, suspension, voided, at)
            VALUES (NEW.fief_id, OLD.state, NEW.state, NEW.suspension, NEW.voided, NEW.changed_at);
    END IF;
    RETURN NULL;
END
$$;

CREATE OR REPLACE TRIGGER fief_transition AFTER INSERT OR UPDATE OF state, suspension, voided ON fiefs.fief
    FOR EACH ROW EXECUTE FUNCTION fiefs.keep_transition();
CREATE OR REPLACE TRIGGER transition_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.transition
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
