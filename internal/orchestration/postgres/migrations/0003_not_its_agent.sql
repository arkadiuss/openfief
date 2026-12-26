-- A wake is also in the way of a fief that isn't its agent's any more, or that SpiceDB doesn't give the agent.
ALTER TABLE orchestration.wake DROP CONSTRAINT wake_block_check;
ALTER TABLE orchestration.wake ADD CONSTRAINT wake_block_check
    CHECK (block IN ('', 'unknown', 'agents_off', 'no_permissions', 'kill', 'fief_not_active', 'fief_over', 'agent_lost', 'not_granted'));
ALTER TABLE orchestration.wake DROP CONSTRAINT wake_stop_block_check;
ALTER TABLE orchestration.wake ADD CONSTRAINT wake_stop_block_check
    CHECK (stop_block IN ('', 'agents_off', 'no_permissions', 'kill', 'fief_not_active', 'fief_over', 'agent_lost', 'not_granted'));
