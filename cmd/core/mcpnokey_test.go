package main

import (
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	modelsdomain "github.com/arkadiuss/openfief/internal/modelrouter"
)

// TestMCPWithoutSpiceDBsKey checks what an MCP client sees of a core whose SpiceDB key is
// missing: the tools are listed, and each call that reads the owner's records fails,
// saying that nobody's rights can be checked now and naming nothing of what is missing.
// A tool that reads none answers.
func TestMCPWithoutSpiceDBsKey(t *testing.T) {
	t.Parallel()
	c, srv, pool := startCoreWith(t, emptyDatabase(t), func(cfg *serveConfig) {
		cfg.Authz = authzConfig{Mode: authzSpiceDB, Endpoint: "127.0.0.1:1", Insecure: true, KeyFile: t.TempDir() + "/key", Timeout: time.Second}
	})
	noErr(t, "switching on", c.agents.store.SaveEnabled(t.Context(), true, nil))
	noErr(t, "switching MCP on", c.agents.store.SaveToggle(t.Context(), modelsdomain.FeatureMCP, true, nil))
	_, secret, err := identityapp.NewTokens(identitypg.New(pool), coreNow, nil).IssueWith(t.Context(), "agent", time.Hour, true)
	noErr(t, "issuing", err)
	if got := mcpPost(t, srv, secret, mcpListTools).decode(t).Result.Tools; len(got) == 0 {
		t.Error("no tool is listed")
	}
	for tool, args := range map[string]string{"allocation": `{}`, "performance": `{}`, "value": `{}`, "what_needs_me": `{}`} {
		got := mcpPost(t, srv, secret, mcpCall(tool, args)).decode(t).Result
		if !got.IsError || len(got.Content) != 1 || !strings.Contains(got.Content[0].Text, "can't check right now what this token may read") {
			t.Errorf("%s without the key = %+v, want an error that says why", tool, got)
			continue
		}
		for _, detail := range []string{"SpiceDB", "key", identity.PresharedKeyName} {
			if strings.Contains(got.Content[0].Text, detail) {
				t.Errorf("%s tells the token's holder of %q: %s", tool, detail, got.Content[0].Text)
			}
		}
	}
	if got := mcpPost(t, srv, secret, mcpCall("calc", `{"expression":"1 + 1"}`)).decode(t).Result; got.IsError {
		t.Errorf("calc without the key = %+v, want its answer", got)
	}
}
