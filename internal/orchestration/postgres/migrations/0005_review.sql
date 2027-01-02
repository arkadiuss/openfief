-- The review each agent writes of its fief in a wake (docs/DESIGN.md D-298). Reviews are kept and never written over,
-- so a wake that is forgotten leaves its review, which is why wake_id names no row and why the review keeps why and
-- when its wake began. It is the one place of this schema
-- with text of an agent's, which is T1 data (D-206): no log line has it (GR-12), and the audit log names the wake alone.
-- The limits of its parts are the domain's (orchestration.Review.Check); the constraints here are the second line of
-- defence.
CREATE TABLE orchestration.review (
    -- The wake it was written in, which has one at most.
    wake_id bigint PRIMARY KEY CHECK (wake_id > 0),
    fief_id text NOT NULL REFERENCES orchestration.fief (fief_id),
    -- The agent and the install of its plugin that wrote it: a reinstalled one is another agent (D-307).
    agent_id    text NOT NULL CHECK (agent_id <> ''),
    install_uid text NOT NULL CHECK (install_uid <> ''),
    -- The version of the thesis the fief followed when it was written (D-301).
    thesis_version integer NOT NULL CHECK (thesis_version >= 1),
    written_at     timestamptz NOT NULL,
    body           jsonb NOT NULL CHECK (jsonb_typeof(body) = 'object' AND octet_length(body::text) <= 131072),
    -- The wake's cause, when it began and the kinds of the events it told the agent of, oldest first, as the core had
    -- them. The wake is forgotten after a year and its events before that.
    wake_cause       text NOT NULL CHECK (wake_cause IN ('schedule', 'event', 'activation')),
    wake_began_at    timestamptz NOT NULL,
    wake_event_kinds text[] NOT NULL
);
CREATE INDEX review_latest ON orchestration.review (fief_id, install_uid, wake_id DESC);

-- Append-only, as identity.audit_log is guarded: the core's role gives up UPDATE, DELETE and TRUNCATE, and a trigger
-- refuses them to a role that still holds the privilege.
REVOKE ALL ON orchestration.review FROM PUBLIC;
REVOKE UPDATE, DELETE, TRUNCATE ON orchestration.review FROM CURRENT_USER;

CREATE FUNCTION orchestration.review_refuse() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'orchestration.review is append-only: % refused', TG_OP USING ERRCODE = 'restrict_violation';
END
$$;

CREATE TRIGGER review_append_only
    BEFORE UPDATE OR DELETE OR TRUNCATE ON orchestration.review
    FOR EACH STATEMENT EXECUTE FUNCTION orchestration.review_refuse();
