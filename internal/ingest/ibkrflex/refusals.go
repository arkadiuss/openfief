package ibkrflex

import "github.com/arkadiuss/openfief/internal/kernel"

// ErrNoCredentials reports a credentials file that is missing or empty.
var ErrNoCredentials error = &kernel.RefusalError{
	Text:   "no Flex Web Service credentials",
	Public: "The connector has no Flex Web Service token and query ID. Add them to its Secret.",
}

// ErrOwnCash reports opening cash the owner entered with a Flex statement,
// which holds the account's cash itself.
var ErrOwnCash error = &kernel.RefusalError{
	Text:   "a Flex statement holds the account's cash: leave the opening cash empty",
	Public: "A Flex statement holds the account's cash itself. Leave the opening cash empty.",
}
