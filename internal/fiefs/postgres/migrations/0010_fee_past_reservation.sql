-- One more kind of breach (docs/DESIGN.md D-247): a fill took more than its reservation held by its order's fees alone,
-- which the fee schedule explains. It suspends nothing. Before it, such a fill was kept as past_reservation and had
-- suspended the fief; those rows stay as they are, since what they stand for is what was done then (D-161).
ALTER TABLE fiefs.breach
    DROP CONSTRAINT IF EXISTS breach_kind_check,
    ADD CONSTRAINT breach_kind_check CHECK (kind IN ('past_limit', 'past_order', 'past_reservation', 'fee_past_reservation',
        'past_lease', 'past_holdings', 'past_fee_schedule', 'fee_not_checked'));
