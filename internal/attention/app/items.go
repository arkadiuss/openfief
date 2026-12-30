package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// Items are the attention item use cases (D-130): the checks raise and
// clear items, the owner acknowledges and resolves them, and every change
// lands in the store with its outbox event.
type Items struct {
	store  Store
	owners Owners
	now    func() time.Time
	checks []Check
	audit  ChangeAuditor
	keys   NewPasskeyNotices
	// accounts is where the accounts there are come from; nil ends no item
	// of a deleted one.
	accounts AccountLister
}

// New returns the use cases over store, with the owner's sessions checked
// by owners, changes timed by now, and checks swept by Sweep.
func New(store Store, owners Owners, now func() time.Time, checks ...Check) *Items {
	return &Items{store: store, owners: owners, now: now, checks: checks}
}

// WithAudit has every acknowledgement and resolution of the owner entered in
// the audit log through a (D-211), and returns s.
func (s *Items) WithAudit(a ChangeAuditor) *Items {
	s.audit = a
	return s
}

// WithNewPasskeyNotices asks n which sessions may settle the notice of a new
// passkey (D-183), and returns s. Without it none may.
func (s *Items) WithNewPasskeyNotices(n NewPasskeyNotices) *Items {
	s.keys = n
	return s
}

// AccountLister lists the accounts; *ledger/app.Ledger implements it.
type AccountLister interface {
	// Accounts returns every account, in ID order.
	Accounts(ctx context.Context) ([]ledger.Account, error)
}

// WithAccounts has every sweep end the items of the accounts that a doesn't
// list, which were deleted (D-120), and returns s.
func (s *Items) WithAccounts(a AccountLister) *Items {
	s.accounts = a
	return s
}

// List returns every item, in ID order, with its history.
func (s *Items) List(ctx context.Context) ([]attention.Item, error) {
	items, err := s.store.Items(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("loading attention items: %w", err)
	}
	return items, nil
}

// Standing returns the items of kind that are open or acknowledged, in ID
// order, with their history.
func (s *Items) Standing(ctx context.Context, kind attention.Kind) ([]attention.Item, error) {
	items, err := s.store.Items(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("attention items of %s: loading: %w", kind, err)
	}
	return slices.DeleteFunc(items, func(it attention.Item) bool { return it.State() == attention.StateResolved }), nil
}

// ErrUndecided reports a check that can't say now what holds, since what it asks
// isn't running or hasn't looked yet. That is no failure, and what was found before
// still stands.
var ErrUndecided = errors.New("the check can't say now what holds")

// Sweep runs every check and reconciles its kind's items with what it
// found (attention.Reconcile), each kind in its own database transaction.
// A failing check doesn't stop the others; the errors are joined. One that
// can't say now what holds (ErrUndecided) leaves its items as they are. An item
// that changed after its check started, such as one the owner's cash
// checkpoint raised meanwhile, is left for the next sweep: what the check
// found may be older than the change. Last, the items of deleted accounts end
// (WithAccounts), whatever raised them.
func (s *Items) Sweep(ctx context.Context) error {
	var errs []error
	for _, c := range s.checks {
		// Read before the check, so any later change to an item shows.
		seen, err := s.store.Items(ctx, c.Kind)
		if err != nil {
			errs = append(errs, fmt.Errorf("attention items of %s: loading: %w", c.Kind, err))
			continue
		}
		conds, err := c.find(ctx, seen)
		if errors.Is(err, ErrUndecided) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("checking %s: %w", c.Kind, err))
			continue
		}
		if err := s.reconcile(ctx, c.Kind, seen, conds); err != nil {
			errs = append(errs, err)
		}
	}
	if err := s.endGone(ctx); err != nil {
		errs = append(errs, fmt.Errorf("attention items of deleted accounts: %w", err))
	}
	return errors.Join(errs...)
}

// Raise records that a check found cond now: it raises the condition's
// item, opens it again or records its new detail (attention.Observe). It
// is the port for a check that reports one condition at a time, such as
// one the jurisdiction pack finds while it estimates a tax.
func (s *Items) Raise(ctx context.Context, cond attention.Condition) error {
	return s.observe(ctx, &cond, true)
}

// Clear records that a check no longer finds the condition of kind and
// subject: its open or acknowledged item is resolved.
func (s *Items) Clear(ctx context.Context, kind attention.Kind, subject string) error {
	return s.observe(ctx, &attention.Condition{Kind: kind, Subject: subject}, false)
}

// Acknowledge records, for the owner, that the owner has seen the open
// item id (attention.Acknowledge), and returns the item. An unknown item
// fails with ErrUnknownItem, a resolved one with
// attention.ErrInvalidTransition.
func (s *Items) Acknowledge(ctx context.Context, origin, sessionToken string, id int64) (attention.Item, error) {
	return s.ownerAction(ctx, origin, sessionToken, id, auditAcknowledged, attention.Acknowledge)
}

// Resolve records, for the owner, that the owner resolved item id
// (attention.Resolve), and returns the item. An unknown item fails with
// ErrUnknownItem; an item of a kind that resolves only when its check
// clears with attention.ErrNotOwnerResolvable.
func (s *Items) Resolve(ctx context.Context, origin, sessionToken string, id int64) (attention.Item, error) {
	return s.ownerAction(ctx, origin, sessionToken, id, auditResolved, attention.Resolve)
}

// endGone resolves the items of the accounts deleted since they were raised
// (attention.EndGone). The items are read first, so one raised for an account
// created in between is not taken for a deleted account's.
func (s *Items) endGone(ctx context.Context) error {
	if s.accounts == nil {
		return nil
	}
	seen, err := s.store.Items(ctx, "")
	if err != nil {
		return fmt.Errorf("loading the items: %w", err)
	}
	accounts, err := s.accounts.Accounts(ctx)
	if err != nil {
		return fmt.Errorf("loading the accounts: %w", err)
	}
	stored := make([]string, 0, len(accounts))
	for i := range accounts {
		stored = append(stored, string(accounts[i].ID))
	}
	gone := attention.GoneAccounts(seen, stored)
	if len(gone) == 0 {
		return nil
	}
	err = s.store.InTx(ctx, func(tx Store) error {
		if lockErr := tx.Lock(ctx); lockErr != nil {
			return fmt.Errorf("locking: %w", lockErr)
		}
		items, loadErr := tx.Items(ctx, "")
		if loadErr != nil {
			return fmt.Errorf("loading: %w", loadErr)
		}
		return appendAll(ctx, tx, attention.EndGone(items, gone, s.now().UTC()))
	})
	if err != nil {
		return fmt.Errorf("ending them: %w", err)
	}
	return nil
}

// ownerAction checks the owner, then applies action to item id in one
// transaction, entered in the audit log as audit, and returns the item as it
// stands after it. A number no item can have, which only an unknown item
// answers, enters nothing.
func (s *Items) ownerAction(ctx context.Context, origin, sessionToken string, id int64, audit string,
	action func(*attention.Item, time.Time) (attention.Change, bool, error),
) (attention.Item, error) {
	if err := s.owners.CheckOwner(ctx, origin, sessionToken); err != nil {
		return attention.Item{}, fmt.Errorf("attention item %d: %w", id, err)
	}
	var out attention.Item
	apply := func(ctx context.Context) error {
		var err error
		out, err = s.decide(ctx, id, func(ctx context.Context, it *attention.Item) error {
			return s.maySettle(ctx, origin, sessionToken, it)
		}, action)
		return err
	}
	var err error
	if id > 0 {
		err = audited(ctx, s.audit, origin, sessionToken, audit, []string{"attention_item:" + strconv.FormatInt(id, 10)}, apply)
	} else {
		err = apply(ctx)
	}
	if err != nil {
		return attention.Item{}, fmt.Errorf("attention item %d: %w", id, err)
	}
	return out, nil
}

// maySettle checks that the owner session of sessionToken may acknowledge or
// resolve it. A new passkey's notice is not for that passkey to settle: whoever
// added it would hide it, and an acknowledged notice is out of the owner's sight
// as much as a resolved one (D-183).
func (s *Items) maySettle(ctx context.Context, origin, sessionToken string, it *attention.Item) error {
	if it.Kind != attention.KindPasskeyAdded {
		return nil
	}
	if s.keys == nil {
		return ErrNewPasskeysNotice
	}
	ok, err := s.keys.MayDismissNewPasskey(ctx, origin, sessionToken, it.Subject)
	if err != nil {
		return fmt.Errorf("who may settle a new passkey's notice: %w", err)
	}
	if !ok {
		return ErrNewPasskeysNotice
	}
	return nil
}

// decide applies action to item id in one transaction, once may allows it, and
// returns the item as it stands after it. An unknown item fails with
// ErrUnknownItem.
func (s *Items) decide(ctx context.Context, id int64, may func(context.Context, *attention.Item) error, action func(*attention.Item, time.Time) (attention.Change, bool, error)) (attention.Item, error) {
	var out attention.Item
	err := s.store.InTx(ctx, func(tx Store) error {
		if err := tx.Lock(ctx); err != nil {
			return fmt.Errorf("locking: %w", err)
		}
		it, found, err := tx.Item(ctx, id)
		switch {
		case err != nil:
			return fmt.Errorf("loading: %w", err)
		case !found:
			return ErrUnknownItem
		}
		if mayErr := may(ctx, &it); mayErr != nil {
			return mayErr
		}
		ch, ok, err := action(&it, s.now().UTC())
		if err != nil {
			return err
		}
		if ok {
			step := attention.Step{Kind: it.Kind, Subject: it.Subject, ItemID: it.ID, Change: ch}
			if err := appendAll(ctx, tx, []attention.Step{step}); err != nil {
				return err
			}
			it.Changes = append(it.Changes, ch)
		}
		out = it
		return nil
	})
	if err != nil {
		return attention.Item{}, fmt.Errorf("deciding: %w", err)
	}
	return out, nil
}

// reconcile brings kind's items in line with conds in one transaction,
// except the items that changed since seen, kind's items as they stood
// before the check that found conds started (attention.StepsAfter).
func (s *Items) reconcile(ctx context.Context, kind attention.Kind, seen []attention.Item, conds []attention.Condition) error {
	err := s.store.InTx(ctx, func(tx Store) error {
		if err := tx.Lock(ctx); err != nil {
			return fmt.Errorf("locking: %w", err)
		}
		items, err := tx.Items(ctx, kind)
		if err != nil {
			return fmt.Errorf("loading: %w", err)
		}
		steps, err := attention.Reconcile(kind, items, conds, s.now().UTC())
		if err != nil {
			return fmt.Errorf("reconciling: %w", err)
		}
		return appendAll(ctx, tx, attention.StepsAfter(seen, steps))
	})
	if err != nil {
		return fmt.Errorf("attention items of %s: %w", kind, err)
	}
	return nil
}

// observe applies one finding to its item in one transaction.
func (s *Items) observe(ctx context.Context, cond *attention.Condition, present bool) error {
	if err := cond.Validate(); err != nil {
		return fmt.Errorf("attention item: %w", err)
	}
	err := s.store.InTx(ctx, func(tx Store) error {
		if err := tx.Lock(ctx); err != nil {
			return fmt.Errorf("locking: %w", err)
		}
		items, err := tx.Items(ctx, cond.Kind)
		if err != nil {
			return fmt.Errorf("loading: %w", err)
		}
		var it *attention.Item
		for i := range items {
			if items[i].Subject == cond.Subject {
				it = &items[i]
			}
		}
		ch, ok := attention.Observe(it, cond, present, s.now().UTC())
		if !ok {
			return nil
		}
		step := attention.Step{Kind: cond.Kind, Subject: cond.Subject, Change: ch}
		if it != nil {
			step.ItemID = it.ID
		}
		return appendAll(ctx, tx, []attention.Step{step})
	})
	if err != nil {
		return fmt.Errorf("attention item %s %q: %w", cond.Kind, cond.Subject, err)
	}
	return nil
}

// appendAll appends steps on tx, in order.
func appendAll(ctx context.Context, tx Store, steps []attention.Step) error {
	for i := range steps {
		if _, err := tx.Append(ctx, &steps[i]); err != nil {
			return fmt.Errorf("storing: %w", err)
		}
	}
	return nil
}
