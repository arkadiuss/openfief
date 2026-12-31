-- A no to a transaction being a fill that the import had lost is about the fills lost by then (docs/DESIGN.md D-291), so
-- it names them as a yes does, and the owner is asked again about those that are lost later. One from before names none
-- and stays a no to all of them.
ALTER TABLE execution.hand_answer DROP CONSTRAINT hand_answer_check;
ALTER TABLE execution.hand_answer
    DROP CONSTRAINT hand_answer_pkey,
    ADD COLUMN seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ADD CHECK (instead_of IS NULL OR (cardinality(instead_of) > 0 AND array_position(instead_of, NULL) IS NULL AND array_position(instead_of, '') IS NULL AND (is_the_order OR lost)));
CREATE UNIQUE INDEX hand_answer_once ON execution.hand_answer (account_id, trade_id, intent_id, lost) WHERE is_the_order OR NOT lost;
CREATE INDEX hand_answer_pair ON execution.hand_answer (account_id, trade_id, intent_id);
