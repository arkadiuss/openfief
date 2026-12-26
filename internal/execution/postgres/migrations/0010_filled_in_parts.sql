-- An order placed by hand can be filled by several transactions of one day that make up exactly its quantity
-- (docs/DESIGN.md D-291). They are stored in one transaction, so the matches of an order are always the whole of it.
ALTER TABLE execution.hand_fill DROP CONSTRAINT hand_fill_intent_id_key;
CREATE INDEX hand_fill_intent ON execution.hand_fill (intent_id);

-- Which of the order's transactions the answered one is under another name, the import having lost that one.
ALTER TABLE execution.hand_answer ADD COLUMN instead_of text CHECK (instead_of IS NULL OR (instead_of <> '' AND is_the_order));
