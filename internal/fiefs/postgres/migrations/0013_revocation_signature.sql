-- The owner's passkey signature of each revoked fief (docs/DESIGN.md D-239), stored with the change that revokes it. It is over
-- the fief, the session, the origin, the expiry and the nonce, and is enough to verify it again: the passkey may be gone by
-- then. The fiefs revoked before this table have none.
CREATE TABLE fiefs.revocation_signature (
    fief_id            text PRIMARY KEY REFERENCES fiefs.fief (fief_id),
    session_id         text NOT NULL CHECK (session_id <> ''),
    origin             text NOT NULL CHECK (origin <> ''),
    expires_at         timestamptz NOT NULL,
    -- A signature revokes once.
    nonce              bytea NOT NULL CHECK (octet_length(nonce) = 32),
    credential_id      bytea NOT NULL CHECK (octet_length(credential_id) BETWEEN 1 AND 1023),
    public_key         bytea NOT NULL CHECK (octet_length(public_key) > 0),
    authenticator_data bytea NOT NULL CHECK (octet_length(authenticator_data) > 0),
    client_data_json   bytea NOT NULL CHECK (octet_length(client_data_json) > 0),
    signature          bytea NOT NULL CHECK (octet_length(signature) > 0),
    CONSTRAINT revocation_signature_once UNIQUE (nonce)
);
CREATE TRIGGER revocation_signature_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.revocation_signature
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
