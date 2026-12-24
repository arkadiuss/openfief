package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/attention/app"
)

// fakePasskeys are the owner's new passkeys; dismissable is what it says of
// whether a session may put a notice away, and err its failure.
type fakePasskeys struct {
	added       []app.NewPasskey
	dismissable bool
	err         error
}

func (f *fakePasskeys) NewPasskeys(context.Context) ([]app.NewPasskey, error) { return f.added, f.err }

func (f *fakePasskeys) MayDismissNewPasskey(context.Context, string, string, string) (bool, error) {
	return f.dismissable, f.err
}

// newPhone is a synthetic new passkey.
func newPhone() app.NewPasskey {
	return app.NewPasskey{ID: "0123456789abcdef", Name: "phone", Host: "localhost", How: "with a link", AddedAt: clock()()}
}

// TestNewPasskeyNotice checks the notice's words, which must not change: another
// detail would open again every notice the owner put away.
func TestNewPasskeyNotice(t *testing.T) {
	t.Parallel()
	source := &fakePasskeys{added: []app.NewPasskey{newPhone()}}
	source.added[0].AddedAt = time.Date(2026, 10, 28, 11, 4, 5, 0, time.FixedZone("CET", 3600))
	conds, err := app.NewPasskeys(source).Find(t.Context())
	if err != nil || len(conds) != 1 {
		t.Fatalf("Find = %v, %v; want one condition", conds, err)
	}
	want := attention.Condition{
		Kind: attention.KindPasskeyAdded, Subject: "0123456789abcdef",
		Detail: `Passkey "phone" for localhost, added 2026-10-28 10:04 UTC with a link. Not yours? Remove it and sign out everywhere.`,
	}
	if conds[0] != want {
		t.Errorf("condition = %+v, want %+v", conds[0], want)
	}
	source.added[0].Name, source.added[0].Host = strings.Repeat("ż", 64), strings.Repeat("a.", 126)
	source.added[0].How = "in a signed-in session, confirmed with another passkey"
	if conds, err = app.NewPasskeys(source).Find(t.Context()); err != nil {
		t.Fatalf("Find: %v", err)
	}
	if err := conds[0].Validate(); err != nil || !strings.Contains(conds[0].Detail, `ż..." for a.a.`) {
		t.Errorf("the longest notice = %q, %v; want it cut to fit", conds[0].Detail, err)
	}
	source.err = errFake
	if _, err := app.NewPasskeys(source).Find(t.Context()); !errors.Is(err, errFake) {
		t.Errorf("Find with the records unavailable = %v, want %v", err, errFake)
	}
}

// TestSettlingANewPasskeysNotice checks that acknowledging and resolving the
// notice needs a session the identity context allows, and that nothing may
// without its answer; other kinds are not asked about.
func TestSettlingANewPasskeysNotice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		keys *fakePasskeys
		want error
	}{
		{"nobody to ask", nil, app.ErrNewPasskeysNotice},
		{"the new passkey's session", &fakePasskeys{}, app.ErrNewPasskeysNotice},
		{"no answer", &fakePasskeys{dismissable: true, err: errFake}, errFake},
		{"an older passkey's session", &fakePasskeys{dismissable: true}, nil},
	}
	for _, tt := range tests {
		store := newMemStore()
		items := app.New(store, fakeOwners{}, clock())
		if tt.keys != nil {
			items = items.WithNewPasskeyNotices(tt.keys)
		}
		for _, kind := range []attention.Kind{attention.KindPasskeyAdded, attention.KindImportProblems} {
			if err := items.Raise(t.Context(), attention.Condition{Kind: kind, Subject: "0123456789abcdef", Detail: "x"}); err != nil {
				t.Fatalf("Raise: %v", err)
			}
		}
		_, ackErr := items.Acknowledge(t.Context(), "", "owner", 1)
		_, resErr := items.Resolve(t.Context(), "", "owner", 1)
		if !errors.Is(ackErr, tt.want) || !errors.Is(resErr, tt.want) {
			t.Errorf("%s: Acknowledge = %v, Resolve = %v, want %v", tt.name, ackErr, resErr, tt.want)
		}
		if state := store.items[0].State(); (state == attention.StateResolved) != (tt.want == nil) {
			t.Errorf("%s: the notice is %s", tt.name, state)
		}
		if _, err := items.Resolve(t.Context(), "", "owner", 2); err != nil {
			t.Errorf("%s: resolving another kind: %v", tt.name, err)
		}
	}
}
