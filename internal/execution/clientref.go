package execution

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"

	"github.com/arkadiuss/openfief/internal/fiefs"
)

// ClientRef is our own reference of an order, which the gateway gives the broker
// with it and the broker repeats with all it says of the order. It is made of
// the intent alone, so an order sent just before a crash is found by it instead
// of being sent again, and it says whose order it is without the ledger, so
// orders are cancelled while the ledger can't be read (D-248).
//
// It holds hashes and no ID, so it tells the broker nothing: a mark, which is
// another one for the owner's own sale, then a tag each of the agent, the sleeve,
// the fief and the intent, 38 letters and digits in all, which brokers take. No
// two intents' tags meet by chance. An agent that names its intents could search
// for two that do: the second is then never placed (app.ErrReferenceTaken).
// Another agent's or sleeve's tag would at worst have an order of theirs
// cancelled too.
type ClientRef string

// The marks of OpenFief's references, of an agent's order and of the owner's
// sale, and how long each tag is.
const (
	refMark   = "of1-"
	saleMark  = "of1s"
	agentTag  = 5
	sleeveTag = 5
	fiefTag   = 8
	intentTag = 16
)

// The places of the tags in a reference.
const (
	agentAt  = len(refMark)
	sleeveAt = agentAt + agentTag
	fiefAt   = sleeveAt + sleeveTag
	intentAt = fiefAt + fiefTag
	refLen   = intentAt + intentTag
)

// NewClientRef returns the reference of the order of the agent's intent, of a fief
// of the agent's and the sleeve's. The same intent always has the same one.
func NewClientRef(agent, sleeve string, fief fiefs.ID, intent IntentID) ClientRef {
	return newRef(refMark, agent, sleeve, fief, intent)
}

// NewSaleRef returns the reference of the order of an intent of the owner's
// sell-all (OriginSellAll).
func NewSaleRef(agent, sleeve string, fief fiefs.ID, intent IntentID) ClientRef {
	return newRef(saleMark, agent, sleeve, fief, intent)
}

func newRef(mark, agent, sleeve string, fief fiefs.ID, intent IntentID) ClientRef {
	return ClientRef(mark + tag("agent", agent, agentTag) + tag("sleeve", sleeve, sleeveTag) +
		tag("fief", string(fief), fiefTag) + intentTagOf(fief, intent))
}

// Ours says whether r is a reference of OpenFief's. An order with any other, or
// with none, is the owner's own.
func (r ClientRef) Ours() bool {
	return len(r) == refLen && (strings.HasPrefix(string(r), refMark) || r.OwnersSale())
}

// OwnersSale says whether r is of an order of the owner's sell-all, which no halt
// cancels.
func (r ClientRef) OwnersSale() bool {
	return len(r) == refLen && strings.HasPrefix(string(r), saleMark)
}

// OfAgent says whether r is of a fief of the agent's.
func (r ClientRef) OfAgent(agent string) bool {
	return r.Ours() && string(r[agentAt:sleeveAt]) == tag("agent", agent, agentTag)
}

// OfSleeve says whether r is of a fief of the sleeve's.
func (r ClientRef) OfSleeve(sleeve string) bool {
	return r.Ours() && string(r[sleeveAt:fiefAt]) == tag("sleeve", sleeve, sleeveTag)
}

// OfFief says whether r is of the fief.
func (r ClientRef) OfFief(fief fiefs.ID) bool {
	return r.Ours() && string(r[fiefAt:intentAt]) == tag("fief", string(fief), fiefTag)
}

// OfIntent says whether r is of the intent of the fief.
func (r ClientRef) OfIntent(fief fiefs.ID, intent IntentID) bool {
	return r.Ours() && string(r[intentAt:]) == intentTagOf(fief, intent)
}

// intentTagOf returns the tag of an intent, which differs between fiefs.
func intentTagOf(fief fiefs.ID, intent IntentID) string {
	return tag("intent", string(fief)+"\x00"+string(intent), intentTag)
}

// tag returns the first n letters of the hash of an ID of a kind.
func tag(kind, id string, n int) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + id))
	return strings.ToLower(base32.StdEncoding.EncodeToString(sum[:]))[:n]
}
