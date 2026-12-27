package approvals

import (
	"fmt"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// The kind of approval of looser settings, and its content's format.
const (
	KindSettingsChange   = "fief.settings"
	FormatSettingsChange = "fief.settings.v1"
)

// SettingsChange is a change of an active fief's settings that loosens one or more of them, as
// the owner approves it: all three as they are and as they are to be, and what the agent may
// do with them on its own.
type SettingsChange struct {
	Fief    string `json:"fief"`
	Agent   string `json:"agent"`
	Sleeve  string `json:"sleeve"`
	Thesis  Thesis `json:"thesis"`
	Account string `json:"account"`
	Mode    string `json:"mode"`
	// Lease is the lease of a fief whose gains don't compound now, and nil for one whose do:
	// that one moves with each gain, and the ceiling in Was is there instead.
	Lease *Amount  `json:"lease"`
	Was   Settings `json:"was"`
	To    Settings `json:"to"`
}

// Settings are what becomes of a fief's gains and how far it may fall.
type Settings struct {
	Gains string `json:"gains"`
	// Ceiling is nil for a fief whose gains don't compound.
	Ceiling *Amount `json:"ceiling"`
	// DrawdownLimit is a percentage.
	DrawdownLimit string `json:"drawdownLimitPercent"`
}

// check fails with ErrContent unless every part of c is well formed.
func (c *SettingsChange) check() error {
	texts := []string{c.Fief, c.Agent, c.Sleeve, c.Thesis.ID, c.Account, c.Mode, c.Was.Gains, c.To.Gains}
	if slices.ContainsFunc(texts, func(s string) bool { return !kernel.IsRecordID(s) }) {
		return fmt.Errorf("%w: a part of it is no plain ID or word", ErrContent)
	}
	if len(given(c.Lease, c.Was.Ceiling)) != 1 {
		return fmt.Errorf("%w: it names either the lease or its ceiling", ErrContent)
	}
	return checkNumbers(given(c.Lease, c.Was.Ceiling, c.To.Ceiling), []string{c.Was.DrawdownLimit, c.To.DrawdownLimit}, &c.Thesis)
}
