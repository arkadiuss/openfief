package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// holds checks which installs hold a grant in force, by their UIDs in the order given.
func holds(t *testing.T, step string, g *app.Grants, uids ...string) {
	t.Helper()
	got, err := g.InForce(t.Context())
	must(t, "InForce", err)
	of := make([]string, len(got))
	for i := range got {
		of[i] = got[i].HolderUID
	}
	if !slices.Equal(of, uids) {
		t.Errorf("%s: the grants in force are of the installs %q, want %q", step, of, uids)
	}
}

// giveGhost grants the plugin ghostfolio the account id.
func giveGhost(t *testing.T, g *app.Grants, id string) {
	t.Helper()
	_, err := g.Create(t.Context(), testSystem(), plugin(pluginGhost), account(id))
	must(t, "Create", err)
}

// sweptNothing checks that a sweep ends no grant.
func sweptNothing(t *testing.T, step string, g *app.Grants) {
	t.Helper()
	if n, err := g.Sweep(t.Context(), testSystem()); n != 0 || err != nil {
		t.Errorf("%s ended %d, %v", step, n, err)
	}
}

// TestAReinstalledPluginInheritsNoGrant checks that what an uninstalled view plugin held
// ends once another has its name, however the core hears of it, in the table and in the
// model, and that what the new one was given stays.
func TestAReinstalledPluginInheritsNoGrant(t *testing.T) {
	t.Parallel()
	core := testSystem()
	for name, hear := range map[string]func(context.Context, *app.Grants) (int, error){
		"the sweep": func(ctx context.Context, g *app.Grants) (int, error) { return g.Sweep(ctx, core) },
		"the uninstall, heard late": func(ctx context.Context, g *app.Grants) (int, error) {
			return g.RevokeHolder(ctx, core, plugin(pluginGhost))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			r := f.racing()
			giveGhost(t, r.one, accountMain)
			sweptNothing(t, "a sweep of the plugin that got it", r.one)
			f.dir.reinstallGhost("uid-new", f.clock.now())
			f.dir.unknown = true
			sweptNothing(t, "a sweep with the plugins unknown", r.one)
			f.dir.unknown = false
			if n, err := hear(t.Context(), r.one); n != 1 || err != nil || len(r.model.relationships()) != 0 {
				t.Errorf("ended %d, %v, and the model holds %v; want the old one's alone", n, err, r.model.relationships())
			}
			giveGhost(t, r.one, accountOther)
			if n, err := hear(t.Context(), r.one); n != 0 || err != nil {
				t.Errorf("then ended %d, %v; want what the new one was given kept", n, err)
			}
			holds(t, "in the end", r.one, "uid-new")
		})
	}
}

// TestTheOwnerGrantsAReinstalledPlugin checks that a grant to a plugin installed anew, made
// before any sweep, is the new one's, and that the rest of the old one's ends with it.
func TestTheOwnerGrantsAReinstalledPlugin(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	giveGhost(t, r.one, accountMain)
	giveGhost(t, r.one, accountOther)
	f.dir.reinstallGhost("uid-new", f.clock.now())
	got, err := r.one.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain))
	if err != nil || got.HolderUID != "uid-new" {
		t.Errorf("Create = %+v, %v; want a grant of the new install", got, err)
	}
	holds(t, "granted anew", r.one, "uid-new")
	if held := r.model.relationships(); len(held) != 1 || held[0].Target != account(accountMain) {
		t.Errorf("the model holds %v, want the new grant alone", held)
	}
}

// TestAPluginReinstalledWhileItIsGranted checks that a grant whose plugin is replaced
// before it is stored ends at once and says so.
func TestAPluginReinstalledWhileItIsGranted(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	r := f.racing()
	r.first.saving = func() { f.dir.reinstallGhost("uid-new", f.clock.now()) }
	if _, err := r.one.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)); err == nil {
		t.Error("Create succeeded for a plugin that is gone")
	}
	holds(t, "reinstalled meanwhile", r.one)
	if held := r.model.relationships(); len(held) != 0 {
		t.Errorf("the model holds %v, want nothing", held)
	}
}

// TestAGrantWithoutAnInstallIsJudgedOnce checks the grants a core made before it kept the
// install: one made well before the plugin was installed ends, and any other becomes that
// install's, also when the clocks differ by some minutes, and ends with it.
func TestAGrantWithoutAnInstallIsJudgedOnce(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		installed time.Duration // after the grant was made
		kept      bool
	}{
		"installed before the grant":              {-time.Hour, true},
		"installed, it seems, four minutes later": {4 * time.Minute, true},
		"installed six minutes later":             {6 * time.Minute, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGrantFixture(t, demoConfig{})
			r := f.racing()
			old, err := identity.NewGrant(plugin(pluginGhost), account(accountMain), f.clock.now())
			must(t, "NewGrant", err)
			_, err = f.store.SaveGrant(t.Context(), &old)
			must(t, "SaveGrant", err)
			f.dir.reinstallGhost("uid-one", f.clock.now().Add(tt.installed))
			_, err = r.one.Sweep(t.Context(), testSystem())
			must(t, "Sweep", err)
			if !tt.kept {
				holds(t, "swept", r.one)
				return
			}
			holds(t, "swept", r.one, "uid-one")
			f.dir.reinstallGhost("uid-two", f.clock.now())
			_, err = r.one.Sweep(t.Context(), testSystem())
			must(t, "Sweep", err)
			holds(t, "reinstalled", r.one)
		})
	}
}

// TestTheCutoverNamesTheInstall checks that the grants the cutover gives plugins are of the
// installs it finds.
func TestTheCutoverNamesTheInstall(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	if _, err := f.grants.Cutover(t.Context(), testSystem()); err != nil {
		t.Fatalf("Cutover: %v", err)
	}
	holds(t, "cut over", f.grants, "uid-ghost", "uid-ui")
}

// leaving is a directory whose plugin ghostfolio is uninstalled once it was found some times.
type leaving struct {
	*fakeDirectory

	found int
}

func (l *leaving) ViewPluginInstalled(ctx context.Context, instance string) (identity.PluginInstall, bool, error) {
	if instance == pluginGhost {
		if l.found == 0 {
			l.remove(instance)
		}
		l.found--
	}
	return l.fakeDirectory.ViewPluginInstalled(ctx, instance)
}

// TestNoGrantIsMadeWithoutAnInstall checks that a grant is refused, and nothing is stored,
// when its plugin is uninstalled at any moment before that, or has no UID.
func TestNoGrantIsMadeWithoutAnInstall(t *testing.T) {
	t.Parallel()
	refused := func(what string, f *grantFixture, dir app.Directory) {
		t.Helper()
		g := app.NewGrants(f.store, f.tokens, dir, nil, f.clock.now)
		if _, err := g.Create(t.Context(), testSystem(), plugin(pluginGhost), account(accountMain)); !errors.Is(err, app.ErrNotFound) {
			t.Errorf("%s: Create = %v, want ErrNotFound", what, err)
		}
		if made, err := g.List(t.Context(), identity.GrantMatch{}, false); err != nil || len(made) != 0 {
			t.Errorf("%s: the table has %v, %v; want no grant, in force or ended", what, made, err)
		}
	}
	for found := range 3 {
		f := newGrantFixture(t, demoConfig{})
		refused(fmt.Sprintf("uninstalled once found %d times", found), f, &leaving{f.dir, found})
	}
	f := newGrantFixture(t, demoConfig{})
	f.dir.reinstallGhost("", f.clock.now())
	refused("without a UID", f, f.dir)
}

// TestTheCutoverPassesOverAPluginThatWent checks that a plugin uninstalled after the cutover
// listed it gets no grant and keeps none from the others.
func TestTheCutoverPassesOverAPluginThatWent(t *testing.T) {
	t.Parallel()
	f := newGrantFixture(t, demoConfig{})
	g := app.NewGrants(f.store, f.tokens, &leaving{f.dir, 0}, nil, f.clock.now)
	if n, err := g.Cutover(t.Context(), testSystem()); n != 1 || err != nil {
		t.Errorf("Cutover = %d, %v; want the one that is there", n, err)
	}
	holds(t, "cut over", g, "uid-ui")
}
