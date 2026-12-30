-- Since when an instance's syncs have left more to deliver, such as the later years of a long history (docs/DESIGN.md
-- D-104), NULL once one left nothing: the scheduler syncs such an instance again at once, and the data it lacks counts as
-- still loading for a day at most (Store.CatchingUp).
ALTER TABLE ingest.connector_instances ADD COLUMN catching_up_since timestamptz;
