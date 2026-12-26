-- The requests that waited for the owner when they signed out everywhere and took the approvals back (docs/DESIGN.md
-- D-276): none of them is approved from then on. Like the end of a round, this is written without waiting for whoever
-- holds a request at that moment. What is listed here and still open is ended right after, or by the job. An approval
-- given just then commits only in a session that isn't revoked, so it is either in the round that ends or not at all.
--
-- No reference to the approval, since that would wait for one that is held. No request is ever deleted.
CREATE TABLE identity.approval_requests_void (
    approval_id text PRIMARY KEY
);

-- As in 0020, and none of these.
CREATE OR REPLACE FUNCTION identity.approvals_in_force() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    gone text;
BEGIN
    PERFORM FROM identity.passkeys WHERE credential_id = NEW.credential_id AND disabled_at IS NULL FOR SHARE;
    IF NOT FOUND THEN
        gone := 'passkey';
    END IF;
    IF gone IS NULL AND NEW.state = 'approved' THEN
        PERFORM FROM identity.sessions WHERE id = NEW.decided_in AND revoked_at IS NULL FOR SHARE;
        IF NOT FOUND THEN
            gone := 'session';
        END IF;
    END IF;
    IF gone IS NULL THEN
        PERFORM FROM identity.approval_round WHERE round = NEW.round FOR SHARE;
        IF NOT FOUND OR EXISTS (SELECT FROM identity.approval_requests_void WHERE approval_id = NEW.id) THEN
            gone := 'round';
        END IF;
    END IF;
    IF gone IS NOT NULL THEN
        RAISE EXCEPTION 'the approval is not in force' USING ERRCODE = 'integrity_constraint_violation', CONSTRAINT = 'approvals_in_force', DETAIL = gone;
    END IF;
    RETURN NULL;
END
$$;
