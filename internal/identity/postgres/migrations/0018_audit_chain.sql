-- The audit log's hash chain (docs/DESIGN.md D-250): each entry carries the hash of the entry before it and its own, so
-- a changed, removed, inserted or moved entry is found by `core audit verify`. The core computes the hashes
-- (identity.ChainedAuditEntry.ComputeHash says what is hashed, by chain_version). This migration does it once for the
-- entries already stored, in the order of their IDs, and marks them chained_by_upgrade: from here on the chain covers
-- them, but it can't say what happened to them before. No field of an entry changes.
ALTER TABLE identity.audit_log
    ADD COLUMN chain_version smallint,
    ADD COLUMN chained_by_upgrade boolean NOT NULL DEFAULT false,
    ADD COLUMN prev_hash bytea,
    ADD COLUMN entry_hash bytea;

-- Chaining a long log takes longer than the time the core gives any one statement: no limit for this migration.
SET LOCAL statement_timeout = 0;

-- For the length of this transaction, which holds the table locked against everyone else, the core's role may update
-- the new columns and nothing else, and the append-only trigger lets it.
ALTER TABLE identity.audit_log DISABLE TRIGGER audit_log_append_only;
GRANT UPDATE (chain_version, chained_by_upgrade, prev_hash, entry_hash) ON identity.audit_log TO CURRENT_USER;

CREATE FUNCTION identity.audit_chain_text(t text) RETURNS bytea LANGUAGE sql IMMUTABLE AS $$
    SELECT int4send(octet_length(convert_to(t, 'UTF8'))) || convert_to(t, 'UTF8')
$$;

DO $$
DECLARE
    e    record;
    prev bytea := decode(repeat('00', 32), 'hex');
    hash bytea;
BEGIN
    FOR e IN SELECT * FROM identity.audit_log ORDER BY id LOOP
        hash := sha256(
            identity.audit_chain_text('openfief.audit.entry.v1') || prev || int8send(e.id)
            || int8send((extract(epoch FROM e.at) * 1000000)::bigint)
            || '\x01'::bytea
            || CASE WHEN e.outbox_job_id IS NULL THEN '\x00'::bytea ELSE '\x01'::bytea || int8send(e.outbox_job_id) END
            || identity.audit_chain_text(e.actor_kind) || identity.audit_chain_text(e.actor_id)
            || identity.audit_chain_text(e.action) || identity.audit_chain_text(e.outcome)
            || int4send(jsonb_array_length(e.refs))
            || coalesce((
                SELECT string_agg(identity.audit_chain_text(coalesce(r.ref ->> 'kind', '')) || identity.audit_chain_text(coalesce(r.ref ->> 'id', '')),
                                  ''::bytea ORDER BY r.place)
                FROM jsonb_array_elements(e.refs) WITH ORDINALITY AS r (ref, place)), ''::bytea));
        UPDATE identity.audit_log SET chain_version = 1, chained_by_upgrade = true, prev_hash = prev, entry_hash = hash WHERE id = e.id;
        prev := hash;
    END LOOP;
END
$$;

DROP FUNCTION identity.audit_chain_text(text);
REVOKE UPDATE ON identity.audit_log FROM CURRENT_USER;
ALTER TABLE identity.audit_log ENABLE TRIGGER audit_log_append_only;

ALTER TABLE identity.audit_log
    ALTER COLUMN chain_version SET NOT NULL,
    ALTER COLUMN prev_hash SET NOT NULL,
    ALTER COLUMN entry_hash SET NOT NULL,
    ADD CONSTRAINT audit_log_hash_length CHECK (octet_length(prev_hash) = 32 AND octet_length(entry_hash) = 32),
    -- Two entries can't follow the same one, whoever writes them: a writer that did not take the chain's lock fails
    -- here instead of forking the chain.
    ADD CONSTRAINT audit_log_prev_hash_key UNIQUE (prev_hash);

SET LOCAL statement_timeout TO DEFAULT;
