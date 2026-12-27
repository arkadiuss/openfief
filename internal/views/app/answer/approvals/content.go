package approvals

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The kinds of approval, and the format of each one's content.
const (
	KindNewFief       = "fief.new"
	FormatNewFief     = "fief.new.v1"
	KindLeaseChange   = "fief.lease"
	FormatLeaseChange = "fief.lease.v1"
	KindModeChange    = "fief.mode"
	FormatModeChange  = "fief.mode.v1"
)

// ErrContent reports a content that isn't one of its format. It says nothing of what
// the content holds (GR-12).
var ErrContent = errors.New("not a content of its format")

// ErrTooLong reports a content that says more than an approval can hold. It is an ErrContent too.
var ErrTooLong = errors.New("it is too long")

// MaxContent is how many bytes the content of a lease change, of a mode change, of looser
// settings, of a kill's clearing and of an order has at most: far more than its IDs and numbers take.
const MaxContent = 4096

// MaxListing is how many bytes every other content has at most, as many as an approval can
// hold. It lists the instruments of a rule set, and a Reapproval names every order and every
// fill that the owner settled by hand as well.
const MaxListing = 65536

// NewFief is a new fief as the owner approves it: whose it is, the text of the thesis it
// is for, and every term of its lease.
type NewFief struct {
	Fief    string      `json:"fief"`
	Agent   string      `json:"agent"`
	Plugin  AgentPlugin `json:"agentPlugin"`
	Sleeve  string      `json:"sleeve"`
	Thesis  Thesis      `json:"thesis"`
	Account string      `json:"account"`
	Lease   Amount      `json:"lease"`
	Mode    string      `json:"mode"`
	Gains   string      `json:"gains"`
	// Ceiling is the most the lease may grow to, nil for a fief whose gains don't
	// compound.
	Ceiling *Amount `json:"ceiling"`
	// DrawdownLimit is a percentage.
	DrawdownLimit string `json:"drawdownLimitPercent"`
	// RuleSet is the text of its rule set (ReadRuleSet).
	RuleSet string `json:"ruleSet"`
}

// LeaseChange is a change of a fief's lease, from what it is to what it becomes, with
// what the agent may do with it on its own and how far its gains may raise it.
type LeaseChange struct {
	Fief    string `json:"fief"`
	Agent   string `json:"agent"`
	Sleeve  string `json:"sleeve"`
	Thesis  Thesis `json:"thesis"`
	Account string `json:"account"`
	From    Amount `json:"from"`
	To      Amount `json:"to"`
	Mode    string `json:"mode"`
	Gains   string `json:"gains"`
	// Ceiling is nil for a fief whose gains don't compound.
	Ceiling *Amount `json:"ceiling"`
}

// ModeChange is a move of a fief from one mode to a more autonomous one, with the most
// money it is about.
type ModeChange struct {
	Fief    string `json:"fief"`
	Agent   string `json:"agent"`
	Sleeve  string `json:"sleeve"`
	Thesis  Thesis `json:"thesis"`
	Account string `json:"account"`
	From    string `json:"from"`
	To      string `json:"to"`
	Gains   string `json:"gains"`
	// Lease is the lease of a fief whose gains don't compound, and nil for one whose do:
	// that one moves with each gain, so Ceiling, the most it may grow to, is there
	// instead. Exactly one of the two is.
	Lease   *Amount `json:"lease"`
	Ceiling *Amount `json:"ceiling"`
}

// AgentPlugin is the install of an agent's plugin that a fief is leased to: another one of
// the same name isn't what the owner approved. The image is compared only until the approval
// is taken: a later upgrade of the same install runs another one and keeps the fief.
type AgentPlugin struct {
	UID string `json:"uid"`
	// Image is what it runs, quoted (Quote).
	Image string `json:"imageQuoted"`
	// Installed is when it was installed, in UTC as RFC 3339 to the second.
	Installed string `json:"installedAt"`
}

// check fails with ErrContent unless every part of p says something in its one form.
func (p *AgentPlugin) check() error {
	if image, err := Unquote(p.Image); err != nil || image == "" || !kernel.IsRecordID(p.UID) {
		return fmt.Errorf("%w: it doesn't say which plugin the agent is", ErrContent)
	}
	return checkTime(p.Installed)
}

// checkTime fails with ErrContent unless s is a time in UTC as RFC 3339 to the second.
func checkTime(s string) error {
	if at, err := time.Parse(time.RFC3339, s); err != nil || at.IsZero() || at.UTC().Format(time.RFC3339) != s {
		return fmt.Errorf("%w: a time is not written as one", ErrContent)
	}
	return nil
}

// Thesis is one version of a thesis: its ID, the version's number and the SHA-256 of
// the version's text in lower-case hexadecimal.
type Thesis struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	SHA256  string `json:"textSha256"`
}

// Amount is an amount of money, written as the kernel writes it, with its currency.
type Amount struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

// Content is one of the contents.
type Content interface {
	NewFief | LeaseChange | ModeChange | RuleChange | SettingsChange | Reapproval | KillClear | Order
}

// Encode returns v in the one form its format has.
func Encode[T Content](v T) ([]byte, error) {
	if err := checkAny(any(v)); err != nil {
		return nil, err
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: it can't be written", ErrContent)
	}
	if len(out) > maxOf(any(v)) {
		return nil, fmt.Errorf("%w: %w", ErrContent, ErrTooLong)
	}
	return out, nil
}

// maxOf returns how many bytes the content v has at most.
func maxOf(v any) int {
	switch v.(type) {
	case LeaseChange, ModeChange, SettingsChange, KillClear, Order:
		return MaxContent
	}
	return MaxListing
}

// Decode reads a content that Encode wrote, and fails with ErrContent for any other: one
// with a field missing, unknown, said twice or in another spelling.
func Decode[T Content](content []byte) (T, error) { //nolint:ireturn // T is one of the plain contents
	var out T
	if err := json.Unmarshal(content, &out); err != nil {
		return *new(T), fmt.Errorf("%w: it is no such JSON", ErrContent)
	}
	again, err := Encode(out)
	if err != nil {
		return *new(T), err
	}
	if !bytes.Equal(again, content) {
		return *new(T), fmt.Errorf("%w: it is not in its one form", ErrContent)
	}
	return out, nil
}

// checkAny is check for each of the contents.
func checkAny(v any) error {
	switch v := v.(type) {
	case Reapproval:
		return v.check()
	case RuleChange:
		return v.check()
	case SettingsChange:
		return v.check()
	case KillClear:
		return v.check()
	case Order:
		return v.check()
	}
	return check(v)
}

// check fails with ErrContent unless every part of v says something, and each ID and
// word of it is plain (kernel.IsRecordID): the owner reads them on the page they sign on,
// so none may break a line there or hide a character.
func check(v any) error {
	var (
		texts   []string
		amounts []Amount
		thesis  Thesis
	)
	switch v := v.(type) {
	case NewFief:
		if err := errors.Join(checkNumber(v.DrawdownLimit), checkRuleSet(v.RuleSet), v.Plugin.check()); err != nil {
			return err
		}
		texts, thesis = []string{v.Fief, v.Agent, v.Sleeve, v.Account, v.Mode, v.Gains}, v.Thesis
		amounts = given(&v.Lease, v.Ceiling)
	case LeaseChange:
		texts, thesis = []string{v.Fief, v.Agent, v.Sleeve, v.Account, v.Mode, v.Gains}, v.Thesis
		amounts = given(&v.From, &v.To, v.Ceiling)
	case ModeChange:
		texts, thesis = []string{v.Fief, v.Agent, v.Sleeve, v.Account, v.From, v.To, v.Gains}, v.Thesis
		if amounts = given(v.Lease, v.Ceiling); len(amounts) != 1 {
			return fmt.Errorf("%w: it names either the lease or its ceiling", ErrContent)
		}
	}
	if !kernel.IsRecordID(thesis.ID) || slices.ContainsFunc(texts, func(s string) bool { return !kernel.IsRecordID(s) }) {
		return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
	}
	for _, a := range amounts {
		if err := checkAmount(a); err != nil {
			return err
		}
	}
	return checkThesis(&thesis)
}

// given returns those of amounts that are there.
func given(amounts ...*Amount) []Amount {
	out := make([]Amount, 0, len(amounts))
	for _, a := range amounts {
		if a != nil {
			out = append(out, *a)
		}
	}
	return out
}

// checkThesis fails with ErrContent unless t names a version and the hash of its text.
func checkThesis(t *Thesis) error {
	hash, err := hex.DecodeString(t.SHA256)
	if t.Version < 1 || err != nil || len(hash) != 32 || hex.EncodeToString(hash) != t.SHA256 {
		return fmt.Errorf("%w: it names no version of a thesis", ErrContent)
	}
	return nil
}

// checkAmount fails with ErrContent unless a is an amount as the kernel writes it.
func checkAmount(a Amount) error {
	if _, err := kernel.ParseCurrency(a.Currency); err != nil {
		return fmt.Errorf("%w: an amount has no currency", ErrContent)
	}
	return checkNumber(a.Amount)
}

// checkNumber fails with ErrContent unless s is a number as the kernel writes it, so
// that no number has two spellings.
func checkNumber(s string) error {
	d, err := kernel.ParseDecimal(s)
	if err != nil || d.String() != s {
		return fmt.Errorf("%w: a number is not written as one", ErrContent)
	}
	return nil
}
