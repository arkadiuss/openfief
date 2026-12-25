package identity

// The grant of a fief's thesis, its reviews and the owner's conversations with its
// agent is a grant of its own, apart from the account's: given per account, per
// sleeve or for the household to the same holders, it has the shape of a Grant and is
// kept in a table of its own. Nobody holds one until the owner gives it, and neither grant
// gives the other. A demo's sessions hold it by the model itself, as they hold the
// household's (D-68).

// The audit actions of a thesis grant (D-211), with the refs of a grant's.
const (
	// ActionThesisGrantCreated is a grant of the theses given.
	ActionThesisGrantCreated AuditAction = "thesis_grant_created"
	// ActionThesisGrantRevoked is one ended, by the owner or with what it names.
	ActionThesisGrantRevoked AuditAction = "thesis_grant_revoked"
)
