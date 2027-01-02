-- The wake an agent sent an intent in, so that the reason of an order is the review of that wake (docs/DESIGN.md D-298). It
-- is orchestration's number of the wake and names no row, since a wake is forgotten after a year. An intent of the owner's
-- own sale has none, and so have those sent before this column.
ALTER TABLE execution.intent ADD COLUMN wake_id bigint CHECK (wake_id > 0);
