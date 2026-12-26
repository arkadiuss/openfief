package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// heldGrants is an app.GrantProjector that holds relationships as SpiceDB does, and can
// have something else happen before a write of one lands.
type heldGrants struct {
	mu   sync.Mutex
	held map[identity.GrantMatch]bool
	// before runs once, before the first write lands; every, before each write or removal.
	before, every func()
	// fail fails every write and removal.
	fail error
}

func (h *heldGrants) ProjectGrants(ctx context.Context, grants []identity.Grant) error {
	h.mu.Lock()
	before := h.before
	h.before = nil
	h.mu.Unlock()
	if before != nil {
		before()
	}
	if h.every != nil {
		h.every()
	}
	return h.set(ctx, grants, true)
}

func (h *heldGrants) UnprojectGrants(ctx context.Context, grants []identity.Grant) error {
	if h.every != nil {
		h.every()
	}
	return h.set(ctx, grants, false)
}

func (h *heldGrants) set(ctx context.Context, grants []identity.Grant, held bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.fail != nil {
		return h.fail
	}
	if err := refuseTwice(grants); err != nil {
		return err
	}
	for i := range grants {
		h.held[identity.GrantMatch{Holder: grants[i].Holder, Target: grants[i].Target}] = held
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("the model: %w", err)
	}
	return nil
}

// relationships returns what the model holds.
func (h *heldGrants) relationships() []identity.GrantMatch {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []identity.GrantMatch
	for m, held := range h.held {
		if held {
			out = append(out, m)
		}
	}
	return out
}

// interrupted is a store where something else happens before the first grant is saved, or
// before the first grants end.
type interrupted struct {
	*memAuthStore

	saving, ending func()
	// endErr fails the end of the grants that keep selects, or of any without it.
	endErr error
	keep   identity.GrantMatch
}

func (i *interrupted) SaveGrant(ctx context.Context, g *identity.Grant) (bool, error) {
	if before := i.saving; before != nil {
		i.saving = nil
		before()
	}
	return i.memAuthStore.SaveGrant(ctx, g)
}

func (i *interrupted) RevokeGrants(ctx context.Context, m identity.GrantMatch, at time.Time) ([]identity.Grant, error) {
	if i.endErr != nil && (i.keep == identity.GrantMatch{} || i.keep == m) {
		return nil, i.endErr
	}
	if before := i.ending; before != nil {
		i.ending = nil
		before()
	}
	return i.memAuthStore.RevokeGrants(ctx, m, at)
}

// race is the grant use cases of two replicas over the fixture's store, sharing one model
// and no lock; first is the store as the first one sees it.
type race struct {
	one, two *app.Grants
	model    *heldGrants
	first    *interrupted
}

func (f *grantFixture) racing() race {
	first := &interrupted{memAuthStore: f.store}
	model := &heldGrants{held: map[identity.GrantMatch]bool{}}
	replica := func(store app.GrantStore) *app.Grants {
		return app.NewGrants(store, f.tokens, f.dir, model, f.clock.now).WithPeople(f.store)
	}
	return race{replica(first), replica(f.store), model, first}
}

// TestAGrantEndedWhileItIsMadeLeavesNothing checks that a grant whose write to the
// authorization model is slow leaves no relationship when it ends before that lands, in
// whichever way it ends, in another replica, and also once the caller has gone.
func TestAGrantEndedWhileItIsMadeLeavesNothing(t *testing.T) {
	t.Parallel()
	core := testSystem()
	for name, tt := range map[string]struct {
		holder func(*testing.T, *grantFixture) identity.GrantHolder
		target identity.GrantTarget
		end    func(ctx context.Context, f *grantFixture, g *app.Grants, h identity.GrantHolder) error
		// gone is whether the one who makes the grant left meanwhile.
		gone bool
	}{
		"revoked": {end: func(ctx context.Context, _ *grantFixture, g *app.Grants, h identity.GrantHolder) error {
			return g.Revoke(ctx, core, h, account(accountMain))
		}},
		"revoked, the caller gone": {gone: true, end: func(ctx context.Context, _ *grantFixture, g *app.Grants, h identity.GrantHolder) error {
			return g.Revoke(ctx, core, h, account(accountMain))
		}},
		"its token revoked": {end: func(ctx context.Context, _ *grantFixture, g *app.Grants, h identity.GrantHolder) error {
			return g.RevokeToken(ctx, core, identity.ScriptTokenID(h.ID))
		}},
		"its plugin removed": {
			holder: func(*testing.T, *grantFixture) identity.GrantHolder { return plugin(pluginGhost) },
			end: func(ctx context.Context, f *grantFixture, g *app.Grants, h identity.GrantHolder) error {
				f.dir.remove(h.ID)
				_, err := g.RevokeHolder(ctx, core, h)
				return err //nolint:wrapcheck // the test wants the error itself
			},
		},
		"its account deleted": {end: func(ctx context.Context, f *grantFixture, g *app.Grants, _ identity.GrantHolder) error {
			f.dir.remove(accountMain)
			_, err := g.RevokeTarget(ctx, core, account(accountMain))
			return err //nolint:wrapcheck // the test wants the error itself
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			r := f.racing()
			one, two, model := r.one, r.two, r.model
			holder := f.token(t)
			if tt.holder != nil {
				holder = tt.holder(t, f)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var endErr error
			model.before = func() {
				endErr = tt.end(t.Context(), f, two, holder)
				if tt.gone {
					cancel()
				}
			}
			_, err := one.Create(ctx, core, holder, account(accountMain))
			must(t, "Create", err)
			must(t, "ending the grant", endErr)
			if inForce, listErr := one.InForce(t.Context()); listErr != nil || len(inForce) != 0 {
				t.Errorf("grants in force = %v, %v; want none", inForce, listErr)
			}
			if got := model.relationships(); len(got) != 0 {
				t.Errorf("the model holds %v, want nothing", got)
			}
		})
	}
}

// TestAGrantWrittenWhileItIsRevokedLeavesNothing checks the other order: the write of the
// grant lands between the revocation's removal and the end of the row.
func TestAGrantWrittenWhileItIsRevokedLeavesNothing(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	one, two, model, first := r.one, r.two, r.model, r.first
	holder, core := f.token(t), testSystem()
	_, err := one.Create(t.Context(), core, holder, account(accountMain))
	must(t, "Create", err)
	first.ending = func() {
		_, againErr := two.Create(t.Context(), core, holder, account(accountMain))
		must(t, "Create in the other replica", againErr)
	}
	must(t, "Revoke", one.Revoke(t.Context(), core, holder, account(accountMain)))
	if got := model.relationships(); len(got) != 0 {
		t.Errorf("the model holds %v, want nothing", got)
	}
}

// TestAGrantGivenAgainWhileItEndsIsKept checks that the revocation of a grant doesn't take
// away one that was given again since.
func TestAGrantGivenAgainWhileItEndsIsKept(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	one, two, model := r.one, r.two, r.model
	holder, core := f.token(t), testSystem()
	model.before = func() {
		must(t, "Revoke", two.Revoke(t.Context(), core, holder, account(accountMain)))
		_, err := two.Create(t.Context(), core, holder, account(accountMain))
		must(t, "Create again", err)
	}
	_, err := one.Create(t.Context(), core, holder, account(accountMain))
	must(t, "Create", err)
	if got := model.relationships(); len(got) != 1 {
		t.Errorf("the model holds %v, want the grant in force", got)
	}
}

// TestNoGrantOfWhatIsGone checks that a grant stored while its holder or target goes, too
// late for the deletion to find it, ends at once: another of that name gets nothing.
func TestNoGrantOfWhatIsGone(t *testing.T) {
	t.Parallel()
	for _, gone := range []string{pluginGhost, accountMain} {
		t.Run(gone, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			r := f.racing()
			one, model, first := r.one, r.model, r.first
			first.saving = func() { f.dir.remove(gone) }
			_, err := one.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain))
			if !errors.Is(err, app.ErrNotFound) {
				t.Errorf("Create = %v, want ErrNotFound", err)
			}
			if inForce, listErr := one.InForce(t.Context()); listErr != nil || len(inForce) != 0 {
				t.Errorf("grants in force = %v, %v; want none", inForce, listErr)
			}
			if got := model.relationships(); len(got) != 0 {
				t.Errorf("the model holds %v, want nothing", got)
			}
		})
	}
}

// TestANewTokensGrantEndedWhileItIsMade checks a token that is revoked before its first
// grants reached the model.
func TestANewTokensGrantEndedWhileItIsMade(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	one, two, model := r.one, r.two, r.model
	model.before = func() {
		toks, err := f.tokens.List(t.Context())
		must(t, "List", err)
		must(t, "RevokeToken", two.RevokeToken(t.Context(), testSystem(), toks[0].ID))
	}
	_, _, err := one.IssueToken(t.Context(), testSystem(), "nightly", time.Hour, true)
	must(t, "IssueToken", err)
	if got := model.relationships(); len(got) != 0 {
		t.Errorf("the model holds %v, want nothing", got)
	}
}

// TestARevokedViewersGrantWrittenLateGoes checks that a grant of a viewer that lands in the
// model while they are revoked is removed again.
func TestARevokedViewersGrantWrittenLateGoes(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	_, owner := f.enroll(t)
	viewer := identity.Person{ID: "00000000000000cc", Kind: identity.PersonViewer, Name: "A viewer", Handle: make([]byte, 32), CreatedAt: f.clock.now()}
	must(t, "SavePerson", f.store.SavePerson(t.Context(), &viewer))
	g := f.created(t, &owner, viewer.GrantHolder(), account(accountMain))
	f.store.beforeCommit = func() {
		f.store.beforeCommit = nil
		must(t, "the late write", f.model.ProjectGrants(t.Context(), []identity.Grant{g}))
	}
	_, err := f.auth.RevokePerson(t.Context(), local, owner.Token, viewer.ID)
	must(t, "RevokePerson", err)
	if got := f.model.lines(); !strings.HasPrefix(got[len(got)-1], "unproject person:"+viewer.ID) {
		t.Errorf("told the model %v, want the grant removed last", got)
	}
}

// TestNoNewHolderGetsASleeveThatIsGone checks a sleeve deleted while a new token, or a new
// viewer who follows their invitation, is stored with a grant of it: the token isn't
// given out, the viewer has no grant, and a sleeve made later of that name none either.
func TestNoNewHolderGetsASleeveThatIsGone(t *testing.T) {
	t.Parallel()
	none := func(t *testing.T, f *grantFixture) {
		t.Helper()
		if inForce := mustInForce(t, f); len(inForce) != 0 {
			t.Errorf("grants in force = %v, want none", inForce)
		}
		if got := f.model.lines(); slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "project ") }) {
			t.Errorf("told the model %v, want no grant written", got)
		}
	}
	t.Run("a token", func(t *testing.T) {
		t.Parallel()
		f := newGrantFixture(t, demoConfig{})
		f.store.beforeCommit = func() { f.dir.remove(sleeveCore) }
		_, secret, err := f.grants.IssueTokenWith(t.Context(), testSystem(), &app.NewToken{Name: "nightly", TTL: time.Hour, Targets: []identity.GrantTarget{sleeve(sleeveCore)}})
		if !errors.Is(err, app.ErrTokenRevoked) || !errors.Is(err, app.ErrNotFound) || secret != "" {
			t.Errorf("IssueTokenWith = %v, want ErrTokenRevoked for ErrNotFound and no secret", err)
		}
		none(t, f)
	})
	t.Run("a viewer", func(t *testing.T) {
		t.Parallel()
		f := newGrantFixture(t, demoConfig{})
		_, owner := f.enroll(t)
		link := app.RegistrationGrant{EnrollmentCode: f.invite(t, &owner, "Alice", sleeve(sleeveCore))}
		f.store.beforeCommit = func() { f.dir.remove(sleeveCore) }
		_, r, err := f.register(t, local, link)
		must(t, "registering", err)
		must(t, "passing the grants on", r.NotProjected)
		none(t, f)
	})
}

// TestAGrantThatKeepsChangingIsReported checks that settling gives up with an error when
// the grant ends and comes back at every write.
func TestAGrantThatKeepsChangingIsReported(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	one, model := r.one, r.model
	holder, core := f.token(t), testSystem()
	flip := func() {
		m := identity.GrantMatch{Holder: holder, Target: account(accountMain)}
		ended, err := f.store.RevokeGrants(t.Context(), m, f.clock.now())
		must(t, "RevokeGrants", err)
		if len(ended) == 0 {
			g, err := identity.NewGrant(holder, account(accountMain), f.clock.now())
			must(t, "NewGrant", err)
			_, err = f.store.SaveGrant(t.Context(), &g)
			must(t, "SaveGrant", err)
		}
	}
	model.every = flip
	_, err := one.Create(t.Context(), core, holder, account(accountMain))
	if !errors.Is(err, app.ErrGrantNotProjected) {
		t.Errorf("Create = %v, want ErrGrantNotProjected", err)
	}
}

// TestAGrantThatEndedTwice checks that a grant which ended, was given again and ended
// again can be revoked once more, alone and as part of a change, and that one given while
// that goes on is kept: the history names it twice, and the model is told once.
func TestAGrantThatEndedTwice(t *testing.T) {
	t.Parallel()
	endedTwice := func(t *testing.T) race {
		t.Helper()
		r := newGrantFixture(t, demoConfig{}).racing()
		for range 2 {
			_, err := r.one.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain))
			must(t, "Create", err)
			must(t, "Revoke", r.one.Revoke(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)))
		}
		return r
	}
	t.Run("revoked again", func(t *testing.T) {
		t.Parallel()
		r := endedTwice(t)
		must(t, "Revoke", r.one.Revoke(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)))
		if got := r.model.relationships(); len(got) != 0 {
			t.Errorf("the model holds %v, want nothing", got)
		}
	})
	t.Run("removed in a change that adds another", func(t *testing.T) {
		t.Parallel()
		r := endedTwice(t)
		got, err := r.one.UpdateGrants(t.Context(), testSystem(), plugin(pluginGhost), []identity.GrantTarget{sleeve(sleeveCore)}, []identity.GrantTarget{account(accountMain)})
		must(t, "UpdateGrants", err)
		if len(got) != 1 || got[0].Target != sleeve(sleeveCore) {
			t.Errorf("UpdateGrants = %v, want the sleeve's grant alone", got)
		}
	})
	t.Run("given while it is revoked again", func(t *testing.T) {
		t.Parallel()
		r := endedTwice(t)
		given := false
		r.model.every = func() {
			if given {
				return
			}
			given = true
			_, err := r.two.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain))
			must(t, "Create", err)
		}
		must(t, "Revoke", r.one.Revoke(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)))
		if got := r.model.relationships(); len(got) != 1 {
			t.Errorf("the model holds %v, want the grant given meanwhile", got)
		}
	})
}

// grantBeforeCommit has f's store give holder a grant, and the model its relationship, just
// before the outermost change commits, which holds nested others inside it: as a Create in another process that still sees the
// holder active, since what revokes them isn't committed yet.
func (f *grantFixture) grantBeforeCommit(t *testing.T, model app.GrantProjector, holder identity.GrantHolder, nested int) {
	t.Helper()
	f.store.beforeCommit = func() {
		nested--
		if nested >= 0 {
			return
		}
		f.store.beforeCommit = nil
		g, err := identity.NewGrant(holder, account(accountMain), f.clock.now())
		must(t, "NewGrant", err)
		_, err = f.store.SaveGrant(t.Context(), &g)
		must(t, "SaveGrant", err)
		must(t, "ProjectGrants", model.ProjectGrants(t.Context(), []identity.Grant{g}))
	}
}

// TestARevocationEndsWhatWasGivenWhileItWasOpen checks a token and a viewer revoked while
// another process, which doesn't see that yet, gives them a grant: it ends too.
func TestARevocationEndsWhatWasGivenWhileItWasOpen(t *testing.T) {
	t.Parallel()
	t.Run("a token", func(t *testing.T) {
		t.Parallel()
		f := newGrantFixture(t, demoConfig{})
		r, holder := f.racing(), f.token(t)
		f.grantBeforeCommit(t, r.model, holder, 1)
		must(t, "RevokeToken", r.one.RevokeToken(t.Context(), testSystem(), identity.ScriptTokenID(holder.ID)))
		if inForce := mustInForce(t, f); len(inForce) != 0 || len(r.model.relationships()) != 0 {
			t.Errorf("in force %v, the model holds %v; want neither", inForce, r.model.relationships())
		}
	})
	t.Run("a viewer", func(t *testing.T) {
		t.Parallel()
		f := newGrantFixture(t, demoConfig{})
		_, owner := f.enroll(t)
		viewer := f.viewer(t)
		f.grantBeforeCommit(t, f.model, viewer.GrantHolder(), 0)
		out, err := f.auth.RevokePerson(t.Context(), local, owner.Token, viewer.ID)
		must(t, "RevokePerson", err)
		got := f.model.lines()
		if inForce := mustInForce(t, f); len(inForce) != 0 || out.Grants != 1 || !strings.HasPrefix(got[len(got)-1], "unproject person:"+viewer.ID) {
			t.Errorf("in force %v, %d ended, told the model %v; want the one grant ended and removed", inForce, out.Grants, got)
		}
	})
}

// viewer stores an active viewer.
func (f *grantFixture) viewer(t *testing.T) identity.Person {
	t.Helper()
	p := identity.Person{ID: "00000000000000cc", Kind: identity.PersonViewer, Name: "A viewer", Handle: make([]byte, 32), CreatedAt: f.clock.now()}
	must(t, "SavePerson", f.store.SavePerson(t.Context(), &p))
	return p
}

// TestTheSweepEndsARevokedViewersGrants checks what a core that stopped between a viewer's
// revocation and the end of a late grant left: the next start ends it, and leaves an
// active viewer's.
func TestTheSweepEndsARevokedViewersGrants(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r, viewer := f.racing(), f.viewer(t)
	_, err := r.one.Create(t.Context(), testSystem(), viewer.GrantHolder(), account(accountMain))
	must(t, "Create", err)
	if n, sweepErr := r.one.Sweep(t.Context(), testSystem()); n != 0 || sweepErr != nil {
		t.Fatalf("Sweep ended %d grants of an active viewer, %v", n, sweepErr)
	}
	_, _, err = f.store.RevokePerson(t.Context(), viewer.ID, f.clock.now())
	must(t, "RevokePerson", err)
	if n, sweepErr := r.one.Sweep(t.Context(), testSystem()); n != 1 || sweepErr != nil || len(r.model.relationships()) != 0 {
		t.Errorf("Sweep ended %d grants, %v, and the model holds %v; want the one ended", n, sweepErr, r.model.relationships())
	}
}

// TestACallerWhoLeavesStillGetsTheChecks checks that a grant whose target is deleted while
// it is stored ends although the caller has gone by then.
func TestACallerWhoLeavesStillGetsTheChecks(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	ctx, leave := context.WithCancel(t.Context())
	r.first.saving = func() {
		f.dir.remove(accountMain)
		leave()
	}
	if _, err := r.one.Create(ctx, testSystem(), plugin(pluginGhost), account(accountMain)); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Create = %v, want ErrNotFound", err)
	}
	if inForce := mustInForce(t, f); len(inForce) != 0 || len(r.model.relationships()) != 0 {
		t.Errorf("in force %v, the model holds %v; want neither", inForce, r.model.relationships())
	}
}

// TestARevocationThatFailsGivesTheAccessBack checks that when the table can't end a grant,
// the model has its relationship again, and that either one failing has whoever repairs them
// told.
func TestARevocationThatFailsGivesTheAccessBack(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	_, err := r.one.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain))
	must(t, "Create", err)
	r.first.endErr = errStore
	told := 0
	r.one.WithRepair(func() { told++ })
	if err = r.one.Revoke(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)); !errors.Is(err, errStore) || told == 0 {
		t.Errorf("Revoke = %v with the repair asked for %d times, want the store's error and once", err, told)
	}
	if got := r.model.relationships(); len(got) != 1 || len(mustInForce(t, f)) != 1 {
		t.Errorf("the model holds %v, want the grant that is still in force", got)
	}
	told = 0
	f.grants.WithRepair(func() { told++ })
	f.model.failWith(errModelDown)
	if err = f.grants.Revoke(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)); !errors.Is(err, errModelDown) || told == 0 {
		t.Errorf("Revoke = %v with the repair asked for %d times, want the model's error and once", err, told)
	}
}

// TestWhatIsGoneLeavesNoGrantInTheTable checks that the grants of a deleted sleeve, of an
// uninstalled plugin and those a sweep finds end in the table although the authorization
// model doesn't answer, and that the repair is told: what gets the same name later inherits
// nothing, whether or not the model answers by then.
func TestWhatIsGoneLeavesNoGrantInTheTable(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(context.Context, *app.Grants) (int, error){
		"the sleeve deleted": func(ctx context.Context, g *app.Grants) (int, error) {
			return g.RevokeTarget(ctx, testSystem(), sleeve(sleeveCore))
		},
		"the plugin uninstalled": func(ctx context.Context, g *app.Grants) (int, error) {
			return g.RevokeHolder(ctx, testSystem(), plugin(pluginGhost))
		},
		"swept": func(ctx context.Context, g *app.Grants) (int, error) { return g.Sweep(ctx, testSystem()) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			_, owner := f.enroll(t)
			f.created(t, &owner, plugin(pluginGhost), sleeve(sleeveCore))
			f.dir.remove(sleeveCore)
			if name == "the plugin uninstalled" {
				f.dir.remove(pluginGhost)
			}
			told := 0
			f.grants.WithRepair(func() { told++ })
			f.model.failWith(errModelDown)
			if n, err := end(t.Context(), f.grants); n != 1 || !errors.Is(err, app.ErrGrantNotProjected) || told == 0 {
				t.Errorf("ended %d, %v, with the repair told %d times; want 1, ErrGrantNotProjected and told", n, err, told)
			}
			if left := mustInForce(t, f); len(left) != 0 {
				t.Errorf("grants in force = %v, want none for the next of that name", left)
			}
		})
	}
}

// TestASweepGoesOnPastAGrantItCannotEnd checks that one grant the table can't end keeps no
// other, and that the sweep then reports the table's failure and not ErrGrantNotProjected,
// which would say that none was left.
func TestASweepGoesOnPastAGrantItCannotEnd(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	for _, target := range []identity.GrantTarget{account(accountMain), account(accountOther)} {
		_, err := r.one.Create(t.Context(), testSystem(), plugin(pluginUI), target)
		must(t, "Create", err)
	}
	f.dir.remove(accountMain)
	f.dir.remove(accountOther)
	r.first.endErr, r.first.keep = errStore, identity.GrantMatch{Target: account(accountMain)}
	r.model.fail = errModelDown
	n, err := r.one.Sweep(t.Context(), testSystem())
	if n != 1 || !errors.Is(err, errStore) || errors.Is(err, app.ErrGrantNotProjected) {
		t.Errorf("Sweep = %d, %v; want the second ended and the table's error alone", n, err)
	}
	if left := mustInForce(t, f); len(left) != 1 || left[0].Target != account(accountMain) {
		t.Errorf("grants in force = %v, want the one that couldn't be ended", left)
	}
	r.first.endErr, r.model.fail = nil, nil
	if n, err = r.one.Sweep(t.Context(), testSystem()); n != 1 || err != nil {
		t.Errorf("the next Sweep = %d, %v; want the other ended", n, err)
	}
}

// TestASweepAsksAgainBeforeItEnds checks that a sleeve made again and granted while a sweep
// ends other grants keeps the new one.
func TestASweepAsksAgainBeforeItEnds(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	for _, target := range []identity.GrantTarget{account(accountMain), sleeve(sleeveCore)} {
		_, err := r.one.Create(t.Context(), testSystem(), plugin(pluginUI), target)
		must(t, "Create", err)
	}
	f.dir.remove(accountMain)
	f.dir.remove(sleeveCore)
	r.first.ending = func() { // the sweep ends the account's grant
		_, err := r.two.RevokeTarget(t.Context(), testSystem(), sleeve(sleeveCore))
		must(t, "RevokeTarget", err)
		f.dir.addSleeve(sleeveCore)
		_, err = r.two.Create(t.Context(), testSystem(), plugin(pluginUI), sleeve(sleeveCore))
		must(t, "Create", err)
	}
	if n, err := r.one.Sweep(t.Context(), testSystem()); n != 1 || err != nil {
		t.Errorf("Sweep = %d, %v; want the account's grant ended", n, err)
	}
	if left := mustInForce(t, f); len(left) != 1 || left[0].Target != sleeve(sleeveCore) || len(r.model.relationships()) != 1 {
		t.Errorf("grants in force = %v and the model holds %v; want the new sleeve's", left, r.model.relationships())
	}
}
