-- The owner's sales of what a suspended or revoked fief holds (docs/DESIGN.md D-245, D-246, D-271): which approval each sale
-- intent was confirmed with. One approval may sell for several fiefs, and sells once for each: the intents' IDs are made of
-- both, so a second sale of one would take IDs that are taken.
--
-- What becomes of the sale intents already here (D-161): nothing made one yet but tests, so there is no approval to keep.
CREATE TABLE execution.owner_sale (
    intent_id   text PRIMARY KEY REFERENCES execution.intent (intent_id),
    fief_id     text NOT NULL CHECK (fief_id <> ''),
    approval_id text NOT NULL CHECK (approval_id <> '')
);
CREATE INDEX owner_sale_approval ON execution.owner_sale (approval_id, fief_id);
CREATE TRIGGER owner_sale_stays BEFORE UPDATE OR DELETE OR TRUNCATE ON execution.owner_sale
    FOR EACH STATEMENT EXECUTE FUNCTION execution.refuse_change();
