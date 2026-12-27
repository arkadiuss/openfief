-- Revoking a fief is signed by one of the owner's passkeys (docs/DESIGN.md D-239), in a ceremony of its own kind that belongs
-- to the session that began it. The kinds are the ones there were and this one. The signature itself is kept with the fief, in
-- the fiefs schema.
ALTER TABLE identity.ceremonies DROP CONSTRAINT ceremonies_kind_check;
ALTER TABLE identity.ceremonies DROP CONSTRAINT ceremonies_session_bound;
ALTER TABLE identity.ceremonies
    ADD CONSTRAINT ceremonies_kind_check CHECK (kind IN (
        'registration', 'login', 'passkey-check', 'passkey-enrollment', 'passkey-signature', 'link-signature', 'approval', 'kill-signature',
        'revocation-signature')),
    ADD CONSTRAINT ceremonies_session_bound
        CHECK (kind NOT IN ('passkey-enrollment', 'passkey-signature', 'link-signature', 'kill-signature', 'revocation-signature')
            OR session_id IS NOT NULL);
