-- The version of its thesis that an approval of a fief signed (docs/DESIGN.md D-244), kept on the decision. The fief's own
-- row has the version it follows now and loses it when the approval is voided, while who may read a version follows from
-- every one the fief ever followed. An approval given again after that may sign another version.
--
-- What is stored already (D-161): a decision is never changed, so those from before this column name none. The version
-- an open fief follows is on its row, and is read from there; one it followed before that stays the owner's alone. No
-- release has a way to make a fief, so none is expected.
ALTER TABLE fiefs.decision
    ADD COLUMN thesis_version integer CHECK (thesis_version >= 1),
    ADD CONSTRAINT decision_version_of_approval CHECK (thesis_version IS NULL OR event = 'approve');
