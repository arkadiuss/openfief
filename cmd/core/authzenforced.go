package main

import identityapp "github.com/arkadiuss/openfief/internal/identity/app"

// What the monitor and the key's gate wrap says of grants, passed on: hidden, a
// core on SpiceDB would take it for an authorizer that ignores a token's grants,
// so its MCP server would answer nothing and the Access page would call the grants
// not enforced.
var (
	_ identityapp.GrantEnforcer = monitored{}
	_ identityapp.GrantEnforcer = gatedAuthorizer{}
)

// EnforcesTokenGrants reports what the watched authorizer does.
func (a monitored) EnforcesTokenGrants() bool { return identityapp.EnforcesTokenGrants(a.inner) }

// EnforcesTokenGrants reports true: until the key is there the gate refuses every
// check, and SpiceDB, which answers after that, limits holders to their grants.
func (gatedAuthorizer) EnforcesTokenGrants() bool { return true }
