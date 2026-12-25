-- Each day's traded volume beside its close (docs/DESIGN.md D-273), in units of the instrument, as the price's source
-- delivered it. NULL is a source without a volume, or a price stored before this migration: never zero, which is a day
-- on which nothing was traded.
ALTER TABLE valuation.prices ADD COLUMN volume numeric CHECK (volume >= 0);
