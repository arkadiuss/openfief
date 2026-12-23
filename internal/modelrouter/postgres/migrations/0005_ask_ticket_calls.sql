-- The tool calls the core handed the plugin in a question's answers (D-231): call ID to the tool's name, or "" for a
-- tool the call that produced it did not offer. A tool result of the question is believed to come from one of them,
-- and carries that tool's data tier, whatever the plugin labels it. Names and IDs only, never an argument or a result.
ALTER TABLE modelrouter.ask_tickets ADD COLUMN handed_calls jsonb NOT NULL DEFAULT '{}'::jsonb
    CHECK (jsonb_typeof(handed_calls) = 'object');
