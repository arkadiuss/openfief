//go:build spicedb

package spicedb_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
)

// shelf keeps the fiefs of sightFiefs for their pages, and says that every session is a reader's:
// a demo's visitor's for "demo", and otherwise the viewer's.
type shelf struct{}

func (shelf) CheckOwner(context.Context, string, string) error { return fiefview.ErrNotOwner }

func (shelf) Reader(_ context.Context, _, token string) (identity.Caller, error) {
	if token == "demo" {
		return identity.Caller{Holder: identity.HolderDemoSession, ID: "d"}, nil
	}
	return identity.Caller{Holder: identity.HolderViewer, ID: "00000000000000cc"}, nil
}

func (shelf) IDs(_ context.Context, after string, limit int) ([]string, error) {
	var out []string
	for _, l := range sightFiefs() {
		if l.ID > after && len(out) < limit {
			out = append(out, l.ID)
		}
	}
	return out, nil
}

func (s shelf) These(ctx context.Context, ids []string) ([]views.Fief, error) {
	out := make([]views.Fief, 0, len(ids))
	for _, id := range ids {
		f, err := s.Fief(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func (shelf) Fief(_ context.Context, id string) (views.Fief, error) {
	for _, l := range sightFiefs() {
		if l.ID == id {
			all := make([]views.FiefThesisVersion, 0, l.Version)
			for v := range l.Version {
				all = append(all, views.FiefThesisVersion{Version: v + 1, Statement: "Demand lasts."})
			}
			return views.Fief{ID: id, State: "active", Thesis: views.NewFiefThesis(l.Thesis, all, l.Version)}, nil
		}
	}
	return views.Fief{}, fiefview.ErrUnknownFief
}

func (shelf) Any(context.Context) (bool, error) { return true, nil }

func (s shelf) List(ctx context.Context, after string, limit int) ([]views.Fief, error) {
	ids, err := s.IDs(ctx, after, limit)
	if err != nil {
		return nil, err
	}
	return s.These(ctx, ids)
}

func (shelf) FirstApproval(context.Context, string) (time.Time, error) { return contractAt(), nil }

func (shelf) History(context.Context, string, *views.FiefHistoryCursor, int) ([]fiefview.Entry, error) {
	return nil, nil
}

func (shelf) Orders(context.Context, string, bool, string, int) ([]views.FiefOrder, error) {
	return nil, nil
}

func (shelf) OrderOf(context.Context, string, string) (string, error) {
	return "", views.ErrInvalidCursor
}

func (shelf) Waiting(context.Context, string) (views.FiefWaiting, error) {
	return views.FiefWaiting{}, nil
}

// TestContractAReadersPages asks the real SpiceDB for what a reader's pages have (D-297): the fiefs on
// the accounts they may view, the theses of those with the grant alone, and nothing of the fief on no
// account, whose three calls answer as for one there isn't. A grant that ends is gone from the next
// call on.
func TestContractAReadersPages(t *testing.T) {
	t.Parallel()
	c := newContract(t)
	account := []identity.Grant{viewerGrant(identity.GrantHolderPerson, "00000000000000cc", accountTarget("brokerage"))}
	c.reconcile(spicedb.Desired{Accounts: sightAccounts(), DemoSessions: true, Grants: account})
	c.reconcileFiefs(sightFiefs())
	v := fiefview.New(shelf{}, shelf{}, shelf{}).WithReaders(shelf{}, c.authz)
	c.wantPages(v, "viewer", []string{"f1", "f4"}, nil)
	c.wantPages(v, "demo", []string{"f1", "f2", "f4", "f5"}, nil)
	c.reconcileTheses(
		viewerGrant(identity.GrantHolderPerson, "00000000000000cc", accountTarget("brokerage")),
		identity.Grant{Holder: identity.DemoSessions(), Target: accountTarget("bonds"), CreatedAt: contractAt()},
	)
	c.wantPages(v, "viewer", []string{"f1", "f4"}, []string{"f1", "f4"})
	c.wantPages(v, "demo", []string{"f1", "f2", "f4", "f5"}, []string{"f2", "f5"})
	c.reconcileTheses()
	c.wantPages(v, "viewer", []string{"f1", "f4"}, nil)
	c.reconcile(spicedb.Desired{Accounts: sightAccounts()})
	c.wantPages(v, "viewer", nil, nil)
}

// wantPages checks which fiefs the session token reads, by the list and by each fief's own calls, and
// of which it reads the thesis.
func (c *contract) wantPages(v *fiefview.Views, token string, fiefs, theses []string) {
	c.t.Helper()
	by, ctx := fiefview.Caller{SessionToken: token}, c.t.Context()
	listed, next, err := v.List(ctx, by, fiefview.Page{})
	if err != nil || next != "" {
		c.t.Fatalf("%s: List = %q, %v", token, next, err)
	}
	got := make([]string, 0, len(listed))
	for i := range listed {
		got = append(got, listed[i].ID)
		if has := !listed[i].ThesisWithheld; has != slices.Contains(theses, listed[i].ID) {
			c.t.Errorf("%s: the list has the thesis of %s = %v", token, listed[i].ID, has)
		}
	}
	if !slices.Equal(got, fiefs) {
		c.t.Errorf("%s: the list has %v, want %v", token, got, fiefs)
	}
	c.wantEachPage(v, token, fiefs, theses)
}

// wantEachPage checks each fief's own calls for wantPages.
func (c *contract) wantEachPage(v *fiefview.Views, token string, fiefs, theses []string) {
	c.t.Helper()
	by, ctx := fiefview.Caller{SessionToken: token}, c.t.Context()
	for _, l := range append(sightFiefs(), identity.FiefLinks{ID: "none"}) {
		f, err := v.Fief(ctx, by, l.ID)
		_, _, ordersErr := v.Orders(ctx, by, l.ID, false, fiefview.Page{})
		_, _, historyErr := v.History(ctx, by, l.ID, fiefview.Page{})
		for _, err := range []error{err, ordersErr, historyErr} {
			if seen := slices.Contains(fiefs, l.ID); (seen && err != nil) || (!seen && !errors.Is(err, fiefview.ErrUnknownFief)) {
				c.t.Errorf("%s: %s = %v, seen %v", token, l.ID, err, seen)
			}
		}
		if has := f.Thesis.Text.Statement != ""; has != slices.Contains(theses, l.ID) {
			c.t.Errorf("%s: %s has its thesis = %v", token, l.ID, has)
		}
	}
}
