package main

import (
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// TestADemoSessionIsRefusedOnceTheDemoIsOff signs a visitor in on a demo and starts the core
// again without demo sessions over the same database, under each --authz: the visitor's session
// is no session any more.
func TestADemoSessionIsRefusedOnceTheDemoIsOff(t *testing.T) {
	t.Parallel()
	for name, authz := range map[string]authzConfig{
		authzPolicy: {Mode: authzPolicy},
		// SpiceDB is never reached: the session has to be refused before anyone asks it.
		authzSpiceDB: {Mode: authzSpiceDB, Endpoint: "127.0.0.1:1", Key: testKey, Insecure: true, Timeout: time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dsn := emptyDatabase(t)
			_, demo, pool := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Auth.DemoSessions = true })
			if _, err := pool.Exec(t.Context(), `CREATE SCHEMA demo;
				CREATE TABLE demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL);
				INSERT INTO demo.marker VALUES (true, '1', '2026-10-28')`); err != nil {
				t.Fatalf("writing the demo marker: %v", err)
			}
			visitor, err := authClient(demo.URL, demo.Client(), uiCaller).CreateDemoSession(t.Context(),
				connect.NewRequest(&identityv1.CreateDemoSessionRequest{Origin: localUI}))
			if err != nil {
				t.Fatalf("CreateDemoSession: %v", err)
			}
			_, off, _ := startCoreForUI(t, dsn, func(cfg *serveConfig) { cfg.Authz = authz })
			if r := get(t, off, "/v1/accounts", visitor.Msg.GetSessionToken()); r.status != http.StatusUnauthorized {
				t.Errorf("read API of the core without the demo = %d, want 401", r.status)
			}
		})
	}
}
