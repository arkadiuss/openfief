-- A fief is lowered to draft_only whether or not its account's trading connection is known (docs/DESIGN.md D-268, D-269):
-- draft_only is allowed with one and without, so it isn't asked for and the decision may keep none. What is stored already
-- satisfies the new constraint, so nothing is converted (D-161).
ALTER TABLE fiefs.decision
    DROP CONSTRAINT IF EXISTS decision_mode_knows_connection,
    ADD CONSTRAINT decision_mode_knows_connection CHECK (
        (event IN ('approve', 'change_mode', 'reapprove')) = (trading_connection IS NOT NULL)
        OR (event = 'change_mode' AND mode = 'draft_only' AND trading_connection IS NULL));
