package main

import (
	"bytes"
	"testing"
	"time"

	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/identity/spicedb"
	"github.com/arkadiuss/openfief/internal/modelrouter"
)

// TestWrappersPassOnThatGrantsAreEnforced checks that what the core wraps SpiceDB
// in, the monitor and the gate that waits for its key, still says that it limits a
// script token to its grants: the MCP server answers only then (D-213), and the
// Access page says so (D-210). An authorizer that doesn't is passed on as one
// that doesn't.
func TestWrappersPassOnThatGrantsAreEnforced(t *testing.T) {
	t.Parallel()
	m, _, _ := testMonitor(t, nil, time.Hour)
	on := fakeSwitch{sw: modelrouter.Switch{Enabled: true, Toggles: map[modelrouter.Feature]bool{modelrouter.FeatureMCP: true}}}
	var out bytes.Buffer
	for name, tt := range map[string]struct {
		authorizer identityapp.Authorizer
		want       bool
	}{
		"SpiceDB, watched":               {m.watch(authorization{authorizer: spicedb.NewAuthorizer(nil)}).authorizer, true},
		"waiting for the key":            {gatedAuthorization(gateFor(t, &out)).authorizer, true},
		"waiting for the key, watched":   {m.watch(gatedAuthorization(gateFor(t, &out))).authorizer, true},
		"one that ignores them":          {grantless{}, false},
		"one that ignores them, watched": {m.watch(authorization{authorizer: grantless{}}).authorizer, false},
	} {
		if got := identityapp.EnforcesTokenGrants(tt.authorizer); got != tt.want {
			t.Errorf("%s: EnforcesTokenGrants = %v, want %v", name, got, tt.want)
		}
		if got, err := (mcpGate{settings: on, authorizer: tt.authorizer}).Enabled(t.Context()); got != tt.want || (err == nil) != tt.want {
			t.Errorf("%s: the MCP server is on = %v, %v; want %v", name, got, err, tt.want)
		}
	}
}
