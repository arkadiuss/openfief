-- A new owner passkey, and any enrollment link, is signed by a passkey the owner already has (docs/DESIGN.md D-183),
-- and every new owner passkey is announced.

-- Creating a passkey in a session, signing it and signing a link are ceremonies of their own kinds, so none finishes
-- another, a login's or a passkey check's. Each belongs to the session that began it.
ALTER TABLE identity.ceremonies DROP CONSTRAINT ceremonies_kind_check;
ALTER TABLE identity.ceremonies ADD CONSTRAINT ceremonies_kind_check
    CHECK (kind IN ('registration', 'login', 'passkey-check', 'passkey-enrollment', 'passkey-signature', 'link-signature'));
ALTER TABLE identity.ceremonies ADD CONSTRAINT ceremonies_session_bound
    CHECK (kind NOT IN ('passkey-enrollment', 'passkey-signature', 'link-signature') OR session_id IS NOT NULL);

-- Who issued a code: the command line's one-time link, or the owner in a session. Null on codes from before this
-- migration, which last a day at most.
ALTER TABLE identity.enrollment_codes
    ADD COLUMN issued_by text CHECK (issued_by <> '' AND char_length(issued_by) <= 32),
    -- The credential of the owner's passkey that signed it, so what it signed ends with it. No foreign key: the code
    -- outlives the passkey. Null on the command line's.
    ADD COLUMN signed_by bytea CHECK (octet_length(signed_by) BETWEEN 1 AND 1023);

-- Any unused link can be cancelled now, not only a viewer's invitation (0012).
ALTER TABLE identity.enrollment_codes DROP CONSTRAINT enrollment_codes_cancel_invite;
ALTER TABLE identity.enrollment_codes ADD CONSTRAINT enrollment_codes_cancel_unused CHECK (cancelled_at IS NULL OR used_at IS NULL);

-- One row for each passkey the owner gets, written with the passkey, which the attention item that announces it is
-- raised from. It has no foreign key and outlives the passkey: adding one and removing it again stays visible. The
-- passkeys from before this migration have none.
CREATE TABLE identity.added_passkeys (
    id            text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{16}$'),
    credential_id bytea NOT NULL CHECK (octet_length(credential_id) BETWEEN 1 AND 1023),
    name          text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
    rp_id         text NOT NULL CHECK (rp_id <> ''),
    way           text NOT NULL CHECK (way IN ('session', 'owner-link', 'command-line', 'link')),
    added_at      timestamptz NOT NULL
);
