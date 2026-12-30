-- Whether the condition is only that data is still loading, which clears by itself (docs/DESIGN.md D-94, D-130).
ALTER TABLE attention.changes ADD COLUMN loading boolean NOT NULL DEFAULT false;
