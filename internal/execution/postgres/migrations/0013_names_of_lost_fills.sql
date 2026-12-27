-- One transaction can stand for several of an order's fills that the import lost (docs/DESIGN.md D-291), so an answer
-- names all of them.
ALTER TABLE execution.hand_answer DROP CONSTRAINT hand_answer_check;
ALTER TABLE execution.hand_answer
    ALTER COLUMN instead_of TYPE text[] USING CASE WHEN instead_of IS NOT NULL THEN ARRAY[instead_of] END,
    ADD CHECK (instead_of IS NULL OR (cardinality(instead_of) > 0 AND array_position(instead_of, NULL) IS NULL AND array_position(instead_of, '') IS NULL AND is_the_order));
