-- Why a fief's last approval was voided before it was activated, by a kill or because the passkey that signed it was
-- removed (docs/DESIGN.md D-239, D-275, D-276). It is kept until the fief leaves proposed again, and empty otherwise, as
-- for every fief stored before this. The approval's terms are gone: only the lease asked for stays.
ALTER TABLE fiefs.fief ADD COLUMN voided text NOT NULL DEFAULT '' CHECK (voided IN ('', 'kill', 'passkey_removed'));
-- Whoever writes a fief says it.
ALTER TABLE fiefs.fief ALTER COLUMN voided DROP DEFAULT;
ALTER TABLE fiefs.fief ADD CONSTRAINT fief_voided_has_no_terms
    CHECK (voided = '' OR (state = 'proposed' AND mode = '' AND drawdown_limit = 0 AND ceiling IS NULL));
