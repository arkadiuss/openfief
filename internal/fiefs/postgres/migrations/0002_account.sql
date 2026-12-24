-- The account a fief names (docs/DESIGN.md D-285): set when the fief is proposed or approved, part of what its approval
-- signs, and never changed after that.
--
-- What becomes of the fiefs already here (D-161): one that is proposed names no account yet, and the owner picks one at
-- its approval, as for any other. One that is over, closed or handed over, stays without. One that is approved, active,
-- suspended or revoked with its holdings not handed over was approved with no account in what the owner signed, and
-- nothing here may pick one for them: the migration then fails and changes nothing, and the fief has to be closed or
-- handed over in the version before. No release has a way to make a fief, so none is expected.
DO $$
DECLARE
    open bigint;
BEGIN
    SELECT count(*) INTO open FROM fiefs.fief WHERE state NOT IN ('proposed', 'closed') AND handed_over_at IS NULL;
    IF open > 0 THEN
        RAISE EXCEPTION '% open fiefs name no account: close them or hand them over in the version before', open
            USING ERRCODE = 'restrict_violation';
    END IF;
END
$$;

-- The ledger context's ID of the account, empty until the fief names one.
ALTER TABLE fiefs.fief
    ADD COLUMN account_id text NOT NULL DEFAULT '',
    ADD CONSTRAINT fief_approved_has_account CHECK (account_id <> '' OR state IN ('proposed', 'closed') OR handed_over_at IS NOT NULL);
CREATE INDEX fief_account ON fiefs.fief (account_id) WHERE account_id <> '';

CREATE TRIGGER fief_account_stays BEFORE UPDATE ON fiefs.fief
    FOR EACH ROW WHEN (OLD.account_id <> '' AND NEW.account_id <> OLD.account_id) EXECUTE FUNCTION fiefs.refuse_change();
