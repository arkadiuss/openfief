-- The admission tickets of the Ask box's questions (D-208): one row for each question the core let go to a model,
-- with the session it was admitted for and what it has used of its caps, which the core counts every call of the
-- question against, whatever the plugin that asks declares. id is a SHA-256 of the ticket, never the ticket, which is
-- a bearer secret for one question. A row is forgotten once it has expired, as new tickets are issued. It holds no
-- question, answer or amount of the owner's.
CREATE TABLE modelrouter.ask_tickets (
    id                text        PRIMARY KEY CHECK (id ~ '^[0-9a-f]{64}$'),
    session_id        text        NOT NULL CHECK (session_id <> ''),
    opinions          boolean     NOT NULL,
    issued_at         timestamptz NOT NULL,
    expires_at        timestamptz NOT NULL CHECK (expires_at > issued_at),
    cap_model_calls   integer     NOT NULL CHECK (cap_model_calls >= 0),
    cap_tool_rounds   integer     NOT NULL CHECK (cap_tool_rounds >= 0),
    cap_tool_calls    integer     NOT NULL CHECK (cap_tool_calls >= 0),
    cap_output_tokens bigint      NOT NULL CHECK (cap_output_tokens >= 0),
    model_calls       integer     NOT NULL DEFAULT 0 CHECK (model_calls >= 0),
    tool_rounds       integer     NOT NULL DEFAULT 0 CHECK (tool_rounds >= 0),
    tool_calls        integer     NOT NULL DEFAULT 0 CHECK (tool_calls >= 0),
    output_tokens     bigint      NOT NULL DEFAULT 0 CHECK (output_tokens >= 0)
);
CREATE INDEX ask_tickets_by_expiry ON modelrouter.ask_tickets (expires_at);
