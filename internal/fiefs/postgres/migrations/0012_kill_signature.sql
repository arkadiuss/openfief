-- The owner's passkey signature of each kill (docs/DESIGN.md D-275), stored in the statement that stores the kill, so none
-- stands without one. It is over the kill's scope, the session, the origin, the expiry and the nonce, and is enough to
-- verify it again: the passkey may be gone by then. The kills from before this table have none.
CREATE TABLE fiefs.kill_signature (
    kill_id            bigint PRIMARY KEY REFERENCES fiefs.kill (kill_id),
    session_id         text NOT NULL CHECK (session_id <> ''),
    origin             text NOT NULL CHECK (origin <> ''),
    expires_at         timestamptz NOT NULL,
    -- A signature kills once.
    nonce              bytea NOT NULL CHECK (octet_length(nonce) = 32),
    credential_id      bytea NOT NULL CHECK (octet_length(credential_id) BETWEEN 1 AND 1023),
    public_key         bytea NOT NULL CHECK (octet_length(public_key) > 0),
    authenticator_data bytea NOT NULL CHECK (octet_length(authenticator_data) > 0),
    client_data_json   bytea NOT NULL CHECK (octet_length(client_data_json) > 0),
    signature          bytea NOT NULL CHECK (octet_length(signature) > 0),
    CONSTRAINT kill_signature_once UNIQUE (nonce)
);
CREATE TRIGGER kill_signature_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.kill_signature
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
