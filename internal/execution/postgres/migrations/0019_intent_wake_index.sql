-- The owner reads the intents of one wake and counts those of a page of wakes (docs/DESIGN.md D-298).
CREATE INDEX intent_wake ON execution.intent (fief_id, wake_id) WHERE wake_id IS NOT NULL;
