-- The owner reads a fief's wakes and reviews (docs/DESIGN.md D-298). A wake is named there as its agent names it
-- (orchestration.wake.name), never by its number, which is one sequence for the whole install. A wake that is forgotten
-- leaves its review, which keeps the name too. A review stored before this column gets a name of its own: its wake's is
-- used while that is there.
ALTER TABLE orchestration.review ADD COLUMN wake_name text NOT NULL DEFAULT gen_random_uuid()::text;
ALTER TABLE orchestration.review ADD CONSTRAINT review_wake_name_once UNIQUE (wake_name);
-- The reviews of a fief by wake, whichever install wrote them.
CREATE INDEX review_of_fief ON orchestration.review (fief_id, wake_id DESC);
