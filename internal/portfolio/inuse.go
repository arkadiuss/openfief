package portfolio

import (
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors deleting a sleeve or kind something refers to (D-120): the owner
// deletes only a sleeve with no accounts and a kind no sleeve uses.
var (
	// ErrSleeveHasAccounts reports a sleeve that has accounts.
	ErrSleeveHasAccounts error = &kernel.RefusalError{
		Text:   "the sleeve has accounts",
		Public: "The sleeve still has accounts, so it can't be deleted. Move them to another sleeve first.",
	}
	// ErrKindInUse reports a sleeve kind a sleeve uses.
	ErrKindInUse error = &kernel.RefusalError{
		Text:   "a sleeve uses the kind",
		Public: "A sleeve still has this kind, so it can't be deleted. Change or delete that sleeve first.",
	}
)
