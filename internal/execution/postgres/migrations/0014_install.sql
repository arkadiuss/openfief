-- The install of its agent's plugin that sent an intent (docs/DESIGN.md D-307): a reinstalled agent is another agent, and
-- what the earlier install sent that no broker has is refused. An agent's intent always names one, and only the owner's
-- own sale names none. Of an intent from before nobody knows which install sent it, so it says 'unknown', which is no
-- install's UID: it is refused too.
ALTER TABLE execution.intent ADD COLUMN install_uid text;
UPDATE execution.intent SET install_uid = 'unknown' WHERE origin = 'agent';
ALTER TABLE execution.intent ADD CONSTRAINT intent_names_install
    CHECK (CASE WHEN origin = 'sell_all' THEN install_uid IS NULL ELSE install_uid IS NOT NULL AND install_uid <> '' END);
