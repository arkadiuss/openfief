-- What an approval of a fief is about, kept on the decision: the version of its thesis that it signed (docs/DESIGN.md
-- D-244), and the install of the agent's plugin that it leased the fief to.
--
-- The fief's own row has the version it follows now and loses it when the approval is voided, while who may read a version
-- follows from every one the fief ever followed. An approval given again after that may sign another version.
--
-- The install is the UID of the plugin's resource, which no later plugin of the same name gets, a restored one included.
--
-- What is stored already (D-161): a decision is never changed, so those from before this column name none. The version
-- an open fief follows is on its row, and is read from there; one it followed before that stays the owner's alone. Its
-- agent acts on it only once the owner approves it again. No release has a way to make a fief, so none is expected.
ALTER TABLE fiefs.decision
    ADD COLUMN thesis_version integer CHECK (thesis_version >= 1),
    ADD CONSTRAINT decision_version_of_approval CHECK (thesis_version IS NULL OR event = 'approve'),
    ADD COLUMN agent_uid text CHECK (agent_uid ~ '^[-0-9A-Za-z]{1,128}$'),
    ADD CONSTRAINT decision_install_of_approval CHECK (agent_uid IS NULL OR event IN ('approve', 'reapprove'));
