package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/webauthn"
	"github.com/arkadiuss/openfief/internal/identity/webauthn/virtual"
)

// soldHoldings is what the tests sell of the fief.
func soldHoldings(fief string) []identity.SaleOrderHolding {
	return []identity.SaleOrderHolding{{Fief: fief, ISIN: "XSSIMU000001", Symbol: "TESTA", Units: "10", Pricing: "percent"}}
}

// begunSale is begunKill for a sale of what the fief holds.
func (f *authFixture) begunSale(t *testing.T, dev *virtual.Authenticator, token, fief string) (ceremony string, credential []byte) { //nolint:nonamedreturns // they say which is which
	t.Helper()
	st, err := f.auth.BeginSale(t.Context(), local, token, "3", soldHoldings(fief))
	must(t, "BeginSale", err)
	credential, err = dev.Get(st.Options, local)
	must(t, "signing", err)
	return st.CeremonyID, credential
}

// TestASignedSaleIsTheOneThatWasAsked signs a sale, whose evidence verifies again, and hands the
// signature in once more (D-271).
func TestASignedSaleIsTheOneThatWasAsked(t *testing.T) {
	t.Parallel()
	f := newAuthFixture(t, demoConfig{})
	dev, owner := f.enroll(t)
	id, cred := f.begunSale(t, dev, owner.Token, "fief-1")
	got, err := f.auth.FinishSale(t.Context(), local, owner.Token, id, cred)
	must(t, "FinishSale", err)
	if diff := cmp.Diff(soldHoldings("fief-1"), got.Order.Holdings); diff != "" || got.Order.BelowPercent != "3" || got.Order.Session != owner.Session.ID || got.Order.Origin.String() != local {
		t.Errorf("the sale is %+v: %s", got.Order, diff)
	}
	must(t, "verifying the evidence", webauthn.VerifySale(&got.Order, &got.Signature))
	if f.store.passkeys[0].SignCount != 1 {
		t.Errorf("the passkey's use isn't stored: sign count %d", f.store.passkeys[0].SignCount)
	}
	if _, err := f.auth.FinishSale(t.Context(), local, owner.Token, id, cred); !errors.Is(err, app.ErrCeremony) {
		t.Errorf("the same signature again: %v, want %v", err, app.ErrCeremony)
	}
}

// TestSaleNotBegun checks who and what can't begin one.
func TestSaleNotBegun(t *testing.T) {
	t.Parallel()
	g := newGrantFixture(t, demoConfig{})
	_, owner := g.enroll(t)
	_, viewer := g.enrollViewer(t, &owner, identity.Household())
	for name, tt := range map[string]struct {
		origin, token, below string
		holdings             []identity.SaleOrderHolding
		want                 error
	}{
		"no session":       {local, "", "3", soldHoldings("fief-1"), app.ErrInvalidSession},
		"a viewer":         {local, viewer.Session.Token, "3", soldHoldings("fief-1"), app.ErrForbidden},
		"a foreign origin": {"https://evil.example.org", owner.Token, "3", soldHoldings("fief-1"), app.ErrForbidden},
		"no percentage":    {local, owner.Token, "", soldHoldings("fief-1"), app.ErrInvalidRequest},
		"nothing to sell":  {local, owner.Token, "3", nil, app.ErrInvalidRequest},
		"no fief":          {local, owner.Token, "3", soldHoldings(""), app.ErrInvalidRequest},
	} {
		if _, err := g.auth.BeginSale(t.Context(), tt.origin, tt.token, tt.below, tt.holdings); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	f := newAuthFixture(t, demoConfig{on: true, marked: true})
	demo, err := f.auth.Login(t.Context(), f.auth.Demo(), local, app.Proof{})
	must(t, "a demo session", err)
	if _, err := f.auth.BeginSale(t.Context(), local, demo.Token, "3", soldHoldings("fief-1")); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("a demo visitor: %v, want %v", err, app.ErrForbidden)
	}
}

// TestSaleNotSigned hands in what isn't the owner's signature of the sale now: nothing comes back that
// could sell. The signature or the ceremony of a kill or of a revocation sells nothing, and one of a
// fief's holdings doesn't sell another's.
func TestSaleNotSigned(t *testing.T) {
	t.Parallel()
	ways := refusedKills()
	for name, way := range ways {
		if errors.Is(way.want, app.ErrKillNotSigned) {
			ways[name] = refusedKill{way.change, app.ErrSaleNotSigned}
		}
	}
	ways["the signature of another sale"] = refusedKill{func(t *testing.T, f *authFixture, h *handedIn) {
		t.Helper()
		_, h.cred = f.begunSale(t, f.dev, h.token, "fief-2")
	}, app.ErrSaleNotSigned}
	ways["a revocation's ceremony"] = refusedKill{func(t *testing.T, f *authFixture, h *handedIn) {
		t.Helper()
		h.id, h.cred = f.begunRevocation(t, f.dev, h.token, "fief-1")
	}, app.ErrCeremony}
	ways["a database that fails"] = refusedKill{func(_ *testing.T, f *authFixture, _ *handedIn) {
		f.store.useFail = context.DeadlineExceeded
	}, context.DeadlineExceeded}
	for name, tt := range ways {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newAuthFixture(t, demoConfig{})
			dev, owner := f.enroll(t)
			h := handedIn{origin: local, token: owner.Token}
			h.id, h.cred = f.begunSale(t, dev, owner.Token, "fief-1")
			tt.change(t, f, &h)
			got, err := f.auth.FinishSale(t.Context(), h.origin, h.token, h.id, h.cred)
			if !errors.Is(err, tt.want) || got.Order.Holdings != nil || got.Signature.Signature != nil {
				t.Errorf("FinishSale = %+v, %v; want %v", got.Order, err, tt.want)
			}
		})
	}
}
