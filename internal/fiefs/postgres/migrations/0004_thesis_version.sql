-- The version of its thesis that a fief was approved with, and the SHA-256 of that version's text (docs/DESIGN.md D-244,
-- D-276): part of what the owner's approval signs. An edit of the thesis adds a version there and changes nothing here.
--
-- What becomes of the fiefs already here (D-161): one that is proposed gets its version at its approval, as any other.
-- One that is over, closed or handed over, stays without. One that is approved, active, suspended or revoked with its
-- holdings not handed over was approved with no version in what the owner signed, and nothing here may pick one for
-- them: the migration then fails and changes nothing, and the fief has to be closed or handed over in the version
-- before. No release has a way to make a fief, so none is expected.
DO $$
DECLARE
    open bigint;
BEGIN
    SELECT count(*) INTO open FROM fiefs.fief WHERE state NOT IN ('proposed', 'closed') AND handed_over_at IS NULL;
    IF open > 0 THEN
        RAISE EXCEPTION '% open fiefs name no version of their thesis: close them or hand them over in the version before', open
            USING ERRCODE = 'restrict_violation';
    END IF;
END
$$;

-- A core from before this column, running beside this one in a rolling upgrade, may kill an approved fief and leaves its
-- version behind. No check refuses that, since a kill always has to work: a proposed fief's version is never read, and
-- the next approval replaces it. Only an approval by such an older core would leave it, and no release can approve a fief.
ALTER TABLE fiefs.fief
    ADD COLUMN thesis_version integer CHECK (thesis_version >= 1),
    ADD COLUMN thesis_sha256  text CHECK (thesis_sha256 ~ '^[0-9a-f]{64}$'),
    ADD CONSTRAINT fief_thesis_version_whole CHECK ((thesis_version IS NULL) = (thesis_sha256 IS NULL)),
    ADD CONSTRAINT fief_approved_has_thesis_version CHECK (
        thesis_version IS NOT NULL OR state IN ('proposed', 'closed') OR handed_over_at IS NOT NULL);
