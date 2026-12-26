-- Whether something on its way may explain a difference between the ledger and the broker (docs/DESIGN.md D-247, D-281):
-- one that is masked needs longer to count, and stops no new intent before that. Of the differences stored so far none was
-- kept for being masked alone.
ALTER TABLE execution.difference ADD COLUMN masked boolean NOT NULL DEFAULT false;
