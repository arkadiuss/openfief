-- The owner's approvals, signed with a passkey (docs/DESIGN.md D-244): a request with the exact content it asks for,
-- what became of it, and, once approved, what it takes to verify the signature again without the browser, the session
-- or the passkey. The content is the consumer's own encoding; this schema knows none of its kinds.
CREATE TABLE identity.approvals (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{16}$'),
    kind text NOT NULL CHECK (kind ~ '^[a-z][a-z0-9._-]{0,63}$'),
    subject text NOT NULL CHECK (subject <> ''),
    content_format text NOT NULL CHECK (content_format ~ '^[a-z][a-z0-9._-]{0,63}$'),
    content bytea NOT NULL CHECK (octet_length(content) BETWEEN 1 AND 65536),
    -- The hash the signature is over; the database computes it, so it can't differ from the content's.
    content_sha256 bytea NOT NULL GENERATED ALWAYS AS (sha256(content)) STORED,
    requested_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > requested_at),
    state text NOT NULL CHECK (state IN ('open', 'approved', 'denied', 'used', 'expired', 'superseded', 'withdrawn', 'refused')),
    decided_at timestamptz,
    -- The owner's session that decided. No foreign key: the evidence outlives the session's row.
    decided_in text CHECK (decided_in ~ '^[0-9a-f]{16}$'),
    -- The evidence. The credential is no foreign key: a passkey that is removed leaves it as it was.
    nonce bytea CHECK (octet_length(nonce) = 32),
    signed_origin text,
    credential_id bytea,
    public_key bytea,
    authenticator_data bytea,
    client_data_json bytea,
    signature bytea,
    ended_at timestamptz,
    -- The rule that denied it when the owner approved. It has no signature: nothing was approved.
    refused_by text CHECK (refused_by ~ '^[a-z][a-z0-9._-]{0,63}$'),
    CONSTRAINT approvals_refused CHECK ((state = 'refused') = (refused_by IS NOT NULL)),
    CONSTRAINT approvals_decided CHECK ((decided_at IS NULL) = (decided_in IS NULL)),
    -- The evidence is whole or absent.
    CONSTRAINT approvals_evidence CHECK (
        num_nonnulls(nonce, signed_origin, credential_id, public_key, authenticator_data, client_data_json, signature) IN (0, 7)),
    -- An approval, and one used, has the owner's signature; a request that is open, denied or refused by a rule has none.
    CONSTRAINT approvals_signed CHECK (CASE
        WHEN state IN ('approved', 'used') THEN signature IS NOT NULL AND decided_at IS NOT NULL
        WHEN state IN ('open', 'refused') THEN signature IS NULL AND decided_at IS NULL
        WHEN state = 'denied' THEN signature IS NULL AND decided_at IS NOT NULL
        ELSE (signature IS NULL) = (decided_at IS NULL) END),
    -- The owner decides, and an approval is used, only before the expiry.
    CONSTRAINT approvals_in_time CHECK (coalesce(decided_at < expires_at, true) AND (state NOT IN ('used', 'refused') OR ended_at < expires_at)),
    -- The round of approvals it was given in (identity.approval_round), with the signature.
    round bigint,
    CONSTRAINT approvals_round CHECK ((round IS NULL) = (signature IS NULL)),
    CONSTRAINT approvals_ended CHECK ((ended_at IS NULL) = (state IN ('open', 'approved', 'denied')))
);

-- At most one approval of a kind for a subject may still lead to a change.
CREATE UNIQUE INDEX approvals_pending_key ON identity.approvals (kind, subject) WHERE state IN ('open', 'approved');
-- How many requests a subject had lately.
CREATE INDEX approvals_requested_idx ON identity.approvals (kind, subject, requested_at);
-- What waits for the owner, and what is due to expire.
CREATE INDEX approvals_pending_expiry_idx ON identity.approvals (expires_at, id) WHERE state IN ('open', 'approved');

-- The round of approvals. The owner ends it by signing out everywhere with the approvals taken back: one given in an
-- earlier round and not used by then never is. It has one row.
CREATE TABLE identity.approval_round (
    only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    round bigint NOT NULL
);
INSERT INTO identity.approval_round (round) VALUES (1);

-- Every approval begins as a request that is open and without evidence. What was asked never changes, evidence is
-- written once, with the round of that moment, nothing is used that wasn't approved first, and nothing is deleted or
-- leaves a final state.
CREATE FUNCTION identity.approvals_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.state <> 'open' THEN
            RAISE EXCEPTION 'an approval begins as an open request' USING ERRCODE = 'restrict_violation';
        END IF;
        RETURN NEW;
    END IF;
    IF TG_OP <> 'UPDATE' THEN
        RAISE EXCEPTION 'identity.approvals keeps every approval' USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.state NOT IN ('open', 'approved') OR (OLD.state = 'open' AND NEW.state = 'used') OR OLD.round IS DISTINCT FROM NEW.round
        OR (OLD.id, OLD.kind, OLD.subject, OLD.content_format, OLD.content, OLD.requested_at, OLD.expires_at)
            IS DISTINCT FROM (NEW.id, NEW.kind, NEW.subject, NEW.content_format, NEW.content, NEW.requested_at, NEW.expires_at)
        OR (OLD.state = 'approved' AND (OLD.decided_at, OLD.decided_in, OLD.nonce, OLD.signed_origin, OLD.credential_id, OLD.public_key,
                OLD.authenticator_data, OLD.client_data_json, OLD.signature)
            IS DISTINCT FROM (NEW.decided_at, NEW.decided_in, NEW.nonce, NEW.signed_origin, NEW.credential_id, NEW.public_key,
                NEW.authenticator_data, NEW.client_data_json, NEW.signature)) THEN
        RAISE EXCEPTION 'an approval''s request, evidence and end never change' USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.state = 'open' AND NEW.state = 'approved' THEN
        SELECT round INTO STRICT NEW.round FROM identity.approval_round;
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER approvals_guard BEFORE INSERT OR UPDATE OR DELETE ON identity.approvals
    FOR EACH ROW EXECUTE FUNCTION identity.approvals_guard();
CREATE TRIGGER approvals_no_truncate BEFORE TRUNCATE ON identity.approvals
    FOR EACH STATEMENT EXECUTE FUNCTION identity.approvals_guard();

-- An approval is given, and used, only by a passkey that still works, in the round that still runs, and given only in a
-- session that isn't revoked. That is checked as the transaction commits. So whoever uses an approval locks none of
-- them while its change runs, and removing a passkey and signing out everywhere wait for nobody: a use that is still
-- running then doesn't commit. The rows are locked for the moment of the commit, in the order a removal and a sign-out
-- take them. The error's detail names what is gone.
CREATE FUNCTION identity.approvals_in_force() RETURNS trigger LANGUAGE plpgsql AS $$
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
        IF NOT FOUND THEN
            gone := 'round';
        END IF;
    END IF;
    IF gone IS NOT NULL THEN
        RAISE EXCEPTION 'the approval is not in force' USING ERRCODE = 'integrity_constraint_violation', CONSTRAINT = 'approvals_in_force', DETAIL = gone;
    END IF;
    RETURN NULL;
END
$$;
CREATE CONSTRAINT TRIGGER approvals_in_force AFTER UPDATE ON identity.approvals DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.state IN ('approved', 'used')) EXECUTE FUNCTION identity.approvals_in_force();

-- The approvals that ended while the context that asked has not yet let go of what it holds for them. The end stands
-- without it: an end is noted here in its own transaction, tried again until that context lets go, and then deleted.
CREATE TABLE identity.approval_ends_owed (
    approval_id text PRIMARY KEY REFERENCES identity.approvals (id),
    owed_since timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    -- The next try: a claim sets it before the try, so no other one starts meanwhile.
    try_at timestamptz NOT NULL
);

-- A ceremony that signs an approval names the request and the owner's session that began it. The kinds are those of 0019
-- and this one.
ALTER TABLE identity.ceremonies DROP CONSTRAINT ceremonies_kind_check;
ALTER TABLE identity.ceremonies
    ADD CONSTRAINT ceremonies_kind_check CHECK (kind IN ('registration', 'login', 'passkey-check', 'passkey-enrollment', 'passkey-signature', 'link-signature', 'approval')),
    ADD COLUMN approval_id text REFERENCES identity.approvals (id),
    ADD CONSTRAINT ceremonies_approval CHECK ((kind = 'approval') = (approval_id IS NOT NULL) AND (kind <> 'approval' OR session_id IS NOT NULL));

-- The steps of an approval in the audit log (D-211), each naming it by ID. The list keeps everything 0017 allowed.
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_action_check;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_action_check CHECK (action IN (
    'sign_in', 'sign_out', 'sign_out_everywhere', 'passkey_added', 'passkey_removed',
    'enrollment_link_issued', 'enrollment_link_used', 'script_token_created', 'script_token_revoked',
    'grant_created', 'grant_revoked', 'model_call', 'model_call_result',
    'person_created', 'person_revoked', 'maintainer_run', 'maintainer_proposal_dropped', 'maintainer_proposal_applied', 'maintainer_proposal_dismissed',
    'enrollment_link_cancelled', 'model_settings_changed',
    'settings_changed', 'account_created', 'account_changed', 'account_bound', 'account_deleted', 'broker_account_remapped',
    'sleeve_added', 'sleeve_changed', 'sleeve_deleted', 'sleeve_kind_added', 'sleeve_kind_renamed', 'sleeve_kind_deleted',
    'transfer_confirmed', 'transfer_rejected', 'cash_checkpoint_recorded', 'cash_difference_booked', 'instrument_renamed',
    'statement_uploaded', 'ticker_confirmed', 'ticker_corrected', 'bond_lot_added', 'bond_lot_deleted', 'sync_retried',
    'attention_acknowledged', 'attention_resolved', 'price_check_acknowledged',
    'plugin_installed', 'plugin_upgraded', 'plugin_removed',
    'connector_synced', 'mcp_call',
    'thesis_saved', 'thesis_edited',
    'approval_requested', 'approval_approved', 'approval_denied', 'approval_used', 'approval_expired', 'approval_superseded',
    'approval_withdrawn', 'approval_refused', 'approval_not_taken'));
