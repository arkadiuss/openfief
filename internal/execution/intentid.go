package execution

import (
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// maxSentAs is how many bytes the ID that an agent gives its intent may have.
const maxSentAs = 64

// sentLetters are what the ID that an agent gives its intent is of.
const sentLetters = "abcdefghijklmnopqrstuvwxyz0123456789-"

// intentMark is how long the mark is that NewIntentID puts behind the agent's own ID, and
// markLetters are the letters and digits it is of.
const (
	intentMark  = 32
	markLetters = "abcdefghijklmnopqrstuvwxyz234567"
)

// NewIntentID returns the ID of the intent that the install of the fief's agent sends as sentAs:
// that ID, a dot and a mark of the three. So it is the same each time the intent is sent, and
// no agent can meet, or find out by trying, an intent of another fief or of an earlier install,
// which is another agent (D-307). It fails with ErrIntentText, and ErrInvalidIntent, unless
// sentAs is 1 to 64 of a-z, 0-9 and '-' and starts with a letter or a digit, and with
// ErrInvalidIntent without a fief or an install.
func NewIntentID(fief fiefs.ID, install, sentAs string) (IntentID, error) {
	if sentAs == "" || len(sentAs) > maxSentAs || sentAs[0] == '-' || strings.Trim(sentAs, sentLetters) != "" {
		return "", fmt.Errorf("%w: %w", ErrInvalidIntent, ErrIntentText)
	}
	if fief == "" || install == "" {
		return "", fmt.Errorf("%w: it names no fief or no install of its agent", ErrInvalidIntent)
	}
	return IntentID(sentAs + "." + tag("sent", string(fief)+"\x00"+install+"\x00"+sentAs, intentMark)), nil
}

// SentAs returns the ID that the agent gave its intent, which is what the agent and the owner
// call it by. Of an ID that NewIntentID didn't make, such as an owner's sale's, it is the ID.
func (id IntentID) SentAs() string {
	at := len(id) - intentMark - 1
	if at < 1 || id[at] != '.' || strings.Trim(string(id[at+1:]), markLetters) != "" {
		return string(id)
	}
	return string(id[:at])
}
