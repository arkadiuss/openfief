-- The simulated broker's own records (docs/DESIGN.md D-233, D-263): its accounts with their cash and holdings, the
-- orders it took, their fills, and what it reported, in order. It is a broker outside the ledger, so nothing here names
-- a table of the ledger or the gateway, and neither reads these. All of it is made up: the tables exist only in a
-- database that carries the demo's marker (D-68).

CREATE DOMAIN simbroker.amount AS numeric CHECK (VALUE > '-Infinity' AND VALUE < 'Infinity');

CREATE TABLE simbroker.account (
    account_id   text PRIMARY KEY CHECK (account_id <> ''),
    -- Names this account's events and begins its orders' IDs. An account removed and opened anew gets another.
    stream       text NOT NULL UNIQUE DEFAULT left(replace(gen_random_uuid()::text, '-', ''), 12),
    currency     text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    opening_cash simbroker.amount NOT NULL CHECK (opening_cash >= 0),
    -- By trade date, what working orders hold included.
    cash         simbroker.amount NOT NULL CHECK (cash >= 0),
    fee          simbroker.amount NOT NULL CHECK (fee >= 0),
    opened_at    timestamptz NOT NULL,
    -- The latest time the broker has seen, which never goes back, and the last day that every working order was tried
    -- on: a day that is over, or one with a price for each of them.
    clock_at     timestamptz NOT NULL,
    through      date NOT NULL,
    orders       bigint NOT NULL DEFAULT 0 CHECK (orders >= 0),
    events       bigint NOT NULL DEFAULT 0 CHECK (events >= 0)
);

CREATE TABLE simbroker.holding (
    account_id text NOT NULL REFERENCES simbroker.account (account_id) ON DELETE CASCADE,
    isin       text NOT NULL,
    symbol     text NOT NULL,
    units      simbroker.amount NOT NULL CHECK (units >= 0),
    PRIMARY KEY (account_id, isin, symbol)
);

CREATE TABLE simbroker.broker_order (
    order_id    text PRIMARY KEY CHECK (order_id <> ''),
    account_id  text NOT NULL REFERENCES simbroker.account (account_id) ON DELETE CASCADE,
    -- The order in which the account's orders were placed.
    number      bigint GENERATED ALWAYS AS IDENTITY,
    -- The gateway's reference, repeated as it came and taken twice if it comes twice. Empty for an order that didn't
    -- come through the gateway.
    client_ref  text NOT NULL,
    isin        text NOT NULL,
    symbol      text NOT NULL,
    side        text NOT NULL CHECK (side IN ('buy', 'sell')),
    units       simbroker.amount NOT NULL CHECK (units > 0),
    limit_price simbroker.amount NOT NULL CHECK (limit_price > 0),
    filled      simbroker.amount NOT NULL CHECK (filled >= 0 AND filled <= units),
    state       text NOT NULL CHECK (state IN ('open', 'filled', 'cancelled')),
    placed_at   timestamptz NOT NULL
);
CREATE INDEX broker_order_open ON simbroker.broker_order (account_id, number) WHERE state = 'open';
CREATE INDEX broker_order_client_ref ON simbroker.broker_order (account_id, client_ref);

-- An order fills whole, so it has one fill at most.
CREATE TABLE simbroker.fill (
    order_id  text PRIMARY KEY REFERENCES simbroker.broker_order (order_id) ON DELETE CASCADE,
    fill_id   text NOT NULL UNIQUE CHECK (fill_id <> ''),
    units     simbroker.amount NOT NULL CHECK (units > 0),
    price     simbroker.amount NOT NULL CHECK (price > 0),
    fee       simbroker.amount NOT NULL CHECK (fee >= 0),
    filled_at timestamptz NOT NULL
);

-- What the broker reported, numbered from 1 within the account, with no gap: the account's row is locked while they
-- are added, so a reader never passes one that comes later.
CREATE TABLE simbroker.event (
    account_id  text NOT NULL REFERENCES simbroker.account (account_id) ON DELETE CASCADE,
    seq         bigint NOT NULL CHECK (seq >= 1),
    kind        text NOT NULL CHECK (kind IN ('accepted', 'rejected', 'fill', 'cancelled')),
    -- Missing for an order that was refused, which there never was.
    order_id    text REFERENCES simbroker.broker_order (order_id) ON DELETE CASCADE CHECK ((order_id IS NULL) = (kind = 'rejected')),
    client_ref  text NOT NULL,
    -- As the order came, whatever it said.
    units       simbroker.amount NOT NULL,
    limit_price simbroker.amount NOT NULL,
    currency    text NOT NULL,
    -- What a cancel confirms filled in all, and the confirmation's name.
    filled      simbroker.amount NOT NULL,
    reference   text NOT NULL,
    at          timestamptz NOT NULL,
    PRIMARY KEY (account_id, seq)
);
