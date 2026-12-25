-- A fief that becomes active wakes its agent (docs/DESIGN.md D-260). The owner's feedback, which nothing ever sent,
-- is no kind of event and no cause of a wake any more.
ALTER TABLE orchestration.event DROP CONSTRAINT event_kind_check;
ALTER TABLE orchestration.event ADD CONSTRAINT event_kind_check
    CHECK (kind IN ('price_trigger', 'news_trigger', 'fill', 'approval_decided', 'policy_denied', 'fief_activated', 'lease_breach', 'kill'));
ALTER TABLE orchestration.wake DROP CONSTRAINT wake_cause_check;
ALTER TABLE orchestration.wake ADD CONSTRAINT wake_cause_check CHECK (cause IN ('schedule', 'event', 'activation'));
