-- The price move the owner set for a fief (docs/DESIGN.md D-304), in percent: null for none, which wakes no agent.
ALTER TABLE orchestration.fief ADD COLUMN price_move numeric CHECK (price_move > 0 AND price_move < 100);

-- The day of the newest close stored of each instrument on the fief's list when the percentage was set or changed. Such a
-- close wakes no agent.
CREATE TABLE orchestration.price_passed (
    fief_id text NOT NULL REFERENCES orchestration.fief (fief_id),
    isin    text NOT NULL,
    symbol  text NOT NULL,
    day     date NOT NULL,
    PRIMARY KEY (fief_id, isin, symbol)
);
