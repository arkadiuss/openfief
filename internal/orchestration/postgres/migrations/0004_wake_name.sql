-- What an agent calls its wake by (docs/DESIGN.md D-253). wake_id is one sequence for the whole install, so its
-- number would tell an agent how often the others wake. A wake stored by a core of before gets a name too.
ALTER TABLE orchestration.wake ADD COLUMN name text NOT NULL DEFAULT gen_random_uuid()::text;
ALTER TABLE orchestration.wake ADD CONSTRAINT wake_name_once UNIQUE (name);
