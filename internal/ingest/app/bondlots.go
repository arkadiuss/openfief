package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Errors an Owners implementation wraps, so the use cases can tell a caller
// who must log in again from one who may not do this.
var (
	// ErrNoSession reports a session token that is missing, unknown,
	// expired or revoked.
	ErrNoSession error = &kernel.RefusalError{
		Text:   "no valid session",
		Public: kernel.TextNoSession,
	}
	// ErrNotOwner reports a valid session without owner scope, or an origin
	// the core does not serve the owner on.
	ErrNotOwner error = &kernel.RefusalError{
		Text:   "only the owner may do this",
		Public: kernel.TextNotOwner,
	}
)

// ErrNoConnector reports an account that has no connector instance to
// hand a bond lot or a statement file to: none is bound to it, or more than
// one is, so the core can't tell which is the right one.
var ErrNoConnector error = &kernel.RefusalError{
	Text:   "no single connector instance is bound to the account",
	Public: "This account isn't connected to exactly one connector, so nothing was changed. Connect it on the Accounts page to the one connector that reads its institution.",
}

// Owners checks that a session is the owner's, with owner scope, on the
// origin the browser uses (author decision, auth split), and which accounts
// it may change, as the core's authorizer answers (D-163). cmd/core
// implements it over the identity context.
type Owners interface {
	// CheckOwner returns nil for an owner-scoped session token valid on
	// origin, an error wrapping ErrNoSession or ErrNotOwner when it is not,
	// and any other error when it can't tell.
	CheckOwner(ctx context.Context, origin, sessionToken string) error
	// Changeable returns those of accounts the owner-scoped session token
	// valid on origin may change, in their order; it fails as CheckOwner
	// does.
	Changeable(ctx context.Context, origin, sessionToken string, accounts []ledger.AccountID) ([]ledger.AccountID, error)
}

// ErrLotSyncing reports a bond lot deletion refused because the account's
// connector instance is syncing: the sync may already have read the lot,
// and would book its coupons after the deletion (D-154).
var ErrLotSyncing error = &kernel.RefusalError{
	Text:   "the account's connector is syncing it now; delete the lot again when the sync ends",
	Public: "The account's connector is syncing it right now, so the lot wasn't deleted. Delete it again when the sync ends.",
}

// deleteTimeout bounds a bond lot deletion's call and import, which hold
// the instance's claim; the claim lasts leaseMargin longer.
const deleteTimeout = 5 * time.Minute

// AccountBindings finds the connector instances bound to an account.
// *ingest/postgres.Store implements it.
type AccountBindings interface {
	BoundInstances(ctx context.Context, account ledger.AccountID) ([]string, error)
}

// BatchRecorder records a completed import batch of a connector instance
// that is not a sync, such as an upload or a manual entry, in the import
// batch history; syncs are recorded by their SyncStore. Recording a batch
// ID again is an error. *ingest/postgres.Store implements it.
type BatchRecorder interface {
	RecordBatch(ctx context.Context, instance string, b *ingest.Batch) error
}

// AccountTransactions reads an account's current transactions;
// ledger/app.Ledger implements it.
type AccountTransactions interface {
	CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
}

// StoredTerms reads the bond series' terms the core has.
// *valuation/postgres.Store implements it.
type StoredTerms interface {
	// AllBondTerms returns every stored series' terms by ISIN.
	AllBondTerms(ctx context.Context) (map[ledger.ISIN]pl.Terms, error)
}

// EntryLock lets one entry of bond lots at a time decide what it replaces.
// *ingest/postgres.Store implements it.
type EntryLock interface {
	// LockLotEntries waits for every other entry that holds the lock, and holds
	// it until the transaction ctx carries ends.
	LockLotEntries(ctx context.Context) error
}

// Confirmed is what the owner confirmed that lots replace.
type Confirmed struct {
	// Everything says that the caller doesn't ask to keep what was entered.
	Everything bool
	// Replaces names what the owner was asked about, as an
	// ingest.ReplacesError or ReadList.Replaces does. A lot that replaces
	// anything else is refused.
	Replaces []string
}

// BondLots takes treasury bond lots the owner enters by hand in the
// built-in UI (D-9) and hands each to the connector instance bound to its
// account, which maps it; the core imports what it delivers like any
// other batch (D-49). Nothing else writes a lot into the ledger.
type BondLots struct {
	Owners     Owners
	Bindings   AccountBindings
	Connectors *Connectors
	// Batches records each completed batch in the import batch history.
	Batches BatchRecorder
	// Booked reads the account's current transactions, from which Delete
	// tells the connector what it booked there (D-154), and ReadLines which
	// lots are entered already; nil tells neither anything, so only the lot's
	// own transactions are deleted.
	Booked AccountTransactions
	// Entries lets one entry of lots at a time decide what it replaces; nil lets
	// them all.
	Entries EntryLock
	// Terms reads the series' terms, to tell the owner before a lot replaces
	// those they entered with the published ones (D-97); nil tells nothing.
	Terms StoredTerms
	// Claims claims the account's instance against its syncs while Delete
	// runs, so no sync that read the lot books its coupons after the
	// deletion (D-154); nil claims nothing.
	Claims SyncClaims
	// Now returns the time a claim starts from; Claims needs it.
	Now func() time.Time
	// Today returns the date a lot may be bought on at the latest.
	Today func() kernel.Date
	// NewBatchID returns a fresh import batch ID.
	NewBatchID func() ingest.BatchID
	// Audit keeps each entry and deletion of a lot with its audit entry;
	// nil enters none.
	Audit ChangeAuditor
}

// Add checks that the caller is the owner (an owner-scoped session on
// origin) and that lot is valid as of today, then hands it to the one
// connector instance bound to account as a new import batch, and returns
// the completed batch, after recording it in the import batch history.
// Errors wrap ErrNoSession or ErrNotOwner for a caller
// who may not, ingest.ErrInvalidBondLot for a lot that breaks a rule,
// ErrNoConnector for an account without exactly one bound instance,
// ErrEntryRefused or ErrNoEntries for a connector that won't take it,
// ErrConnectorUnavailable for one that can't be reached, and
// ingest.ErrAccountNotBound for a delivery into another account.
// Entering the same lot again imports nothing new. A lot that would replace
// another of its series and day is refused with ingest.ErrBondLotEntered, and one
// that would replace terms the owner entered with other published ones with
// ingest.ErrBondTermsEntered, in an *ingest.ReplacesError, unless confirmed names
// it. Both are decided in the transaction that books the lot.
func (b *BondLots) Add(ctx context.Context, origin, sessionToken string, account ledger.AccountID, lot *ingest.BondLot, confirmed Confirmed) (ingest.Batch, error) {
	if err := mayChange(ctx, b.Owners, origin, sessionToken, account); err != nil {
		return ingest.Batch{}, fmt.Errorf("adding a bond lot: %w", err)
	}
	if err := lot.Validate(b.Today()); err != nil {
		return ingest.Batch{}, fmt.Errorf("adding a bond lot: %w", err)
	}
	batch, err := b.add(ctx, origin, sessionToken, account, []ingest.BondLot{*lot}, confirmed)
	if err != nil {
		return ingest.Batch{}, fmt.Errorf("adding a bond lot: %w", err)
	}
	return batch, nil
}

// ReadLines reads a list of lots for the owner who may change account, and
// books nothing (D-315): what each line names, or why it can't be booked
// (ingest.ReadBondLotLines), and what the account already has under its series
// and purchase date, which booking it changes. Only when the owner entered the
// terms of one of its series does it ask the account's connector which
// published ones would replace them. It fails as Add does for a caller who may
// not, or for the connector, and with ingest.ErrBondLotLines for a list without
// a lot or with too many.
func (b *BondLots) ReadLines(ctx context.Context, origin, sessionToken string, account ledger.AccountID, text string) (*ReadList, error) {
	out, err := b.readLines(ctx, origin, sessionToken, account, text)
	if err != nil {
		return nil, fmt.Errorf("reading bond lots: %w", err)
	}
	lots := out.lots()
	own, err := b.ownTerms(ctx, lots)
	if err != nil {
		return nil, fmt.Errorf("reading bond lots: %w", err)
	}
	if len(own) == 0 {
		return out, nil
	}
	_, prepared, err := b.prepare(ctx, account, lots)
	if err != nil {
		return nil, fmt.Errorf("reading bond lots: %w", err)
	}
	out.Terms = ingest.Replaced(own, prepared.BondTerms())
	for i := range out.Terms {
		out.Replaces = append(out.Replaces, out.Terms[i].Name())
	}
	return out, nil
}

// ReadList is a list of lots as read, for the owner to check.
type ReadList struct {
	Lines []ReadLine
	// LeftOut are the lines that name no lot.
	LeftOut []ingest.TextLine
	// Terms are the terms the owner entered that booking the list replaces with
	// the published ones.
	Terms []ingest.ReplacedTerms
	// Replaces names every lot and terms booking the list replaces, for the
	// owner to confirm.
	Replaces []string
}

// lots are the lots booking the list books.
func (l *ReadList) lots() []ingest.BondLot {
	var out []ingest.BondLot
	for i := range l.Lines {
		if l.Lines[i].Books() {
			out = append(out, l.Lines[i].Lot)
		}
	}
	return out
}

// ReadLine is a line of a list of lots and what the account has of it.
type ReadLine struct {
	ingest.BondLotLine

	// Entered is the lot of the line's series and purchase date the account
	// already has, nil without one, and Changes says that booking the line
	// makes another lot of it.
	Entered *ingest.EnteredBondLot
	Changes bool
}

// AddLines books every lot of a list as one import batch, in one transaction,
// and returns the lines as ReadLines read them just before (D-315). With any
// line wrong, or only skipped ones, it books none, wrapping
// ingest.ErrBondLotLines; otherwise it fails as Add does, also when a lot would
// change another, or terms the owner entered, that confirmed doesn't name.
// Booking the same list again, as a form sent twice does, changes nothing
// (D-98).
func (b *BondLots) AddLines(ctx context.Context, origin, sessionToken string, account ledger.AccountID, text string, confirmed []string) (ingest.Batch, []ReadLine, error) {
	list, err := b.readLines(ctx, origin, sessionToken, account, text)
	if err != nil {
		return ingest.Batch{}, nil, fmt.Errorf("adding bond lots: %w", err)
	}
	for i := range list.Lines {
		if list.Lines[i].Problem != "" {
			return ingest.Batch{}, nil, fmt.Errorf("adding bond lots: %w: line %d", ingest.ErrBondLotLines, list.Lines[i].Number)
		}
	}
	lots := list.lots()
	if len(lots) == 0 {
		return ingest.Batch{}, nil, fmt.Errorf("adding bond lots: %w: every line is skipped", kernel.Refuse(ingest.ErrBondLotLines,
			"No line of the list adds a lot, so nothing was added."))
	}
	batch, err := b.add(ctx, origin, sessionToken, account, lots, Confirmed{Replaces: confirmed})
	if err != nil {
		return ingest.Batch{}, nil, fmt.Errorf("adding bond lots: %w", err)
	}
	return batch, list.Lines, nil
}

// Delete deletes the lot of account that key names, as a correction
// (D-100), for the owner whose session sessionToken is, on origin: it hands
// the key to the one connector instance bound to account, with the
// account's current transactions that instance delivered (ingest.BookedBy),
// and the connector delivers a deletion of each of the lot's transactions
// and of each one it booked for the lot since, such as its coupons, so
// their cash goes too (D-154); Delete imports them as a new transactions
// batch. Each deletion supersedes its transaction, which the ledger keeps
// (D-18); deleting it again changes nothing. Delete holds the instance's
// sync claim from reading what was booked to importing the deletions, so
// a sync either ran before it, and what it booked for the lot is deleted
// too, or runs after it, when the lot is no longer open; while a sync
// holds the claim Delete wraps ErrLotSyncing. A key without
// a series or date wraps ingest.ErrInvalidBondLot, and a lot never entered
// wraps ledger.ErrNothingToDelete; otherwise Delete fails as Add does.
func (b *BondLots) Delete(ctx context.Context, origin, sessionToken string, account ledger.AccountID, key ingest.BondLotKey) (ingest.Batch, error) {
	if err := mayChange(ctx, b.Owners, origin, sessionToken, account); err != nil {
		return ingest.Batch{}, fmt.Errorf("deleting a bond lot: %w", err)
	}
	if err := key.Validate(); err != nil {
		return ingest.Batch{}, fmt.Errorf("deleting a bond lot: %w", err)
	}
	instance, err := boundInstance(ctx, b.Bindings, account)
	if err != nil {
		return ingest.Batch{}, fmt.Errorf("deleting a bond lot: %w", err)
	}
	batch, err := b.deleteClaimed(ctx, &deletion{
		origin: origin, sessionToken: sessionToken, instance: instance, account: account, key: key,
	})
	if err != nil {
		return ingest.Batch{}, fmt.Errorf("deleting a bond lot: %w", err)
	}
	return batch, nil
}

// readLines is ReadLines without the terms that would be replaced.
func (b *BondLots) readLines(ctx context.Context, origin, sessionToken string, account ledger.AccountID, text string) (*ReadList, error) {
	if err := mayChange(ctx, b.Owners, origin, sessionToken, account); err != nil {
		return nil, err
	}
	list, err := ingest.ReadBondLotLines(text, b.Today())
	if err != nil {
		return nil, fmt.Errorf("the list: %w", err)
	}
	entered, err := b.entered(ctx, account)
	if err != nil {
		return nil, err
	}
	out := &ReadList{Lines: make([]ReadLine, len(list.Lines)), LeftOut: list.LeftOut}
	for i := range list.Lines {
		l := &list.Lines[i]
		out.Lines[i].BondLotLine = *l
		if had, ok := entered[l.Lot.Key()]; ok && l.Books() {
			out.Lines[i].Entered, out.Lines[i].Changes = &had, !had.SameAs(&l.Lot)
		}
	}
	out.Replaces = entered.Replaces(out.lots())
	return out, nil
}

// entered returns the lots account has, or none without Booked.
func (b *BondLots) entered(ctx context.Context, account ledger.AccountID) (ingest.Entered, error) {
	if b.Booked == nil {
		return ingest.Entered{}, nil
	}
	current, err := b.Booked.CurrentTransactions(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("transactions of %s: %w", account, err)
	}
	return ingest.EnteredBondLots(current), nil
}

// ownTerms returns the terms the owner entered for a series of lots whose terms
// are left to the connector, or none without Terms.
func (b *BondLots) ownTerms(ctx context.Context, lots []ingest.BondLot) ([]pl.Terms, error) {
	if b.Terms == nil || !slices.ContainsFunc(lots, func(l ingest.BondLot) bool { return l.Pending() }) {
		return nil, nil
	}
	stored, err := b.Terms.AllBondTerms(ctx)
	if err != nil {
		return nil, fmt.Errorf("the series' terms: %w", err)
	}
	own := ingest.OwnTerms(slices.Collect(maps.Values(stored)), lots)
	slices.SortFunc(own, func(x, y pl.Terms) int { return strings.Compare(x.Series.String(), y.Series.String()) })
	return own, nil
}

// prepare has the one connector instance bound to account map lots, and returns
// it with what it delivers, of which nothing is written yet.
func (b *BondLots) prepare(ctx context.Context, account ledger.AccountID, lots []ingest.BondLot) (string, *PreparedDelivery, error) {
	instance, err := boundInstance(ctx, b.Bindings, account)
	if err != nil {
		return "", nil, err
	}
	prepared, err := b.Connectors.PrepareBondLots(ctx, instance, b.NewBatchID(), account, &ingest.BondLotEntries{Lots: lots})
	return instance, prepared, err
}

// keep refuses lots that would replace what the owner entered before and
// confirmed doesn't name: another lot of the same series and day, or the terms of
// a series. Without prepared, what the connector delivers for them, it can't tell
// which terms would be, and then leaves lots of such a series for later.
func (b *BondLots) keep(ctx context.Context, account ledger.AccountID, lots []ingest.BondLot, prepared *PreparedDelivery, confirmed Confirmed) error {
	if confirmed.Everything {
		return nil
	}
	entered, err := b.entered(ctx, account)
	if err != nil {
		return err
	}
	own, err := b.ownTerms(ctx, lots)
	if err != nil {
		return err
	}
	var terms []ingest.ReplacedTerms
	switch {
	case prepared != nil:
		terms = ingest.Replaced(own, prepared.BondTerms())
	case len(own) > 0:
		return nil
	}
	if err := entered.KeepsAll(lots, terms, confirmed.Replaces); err != nil {
		return fmt.Errorf("without the owner's confirmation: %w", err)
	}
	return nil
}

// add hands lots, checked already, to the one connector instance bound to
// account and imports and records what it delivers as one audited change. What
// they replace is decided in the change's transaction, where no other entry
// comes between, and before the connector is asked where that can be told.
func (b *BondLots) add(ctx context.Context, origin, sessionToken string, account ledger.AccountID, lots []ingest.BondLot, confirmed Confirmed) (ingest.Batch, error) {
	if err := b.keep(ctx, account, lots, nil, confirmed); err != nil {
		return ingest.Batch{}, err
	}
	// The connector is asked before the change's transaction opens: no network
	// call is made inside it (D-211). Only its writes are the change.
	instance, prepared, err := b.prepare(ctx, account, lots)
	if err != nil {
		return ingest.Batch{}, err
	}
	var batch ingest.Batch
	err = audited(ctx, b.Audit, origin, sessionToken, auditBondLotAdded, []string{accountRef(account), instanceRef(instance)}, func(ctx context.Context) error {
		if b.Entries != nil {
			if lockErr := b.Entries.LockLotEntries(ctx); lockErr != nil {
				return fmt.Errorf("locking the entries of lots: %w", lockErr)
			}
		}
		if keepErr := b.keep(ctx, account, lots, prepared, confirmed); keepErr != nil {
			return keepErr
		}
		var importErr error
		if batch, importErr = b.Connectors.Commit(ctx, prepared); importErr != nil {
			return fmt.Errorf("import bond lots into %s: %w", instance, importErr)
		}
		return b.Batches.RecordBatch(ctx, instance, &batch)
	})
	if err != nil {
		return ingest.Batch{}, err
	}
	return batch, nil
}

// deletion is a bond lot deletion the owner asked for: the lot key of account,
// whose connector instance is instance.
type deletion struct {
	origin, sessionToken string
	instance             string
	account              ledger.AccountID
	key                  ingest.BondLotKey
}

// deleteClaimed claims the instance against its syncs, deletes the lot
// (deleteLot), and releases the claim; a failed release fails the deletion
// too. The claim is not part of the change: it is held from before the
// connector is asked to after the deletion's transaction commits.
func (b *BondLots) deleteClaimed(ctx context.Context, d *deletion) (ingest.Batch, error) {
	instance := d.instance
	release, err := b.claim(ctx, instance)
	if err != nil {
		return ingest.Batch{}, err
	}
	batch, err := b.deleteLot(ctx, d)
	if rerr := release(); rerr != nil {
		return ingest.Batch{}, errors.Join(err, rerr)
	}
	if err != nil {
		return ingest.Batch{}, err
	}
	return batch, nil
}

// claim claims instance against its syncs for deleteTimeout and leaseMargin
// from now, and returns the function that releases that claim, and no
// other; while a sync holds it, it fails wrapping ErrLotSyncing. Without
// Claims it claims nothing.
func (b *BondLots) claim(ctx context.Context, instance string) (func() error, error) {
	if b.Claims == nil {
		return func() error { return nil }, nil
	}
	now := b.Now()
	until := now.Add(deleteTimeout + leaseMargin)
	if _, err := b.Claims.ClaimSync(ctx, instance, now, until); err != nil {
		if errors.Is(err, ErrSyncRunning) {
			return nil, fmt.Errorf("%w: %w", ErrLotSyncing, err)
		}
		return nil, fmt.Errorf("claiming %s: %w", instance, err)
	}
	return func() error {
		if err := b.Claims.ReleaseSync(context.WithoutCancel(ctx), instance, until); err != nil {
			return fmt.Errorf("releasing %s: %w", instance, err)
		}
		return nil
	}, nil
}

// deleteLot tells the instance what it booked in the account with the key as a
// deleted lot, and imports and records its delivery, within deleteTimeout.
// The connector is asked first, outside any transaction, and only the import
// and the record of the batch are the change, audited (D-211).
func (b *BondLots) deleteLot(ctx context.Context, d *deletion) (ingest.Batch, error) {
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	instance := d.instance
	booked, err := b.booked(ctx, instance, d.account)
	if err != nil {
		return ingest.Batch{}, err
	}
	entries := &ingest.BondLotEntries{Deleted: []ingest.BondLotKey{d.key}, Booked: booked}
	prepared, err := b.Connectors.PrepareBondLots(ctx, instance, b.NewBatchID(), d.account, entries)
	if err != nil {
		return ingest.Batch{}, err
	}
	var batch ingest.Batch
	err = audited(ctx, b.Audit, d.origin, d.sessionToken, auditBondLotDeleted, []string{accountRef(d.account), instanceRef(instance)}, func(ctx context.Context) error {
		var importErr error
		if batch, importErr = b.Connectors.Commit(ctx, prepared); importErr != nil {
			return fmt.Errorf("import bond lots into %s: %w", instance, importErr)
		}
		if recordErr := b.Batches.RecordBatch(ctx, instance, &batch); recordErr != nil {
			return fmt.Errorf("recording the batch: %w", recordErr)
		}
		return nil
	})
	if err != nil {
		return ingest.Batch{}, err
	}
	return batch, nil
}

// booked returns the current transactions of account that instance
// delivered, keyed as it keyed them, or none without Booked.
func (b *BondLots) booked(ctx context.Context, instance string, account ledger.AccountID) ([]ledger.TransactionHeader, error) {
	if b.Booked == nil {
		return nil, nil
	}
	current, err := b.Booked.CurrentTransactions(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("transactions of %s: %w", account, err)
	}
	return ingest.BookedBy(instance, current), nil
}

// boundInstance returns the one connector instance bound to account, or an
// error wrapping ErrNoConnector when none or several are.
func boundInstance(ctx context.Context, bindings AccountBindings, account ledger.AccountID) (string, error) {
	instances, err := bindings.BoundInstances(ctx, account)
	if err != nil {
		return "", fmt.Errorf("connector bindings of %s: %w", account, err)
	}
	if len(instances) != 1 {
		return "", fmt.Errorf("%s: %w (%d bound)", account, ErrNoConnector, len(instances))
	}
	return instances[0], nil
}
