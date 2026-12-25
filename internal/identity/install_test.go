package identity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestAGrantNamesItsInstall checks which grants may name an install, and which of them an
// install got: one that names none only if it was made at most five minutes before it.
func TestAGrantNamesItsInstall(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	plugin := identity.GrantHolder{Kind: identity.GrantHolderViewPlugin, ID: "ghostfolio"}
	token := identity.GrantHolder{Kind: identity.GrantHolderScriptToken, ID: "0123456789abcdef"}
	const uid = "6f1c0d2e-0000-4000-8000-0000000000aa"
	for name, tt := range map[string]struct {
		holder     identity.GrantHolder
		uid        string
		made       time.Duration // after the install
		valid, got bool
	}{
		"the install itself, whenever":     {plugin, uid, -time.Hour, true, true},
		"another install":                  {plugin, "other", time.Hour, true, false},
		"none, made after it":              {plugin, "", time.Hour, true, true},
		"none, made five minutes before":   {plugin, "", -5 * time.Minute, true, true},
		"none, made longer before":         {plugin, "", -5*time.Minute - time.Microsecond, true, false},
		"a token that names one":           {token, uid, 0, false, true},
		"a token that names none is right": {token, "", 0, true, true},
		"something that is no UID":         {plugin, "Bearer x", 0, false, false},
	} {
		g := identity.Grant{Holder: tt.holder, Target: identity.Household(), CreatedAt: at.Add(tt.made), HolderUID: tt.uid}
		if err := g.Validate(); (err == nil) != tt.valid || err != nil && !errors.Is(err, identity.ErrInvalidGrant) {
			t.Errorf("%s: Validate = %v, want valid %t", name, err, tt.valid)
		}
		if got := (identity.PluginInstall{UID: uid, At: at}).Got(&g); got != tt.got {
			t.Errorf("%s: Got = %t, want %t", name, got, tt.got)
		}
	}
}
