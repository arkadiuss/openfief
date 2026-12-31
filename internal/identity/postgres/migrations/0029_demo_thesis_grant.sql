-- A thesis grant can name the visitors of a demo, all of them together as '*', and only for one account (D-297, D-300).
-- Only the demo's seed run gives one, and the core gives none on a database without the demo marker. No row is there
-- before this, so nothing that is stored changes.
ALTER TABLE identity.thesis_grants
    DROP CONSTRAINT thesis_grants_holder_kind_check,
    DROP CONSTRAINT thesis_grants_check,
    ADD CONSTRAINT thesis_grants_holder_kind CHECK (holder_kind IN ('person', 'script_token', 'view_plugin', 'demo_session')),
    ADD CONSTRAINT thesis_grants_holder CHECK (
        (holder_kind IN ('person', 'script_token') AND holder_id ~ '^[0-9a-f]{16}$')
        OR (holder_kind = 'view_plugin' AND holder_id ~ '^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$')
        OR (holder_kind = 'demo_session' AND holder_id = '*' AND target_kind = 'account'));
