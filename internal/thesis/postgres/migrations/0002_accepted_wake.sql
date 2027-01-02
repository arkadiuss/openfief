-- A version the owner accepted from the text a fief's agent proposed (docs/DESIGN.md D-301) says which wake's review
-- proposed it, by the wake's number, which is one sequence for the whole install. One wake gives one version, so
-- accepting it twice changes nothing. A save or an edit by hand has none, as every version stored before this.
ALTER TABLE thesis.thesis ADD COLUMN accepted_wake bigint CHECK (accepted_wake > 0);
ALTER TABLE thesis.thesis ADD CONSTRAINT thesis_wake_accepted_once UNIQUE (accepted_wake);
