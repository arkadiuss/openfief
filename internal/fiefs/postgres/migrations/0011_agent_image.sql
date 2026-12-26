-- The images that a fief's agent was seen to run (docs/DESIGN.md D-307): the one there was as the owner approved the fief,
-- or approved it again, and each that an upgrade of the same install brought later (upgraded). An upgrade needs no new
-- approval, so the fief's page and the audit log tell the owner of it.
--
-- The generation is the one of the plugin's resource, which rises with each change of it. So a replica that still sees the
-- resource as it was enters no image a second time.
--
-- What is stored already (D-161): a fief approved before has no row. The first image seen of it is entered as no upgrade,
-- since nobody knows what ran before.
CREATE TABLE fiefs.agent_image (
    seen_id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id    text NOT NULL REFERENCES fiefs.fief (fief_id),
    agent_uid  text NOT NULL CHECK (agent_uid ~ '^[-0-9A-Za-z]{1,128}$'),
    image      text NOT NULL CHECK (image <> ''),
    generation bigint NOT NULL CHECK (generation >= 0),
    upgraded   boolean NOT NULL,
    seen_at    timestamptz NOT NULL
);
CREATE INDEX agent_image_fief ON fiefs.agent_image (fief_id, seen_id);

CREATE TRIGGER agent_image_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.agent_image
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
