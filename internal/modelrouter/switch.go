package modelrouter

import (
	"fmt"
	"maps"
	"slices"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrUnknownFeature reports a feature the switch has no toggle for.
var ErrUnknownFeature error = &kernel.RefusalError{
	Text:   "unknown feature",
	Public: "OpenFief has no such model feature, so nothing was saved. Reload the page and try again.",
}

// Feature is something that uses models or serves agents, with a toggle of
// its own under the switch (D-212).
type Feature string

// The features, a closed set (D-212).
const (
	// FeatureAsk is the Ask box's model (D-203).
	FeatureAsk Feature = "ask"
	// FeatureMaintainer is the model-portfolio maintainer (D-204).
	FeatureMaintainer Feature = "maintainer"
	// FeatureMCP is the MCP server for external agents (D-213).
	FeatureMCP Feature = "mcp"
	// FeatureAgents is the agents that manage a fief (D-261). Off, no agent is
	// woken, no fief is activated and no agent's key opens the model router.
	FeatureAgents Feature = "agents"
)

// Features returns every feature, in the order Settings lists them.
func Features() []Feature {
	return []Feature{FeatureAsk, FeatureMaintainer, FeatureMCP, FeatureAgents}
}

// Built reports whether something in the core does what f's toggle says. One that
// nothing does yet can't be turned on: a stored "on" would start it with the release
// that builds it, without the owner asking for it then.
//
// The change that has the agents run says so here, and ships with it a migration that
// deletes the agents' row of modelrouter.feature_toggles: a core that didn't ask this yet could store
// an "on", and nothing before that change clears it.
func (f Feature) Built() bool { return f != FeatureAgents }

// ParseFeature parses a feature as its constant spells it.
func ParseFeature(s string) (Feature, error) {
	f := Feature(s)
	if !slices.Contains(Features(), f) {
		return "", fmt.Errorf("%w: %q", ErrUnknownFeature, s)
	}
	return f, nil
}

// Switch is the one switch for agents and models and the toggle of each
// feature under it (D-212). The zero value is off, with every toggle off:
// agents and models are off by default.
type Switch struct {
	// Enabled is the one switch. Off, nothing calls a model and no MCP
	// endpoint answers, whatever the toggles say.
	Enabled bool
	// Toggles holds the features that are on. A feature absent is off.
	Toggles map[Feature]bool
}

// Allows reports whether f may run: the switch is on and f's toggle is on.
// An unknown feature is never allowed.
func (s Switch) Allows(f Feature) bool {
	return s.Enabled && s.Toggles[f] && slices.Contains(Features(), f)
}

// WithEnabled returns s with the switch set to on.
func (s Switch) WithEnabled(on bool) Switch {
	s.Toggles = cloneToggles(s.Toggles)
	s.Enabled = on
	return s
}

// WithToggle returns s with f's toggle set to on, or an error wrapping
// ErrUnknownFeature when f is no feature.
func (s Switch) WithToggle(f Feature, on bool) (Switch, error) {
	if !slices.Contains(Features(), f) {
		return Switch{}, fmt.Errorf("%w: %q", ErrUnknownFeature, string(f))
	}
	s.Toggles = cloneToggles(s.Toggles)
	if on {
		s.Toggles[f] = true
	} else {
		delete(s.Toggles, f)
	}
	return s, nil
}

// cloneToggles returns a copy of t that can be written to.
func cloneToggles(t map[Feature]bool) map[Feature]bool {
	out := make(map[Feature]bool, len(t)+1)
	maps.Copy(out, t)
	return out
}
