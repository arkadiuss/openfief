-- A fill reported under an execution ID that another order of its account has is kept too (docs/DESIGN.md D-247), as
-- execution_id_taken: one of the two reports is wrong, and until somebody knows which, the units may be the fief's. Like
-- an invalid_order it may lack a time and a bookable fee, or its order's figures: the ID is found taken first.
--
-- A kept fill is done once its execution ID is in fill for its intent or for the broker's order it named, which a taken
-- one's never is. When any other order gets the ID it may be another fill, so what 0001_execution.sql says of that holds
-- no longer. Until it is done its order isn't settled, and its fief is neither approved again, handed over nor closed.
-- That is so wherever it was kept: under the order's own fief, another one or none. One that named no account counts for
-- the order it named on any, and is done by a booking to that order only when a single account has one of that ID.
ALTER TABLE execution.unbooked_fill
    DROP CONSTRAINT unbooked_fill_why_check,
    DROP CONSTRAINT unbooked_fill_names_time,
    DROP CONSTRAINT unbooked_fill_names_fee,
    DROP CONSTRAINT unbooked_fill_names_order,
    ADD CONSTRAINT unbooked_fill_why_check CHECK (why IN ('outside_fief', 'unexplained', 'unreadable', 'other_account',
        'unknown_intent', 'invalid_order', 'fee_not_bookable', 'no_time', 'execution_id_taken')),
    ADD CONSTRAINT unbooked_fill_names_time CHECK (filled_at IS NOT NULL
        OR why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable', 'execution_id_taken')),
    ADD CONSTRAINT unbooked_fill_names_fee CHECK (why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable', 'execution_id_taken')
        OR (fee >= 0 AND fee_currency = currency AND fee_currency IS NOT NULL)),
    ADD CONSTRAINT unbooked_fill_names_order CHECK (why IN ('unknown_intent', 'invalid_order', 'execution_id_taken')
        OR (account_id <> '' AND broker_order_id <> '' AND order_units IS NOT NULL AND order_limit IS NOT NULL));

CREATE INDEX unbooked_fill_fief ON execution.unbooked_fill (fief_id) WHERE why <> 'outside_fief';
CREATE INDEX unbooked_fill_order ON execution.unbooked_fill (broker_order_id);
