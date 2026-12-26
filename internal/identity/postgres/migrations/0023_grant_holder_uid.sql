-- The install of the view plugin that a grant was given to: the UID of its Plugin resource, which no later plugin of the
-- same name gets. Without it, a view plugin uninstalled and another installed under its name while the core was down
-- inherited the first one's grants.
--
-- What becomes of the grants already here (D-161): they are kept and name no install, since this migration can't read
-- the cluster. The core's next start names the one installed now in each of its grants, and ends those it finds made
-- more than five minutes before that one was installed. A core from before this column leaves it empty, and is treated
-- the same at the start of the next one that knows it.
ALTER TABLE identity.grants
    ADD COLUMN holder_uid text,
    ADD CONSTRAINT grants_holder_uid CHECK (holder_uid IS NULL OR (holder_kind = 'view_plugin' AND holder_uid ~ '^[-0-9A-Za-z]{1,128}$'));
ALTER TABLE identity.thesis_grants
    ADD COLUMN holder_uid text,
    ADD CONSTRAINT thesis_grants_holder_uid CHECK (holder_uid IS NULL OR (holder_kind = 'view_plugin' AND holder_uid ~ '^[-0-9A-Za-z]{1,128}$'));
