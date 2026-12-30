-- D-120: the owner deletes an account whose transactions are all deleted, such as a mistyped bond lot's. The log keeps
-- its history (D-18), whose foreign keys need the account's row, so the row stays, marked removed. The rows move to
-- ledger.account_records, and ledger.accounts becomes the view of the accounts there are: every reader of
-- ledger.accounts sees no removed account, without a condition of its own. A later column of an account goes on both.
ALTER TABLE ledger.accounts RENAME TO account_records;
ALTER TABLE ledger.account_records ADD COLUMN removed_at timestamptz;

CREATE VIEW ledger.accounts AS
    SELECT id, institution, name, opened_on_seeding_day FROM ledger.account_records WHERE removed_at IS NULL;

-- Nothing is written into a removed account. The key-share lock waits for a removal that runs now, which locks the row
-- FOR UPDATE, and then sees it; a removal waits for this lock in turn, and then sees what was written. So a transaction
-- booked while its account is removed is either refused or keeps the account, never hidden with it.
CREATE FUNCTION ledger.refuse_removed_account() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    gone timestamptz;
BEGIN
    SELECT removed_at INTO gone FROM ledger.account_records WHERE id = NEW.account_id FOR KEY SHARE;
    IF gone IS NOT NULL THEN
        RAISE EXCEPTION 'ledger.%: the account was removed', TG_TABLE_NAME USING ERRCODE = 'OFA03';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER transaction_versions_not_removed
    BEFORE INSERT ON ledger.transaction_versions
    FOR EACH ROW EXECUTE FUNCTION ledger.refuse_removed_account();
CREATE TRIGGER assertion_checks_not_removed
    BEFORE INSERT OR UPDATE ON ledger.assertion_checks
    FOR EACH ROW EXECUTE FUNCTION ledger.refuse_removed_account();
