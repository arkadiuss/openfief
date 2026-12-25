-- The orchestration context's schema: when each fief's agent wakes, what it is told of, and its wakes (docs/DESIGN.md
-- D-260). Only the orchestration context reads or writes it. The rules are the domain's (internal/orchestration); the
-- constraints here are the second line of defence. No amount, text of an agent's or text of the owner's is stored: an
-- event names what happened by its ID (GR-12).

-- A fief as orchestration keeps it. Its row is the lock a decision on its wakes is made under.
CREATE TABLE orchestration.fief (
    fief_id text PRIMARY KEY CHECK (fief_id <> ''),
    -- What the owner set, null for the defaults. The weekday counts from Sunday, 0.
    cadence     text     CHECK (cadence IN ('weekly', 'trading_day')),
    weekday     smallint CHECK (weekday BETWEEN 0 AND 6),
    event_wakes integer  CHECK (event_wakes >= 0),
    -- When its agent could first be woken, and until when its scheduled wakes are dealt with.
    began_at     timestamptz,
    due_through  timestamptz,
    -- When a scheduled wake was due that waited when the owner changed the schedule, which it no longer follows from.
    owed_at      timestamptz,
    -- When the next scheduled wake is due, or the first since that reached no agent: what the owner is told of.
    planned_at   timestamptz,
    CONSTRAINT fief_weekly_has_weekday CHECK ((cadence IS NOT DISTINCT FROM 'weekly') = (weekday IS NOT NULL)),
    CONSTRAINT fief_begun_whole CHECK ((began_at IS NULL) = (due_through IS NULL))
);

-- One row per event, whatever number of times it is delivered: it is known by its fief, kind and reference.
CREATE TABLE orchestration.event (
    event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id  text NOT NULL REFERENCES orchestration.fief (fief_id),
    kind     text NOT NULL CHECK (kind IN ('price_trigger', 'news_trigger', 'fill', 'approval_decided', 'policy_denied', 'owner_feedback', 'lease_breach', 'kill')),
    -- The ID of what happened, in the context it happened in.
    ref      text NOT NULL CHECK (ref <> '' AND octet_length(ref) <= 256),
    -- waiting may cause a wake, held goes with the next one and causes none, taken went with one, and set_aside goes
    -- with none any more, after too many of the wakes that told the agent of it failed.
    state       text NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'held', 'taken', 'set_aside')),
    -- How many wakes failed that told the agent of it.
    failed_tellings integer NOT NULL DEFAULT 0 CHECK (failed_tellings >= 0),
    received_at timestamptz NOT NULL,
    CONSTRAINT event_once UNIQUE (fief_id, kind, ref)
);
CREATE INDEX event_untaken ON orchestration.event (fief_id) WHERE state IN ('waiting', 'held');

-- One row per wake, stored before anything starts.
CREATE TABLE orchestration.wake (
    wake_id  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    fief_id  text NOT NULL REFERENCES orchestration.fief (fief_id),
    agent_id text NOT NULL CHECK (agent_id <> ''),
    cause    text NOT NULL CHECK (cause IN ('schedule', 'event', 'owner_feedback')),
    -- When a scheduled wake was due.
    due_at   timestamptz,
    -- Whether a scheduled one started without the prices of the day it was due on.
    no_prices boolean NOT NULL DEFAULT false,
    state    text NOT NULL CHECK (state IN ('recorded', 'running', 'done', 'failed', 'timed_out')),
    -- Why it failed, and what was in the way of one that never started, or was stopped, for it.
    failure  text NOT NULL DEFAULT '' CHECK (failure IN ('', 'blocked', 'agent', 'not_started', 'core_lost', 'core_stopped')),
    block    text NOT NULL DEFAULT '' CHECK (block IN ('', 'unknown', 'agents_off', 'no_permissions', 'kill', 'fief_not_active', 'fief_over')),
    recorded_at timestamptz NOT NULL,
    started_at  timestamptz,
    ended_at    timestamptz,
    -- When an open wake should have gone on: after that any replica starts it again or takes it for lost.
    overdue_at  timestamptz NOT NULL,
    -- When the runner said that the agent was awake. A wake that ends without it, for nothing known, is tried again as
    -- another one: try counts those for the same thing, for_at is when that was due or happened, and given_up says that
    -- something known got in the way of the next try.
    awake_at timestamptz,
    try      smallint NOT NULL DEFAULT 1 CHECK (try >= 1),
    for_at   timestamptz NOT NULL,
    given_up boolean NOT NULL DEFAULT false,
    -- Since when a running one is to be stopped, when that was last asked for, and how it ends then.
    stop_since    timestamptz,
    stop_asked_at timestamptz,
    stop_state    text NOT NULL DEFAULT '' CHECK (stop_state IN ('', 'failed', 'timed_out')),
    stop_failure  text NOT NULL DEFAULT '' CHECK (stop_failure IN ('', 'blocked', 'agent', 'not_started', 'core_lost', 'core_stopped')),
    stop_block    text NOT NULL DEFAULT '' CHECK (stop_block IN ('', 'agents_off', 'no_permissions', 'kill', 'fief_not_active', 'fief_over')),
    CONSTRAINT wake_stop_whole CHECK ((stop_since IS NULL) = (stop_asked_at IS NULL) AND (stop_since IS NULL) = (stop_state = '')
        AND (stop_state = 'failed') = (stop_failure <> '') AND (stop_failure = 'blocked') = (stop_block <> '')
        AND (stop_since IS NULL OR started_at IS NOT NULL)),
    CONSTRAINT wake_awake_once_started CHECK (awake_at IS NULL OR started_at IS NOT NULL),
    CONSTRAINT wake_done_was_awake CHECK (state NOT IN ('done', 'timed_out') OR awake_at IS NOT NULL),
    CONSTRAINT wake_given_up_unheard CHECK (NOT given_up OR (state = 'failed' AND awake_at IS NULL)),
    CONSTRAINT wake_only_scheduled_waits CHECK (cause = 'schedule' OR NOT no_prices),
    CONSTRAINT wake_scheduled_was_due CHECK ((cause = 'schedule') = (due_at IS NOT NULL)),
    CONSTRAINT wake_failed_has_reason CHECK ((state = 'failed') = (failure <> '')),
    CONSTRAINT wake_blocked_has_block CHECK ((failure = 'blocked') = (block <> '')),
    CONSTRAINT wake_times CHECK ((state IN ('recorded', 'running')) = (ended_at IS NULL)
        AND (state <> 'recorded' OR started_at IS NULL)
        AND (state = 'recorded' OR failure = 'blocked' OR started_at IS NOT NULL))
);
-- One wake at a time per fief, over any number of replicas.
CREATE UNIQUE INDEX wake_one_open ON orchestration.wake (fief_id) WHERE ended_at IS NULL;
CREATE INDEX wake_history ON orchestration.wake (fief_id, wake_id DESC);
CREATE INDEX wake_ended ON orchestration.wake (ended_at);

-- The events each wake took. One whose wake didn't end as done is taken by a later one too.
CREATE TABLE orchestration.wake_event (
    wake_id  bigint NOT NULL REFERENCES orchestration.wake (wake_id),
    event_id bigint NOT NULL REFERENCES orchestration.event (event_id),
    PRIMARY KEY (wake_id, event_id)
);
CREATE INDEX wake_event_event ON orchestration.wake_event (event_id);
