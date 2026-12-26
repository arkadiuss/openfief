-- What the owner was asked (docs/DESIGN.md D-291): lost says that it was whether the transaction is a fill of the intent
-- that the import had lost. A no to that isn't a no to the transaction being another part of the order, so the owner may
-- be asked about the same two once more. An answer isn't changed once it is given, so those from before say false: their
-- noes stay noes to the pair.
ALTER TABLE execution.hand_answer ADD COLUMN lost boolean NOT NULL DEFAULT false;
ALTER TABLE execution.hand_answer
    ALTER COLUMN lost DROP DEFAULT,
    DROP CONSTRAINT hand_answer_pkey,
    ADD PRIMARY KEY (account_id, trade_id, intent_id, lost);
