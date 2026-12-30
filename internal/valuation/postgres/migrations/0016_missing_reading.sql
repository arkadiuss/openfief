-- The period index reading a stored valuation lacks, when its missing input is an index_reading: the index and the first
-- day of the month measured, so a page can name it. NULL for any other row, and for one stored before this migration
-- until its next revaluation.
ALTER TABLE valuation.holding_valuations
    ADD COLUMN missing_index text CHECK (missing_index IN ('cpi', 'reference_rate')),
    ADD COLUMN missing_month date,
    ADD CONSTRAINT holding_valuations_missing_reading_check
        CHECK ((missing_index IS NULL) = (missing_month IS NULL) AND (missing_index IS NULL OR missing = 'index_reading'));
