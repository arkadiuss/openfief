-- The agents' trading in the audit log (docs/DESIGN.md D-211, D-250): intents with the decision on them, orders, fills,
-- changes of a fief and kills, each naming its records by ID. The action and actor columns are closed sets, so adding a
-- value is a migration; this replaces the CHECKs, which is not a row change, so the append-only trigger, the withheld
-- privileges and the chain are untouched. The action list keeps everything 0021 allowed.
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
    'approval_withdrawn', 'approval_refused', 'approval_not_taken',
    'intent_submitted', 'intent_changed', 'order_changed', 'fill_booked', 'fill_kept', 'direct_trade_booked', 'fief_changed',
    'kill_recorded', 'kill_cleared', 'broker_difference', 'broker_report_kept'));

-- An agent is an actor, named by its instance's ID, a plain one of up to 128 characters, and so is the broker, by what
-- it reported. Every other kind keeps the ID it had.
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_actor_kind_check;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_actor_kind_check CHECK (actor_kind IN (
    'owner', 'viewer', 'enrollment_code', 'system', 'operator', 'admin', 'script_token', 'agent', 'broker', 'anonymous'));
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_actor_id_check;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_actor_id_check CHECK (
    CASE actor_kind
        WHEN 'agent' THEN actor_id ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$'
        ELSE actor_id ~ '^([0-9a-f]{16}|core|operator|admin|broker)?$'
    END);
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_broker_actor CHECK (actor_kind = 'agent' OR (actor_kind = 'broker') = (actor_id = 'broker'));
-- The fixed IDs still belong to one kind each, but for an agent, whose instance may be called so.
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_check1;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_system_actor CHECK (actor_kind = 'agent' OR (actor_kind = 'system') = (actor_id = 'core'));
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_operator_actor;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_operator_actor CHECK (actor_kind = 'agent' OR (actor_kind = 'operator') = (actor_id = 'operator'));
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_admin_actor;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_admin_actor CHECK (actor_kind = 'agent' OR (actor_kind = 'admin') = (actor_id = 'admin'));

-- An entry names up to 32 records (identity.maxRefs), as a sync's with its accounts and a decision's with its rules do.
-- The CHECK of 0004 took 8, so a longer one waited in the outbox for ever.
ALTER TABLE identity.audit_log DROP CONSTRAINT audit_log_refs_check;
ALTER TABLE identity.audit_log ADD CONSTRAINT audit_log_refs_check CHECK (
    jsonb_typeof(refs) = 'array' AND jsonb_array_length(refs) <= 32 AND octet_length(refs::text) <= 12000);
