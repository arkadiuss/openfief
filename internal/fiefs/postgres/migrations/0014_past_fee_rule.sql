-- One more kind of breach (docs/DESIGN.md D-291): on an account without a trading connection, a fill's fee was more than
-- the fee rule the owner set there explains. It suspends nothing. No fief on such an account could take an intent before,
-- so no stored row stands for one, and the others stay as they are (D-161).
ALTER TABLE fiefs.breach
    DROP CONSTRAINT IF EXISTS breach_kind_check,
    ADD CONSTRAINT breach_kind_check CHECK (kind IN ('past_limit', 'past_order', 'past_reservation', 'fee_past_reservation',
        'past_lease', 'past_holdings', 'past_fee_schedule', 'fee_not_checked', 'past_fee_rule'));
