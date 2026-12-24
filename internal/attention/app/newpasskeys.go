package app

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/arkadiuss/openfief/internal/attention"
)

// NewPasskey is a passkey the owner got: what its notice says.
type NewPasskey struct {
	// ID names the record of it, not the passkey.
	ID string
	// Name is what whoever added it called it, and Host where it signs in.
	Name string
	Host string
	// How says in a few words how it was added, such as "in a signed-in
	// session".
	How     string
	AddedAt time.Time
}

// NewPasskeySource lists every passkey the owner got, also those removed since.
// cmd/core implements it over the identity context.
type NewPasskeySource interface {
	NewPasskeys(ctx context.Context) ([]NewPasskey, error)
}

// What a notice shows at most of a name and of a host, in bytes, so it fits
// attention.MaxDetailLen: a passkey's name has up to 64 characters, and hosts are
// much shorter than what is allowed here.
const (
	maxNameShown = 120
	maxHostShown = 200
)

// NewPasskeys is the check that announces every new passkey of the owner's, with
// one item each (D-183, D-130). Its condition stands for good: a passkey removed
// again was still there, and only the owner's own decision puts the item away
// (Items.Resolve), after which it stays away since its detail never changes.
func NewPasskeys(source NewPasskeySource) Check {
	return Check{Kind: attention.KindPasskeyAdded, Find: func(ctx context.Context) ([]attention.Condition, error) {
		added, err := source.NewPasskeys(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing new passkeys: %w", err)
		}
		out := make([]attention.Condition, 0, len(added))
		for i := range added {
			out = append(out, attention.Condition{Kind: attention.KindPasskeyAdded, Subject: added[i].ID, Detail: newPasskeyDetail(&added[i])})
		}
		return out, nil
	}}
}

// newPasskeyDetail says which passkey was added, for which host, when and how,
// and what to do about one the owner doesn't know. The name is quoted, since
// whoever added the passkey chose it. Another wording opens every notice the
// owner has put away again (attention.Observe).
func newPasskeyDetail(p *NewPasskey) string {
	return fmt.Sprintf("Passkey %q for %s, added %s UTC %s. Not yours? Remove it and sign out everywhere.",
		cut(p.Name, maxNameShown), cut(p.Host, maxHostShown), p.AddedAt.UTC().Format("2006-01-02 15:04"), p.How)
}

// cut returns s, or as many of its first characters as fit limit bytes and "...".
func cut(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	end := limit
	for !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + "..."
}
