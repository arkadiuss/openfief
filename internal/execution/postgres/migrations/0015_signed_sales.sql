-- The owner's passkey signature of each sale of what fiefs hold (docs/DESIGN.md D-266, D-271), stored with the first of
-- the sales it is for, so none stands without one. It is over the percentage and the holdings as the owner was shown them,
-- the session, the origin, the expiry and the nonce, and is enough to verify it again: the passkey may be gone by then.
--
-- What becomes of the sales already here (D-161): nothing made one yet but tests, so there are no rows.
CREATE TABLE execution.sale_signature (
    sale_id            text PRIMARY KEY CHECK (sale_id <> ''),
    below_percent      numeric NOT NULL CHECK (below_percent > 0 AND below_percent < 100),
    session_id         text NOT NULL CHECK (session_id <> ''),
    origin             text NOT NULL CHECK (origin <> ''),
    expires_at         timestamptz NOT NULL,
    -- A signature sells once for each fief.
    nonce              bytea NOT NULL CHECK (octet_length(nonce) = 32),
    credential_id      bytea NOT NULL CHECK (octet_length(credential_id) BETWEEN 1 AND 1023),
    public_key         bytea NOT NULL CHECK (octet_length(public_key) > 0),
    authenticator_data bytea NOT NULL CHECK (octet_length(authenticator_data) > 0),
    client_data_json   bytea NOT NULL CHECK (octet_length(client_data_json) > 0),
    signature          bytea NOT NULL CHECK (octet_length(signature) > 0),
    CONSTRAINT sale_signature_once UNIQUE (nonce)
);
-- What the owner was shown of each fief, in the order it was signed.
CREATE TABLE execution.signed_holding (
    sale_id  text NOT NULL REFERENCES execution.sale_signature (sale_id),
    position integer NOT NULL CHECK (position > 0),
    fief_id  text NOT NULL CHECK (fief_id <> ''),
    isin     text NOT NULL CHECK (isin <> ''),
    symbol   text NOT NULL CHECK (symbol <> ''),
    units    numeric NOT NULL CHECK (units > 0),
    pricing  text NOT NULL CHECK (pricing IN ('percent', 'price', 'left')),
    -- The price the owner typed, as it is.
    price    numeric CHECK (price > 0),
    currency text,
    PRIMARY KEY (sale_id, position),
    CONSTRAINT signed_holding_once UNIQUE (sale_id, fief_id, isin, symbol),
    CONSTRAINT signed_holding_price CHECK ((pricing = 'price') = (price IS NOT NULL) AND (price IS NULL) = (currency IS NULL))
);
ALTER TABLE execution.owner_sale RENAME COLUMN approval_id TO sale_id;
ALTER INDEX execution.owner_sale_approval RENAME TO owner_sale_signed;
ALTER TABLE execution.owner_sale ADD CONSTRAINT owner_sale_is_signed FOREIGN KEY (sale_id) REFERENCES execution.sale_signature (sale_id);
CREATE TRIGGER sale_signature_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.sale_signature
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
CREATE TRIGGER signed_holding_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.signed_holding
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
