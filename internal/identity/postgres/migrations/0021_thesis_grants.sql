-- The grants of the theses, the reviews and the owner's conversations with the agents of the fiefs in an account, a
-- sleeve or the household, apart from the accounts' grants (identity.grants, D-209): neither gives the other. The table
-- starts empty, since nobody holds one until the owner gives it. Its rows mean and keep what those of identity.grants
-- do (0006).
CREATE TABLE identity.thesis_grants (
    id          bigserial PRIMARY KEY,
    holder_kind text NOT NULL CHECK (holder_kind IN ('person', 'script_token', 'view_plugin')),
    holder_id   text NOT NULL CHECK (
        (holder_kind IN ('person', 'script_token') AND holder_id ~ '^[0-9a-f]{16}$')
        OR (holder_kind = 'view_plugin' AND holder_id ~ '^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$')),
    target_kind text NOT NULL CHECK (target_kind IN ('account', 'sleeve', 'household')),
    target_id   text NOT NULL CHECK (
        (target_kind IN ('account', 'sleeve') AND target_id ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$')
        OR (target_kind = 'household' AND target_id = 'home')),
    created_at  timestamptz NOT NULL,
    revoked_at  timestamptz,
    CHECK (revoked_at IS NULL OR revoked_at >= created_at)
);

-- At most one grant of a target to a holder is in force; any number have ended.
CREATE UNIQUE INDEX thesis_grants_in_force ON identity.thesis_grants (holder_kind, holder_id, target_kind, target_id)
    WHERE revoked_at IS NULL;
CREATE INDEX thesis_grants_target ON identity.thesis_grants (target_kind, target_id);

-- The two actions of a thesis grant in the audit log (D-211). The list keeps everything 0020 allowed.
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_action_check;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_action_check CHECK (action IN (
    'sign_in', 'sign_out', 'sign_out_everywhere', 'passkey_added', 'passkey_removed',
    'enrollment_link_issued', 'enrollment_link_used', 'script_token_created', 'script_token_revoked',
    'grant_created', 'grant_revoked', 'thesis_grant_created', 'thesis_grant_revoked', 'model_call', 'model_call_result',
    'person_created', 'person_revoked', 'maintainer_run', 'maintainer_proposal_dropped', 'maintainer_proposal_applied', 'maintainer_proposal_dismissed',
    'enrollment_link_cancelled', 'model_settings_changed',
    'settings_changed', 'account_created', 'account_changed', 'account_bound', 'account_deleted', 'broker_account_remapped',
    'sleeve_added', 'sleeve_changed', 'sleeve_deleted', 'sleeve_kind_added', 'sleeve_kind_renamed', 'sleeve_kind_deleted',
    'transfer_confirmed', 'transfer_rejected', 'cash_checkpoint_recorded', 'cash_difference_booked', 'instrument_renamed',
    'statement_uploaded', 'ticker_confirmed', 'ticker_corrected', 'bond_lot_added', 'bond_lot_deleted', 'sync_retried',
    'attention_acknowledged', 'attention_resolved', 'price_check_acknowledged',
    'plugin_installed', 'plugin_upgraded', 'plugin_removed',
    'connector_synced', 'mcp_call',
    'thesis_saved', 'thesis_edited',
    'approval_requested', 'approval_approved', 'approval_denied', 'approval_used', 'approval_expired', 'approval_superseded',
    'approval_withdrawn', 'approval_refused', 'approval_not_taken'));
