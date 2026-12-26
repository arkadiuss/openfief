-- What a fief's value and its peak follow from (docs/DESIGN.md D-246, D-267, D-272): what it held after each change, and
-- what it was worth at the end of each day. The peak itself has no row: it is worked out from these, the lease the fief
-- opened with and the values around its cash flows, none of which ever changes, so it is never lowered, whichever core
-- asks and after whatever restart.
--
-- What becomes of the fiefs already here (D-161): each stays as it is, with no book from its opening. What it held
-- before is not made up, so neither its value then nor its peak is known, and what needs them is refused with that
-- reason. Such a fief is closed or revoked, and a new one opened.
CREATE TABLE fiefs.book (
    fief_id      text   NOT NULL REFERENCES fiefs.fief (fief_id),
    -- The version of the fief that this is of.
    version      bigint NOT NULL CHECK (version >= 1),
    at           timestamptz NOT NULL CHECK (isfinite(at)),
    -- The fill that changed it, if one did.
    execution_id text,
    -- The lease's money that is in no holding, below zero after a fill past the lease.
    cash         numeric NOT NULL CHECK (cash > '-Infinity' AND cash < 'Infinity'),
    -- What it holds: each an ISIN and, at the same place in the other lists, the symbol of the listing and the units.
    isins        text[]  NOT NULL CHECK (array_position(isins, NULL) IS NULL),
    symbols      text[]  NOT NULL CHECK (array_position(symbols, NULL) IS NULL),
    units        fiefs.units[] NOT NULL CHECK (array_position(units, NULL) IS NULL),
    PRIMARY KEY (fief_id, version),
    CONSTRAINT book_holdings_are_whole CHECK (cardinality(symbols) = cardinality(isins) AND cardinality(units) = cardinality(isins)),
    CONSTRAINT book_fill UNIQUE (fief_id, execution_id),
    FOREIGN KEY (fief_id, execution_id) REFERENCES fiefs.booking (fief_id, execution_id)
);
CREATE TRIGGER book_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.book
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();

-- What a fief was worth at the end of a day, by that day's own closes, given once. A day with no row couldn't be valued
-- yet, and is tried again.
CREATE TABLE fiefs.day_value (
    fief_id   text NOT NULL REFERENCES fiefs.fief (fief_id),
    day       date NOT NULL CHECK (isfinite(day)),
    value     fiefs.amount NOT NULL,
    valued_at timestamptz  NOT NULL,
    PRIMARY KEY (fief_id, day)
);
CREATE TRIGGER day_value_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON fiefs.day_value
    FOR EACH STATEMENT EXECUTE FUNCTION fiefs.refuse_change();
