-- One more reason why a fief's approval was voided (docs/DESIGN.md D-276): the owner signed out everywhere and took the
-- approvals back. No fief there is has it.
ALTER TABLE fiefs.fief
    DROP CONSTRAINT IF EXISTS fief_voided_check,
    ADD CONSTRAINT fief_voided_check CHECK (voided IN ('', 'kill', 'passkey_removed', 'taken_back'));
