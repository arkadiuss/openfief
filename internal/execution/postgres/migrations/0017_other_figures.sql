-- A fill reported again under its execution ID with other figures than the booked one is kept as other_figures
-- (docs/DESIGN.md D-247, D-294): it may be the broker's correction (D-290), which nothing books yet. Its ID is booked, so
-- unlike every other kept fill it isn't done by that: only the owner's answer ends its keeping. It may lack a time and a
-- bookable fee.
ALTER TABLE execution.unbooked_fill
    DROP CONSTRAINT unbooked_fill_why_check,
    DROP CONSTRAINT unbooked_fill_names_time,
    DROP CONSTRAINT unbooked_fill_names_fee,
    ADD CONSTRAINT unbooked_fill_why_check CHECK (why IN ('outside_fief', 'unexplained', 'unreadable', 'other_account',
        'unknown_intent', 'invalid_order', 'fee_not_bookable', 'no_time', 'execution_id_taken', 'other_figures')),
    ADD CONSTRAINT unbooked_fill_names_time CHECK (filled_at IS NOT NULL
        OR why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable', 'execution_id_taken', 'other_figures')),
    ADD CONSTRAINT unbooked_fill_names_fee CHECK (why IN ('unknown_intent', 'no_time', 'invalid_order', 'fee_not_bookable', 'execution_id_taken', 'other_figures')
        OR (fee >= 0 AND fee_currency = currency AND fee_currency IS NOT NULL));
