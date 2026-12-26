package plugins

import (
	"fmt"
	"slices"
	"strings"
)

// tierPortfolio is the data tier of the owner's whole portfolio, which no agent
// sees (D-206).
const tierPortfolio = "T0"

// validateAgent refuses what no agent may ask for, whatever a grant would
// approve. The order gateway holds an agent to its rules only while it is the
// agent's one way out (D-240), so an agent:
//   - acts as nothing else, since it would then get another capability's rights
//     in the core or be told what a connector is told;
//   - reaches the core alone: no host, fixed or from its config, and no
//     in-cluster service;
//   - holds no Secret, so no broker credentials;
//   - never sees the tier of the whole portfolio.
func (m *Manifest) validateAgent() []error {
	if !slices.Contains(m.Capabilities, CapabilityAgent) {
		return nil
	}
	var errs []error
	if slices.ContainsFunc(m.Capabilities, func(c Capability) bool { return c != CapabilityAgent }) {
		errs = append(errs, &FieldError{Field: "capabilities", Err: ErrAgentStandsAlone})
	}
	if len(m.Egress) > 0 {
		errs = append(errs, &FieldError{Field: "egress", Err: ErrAgentReachesOnlyCore})
	}
	if len(m.EgressFromConfig) > 0 {
		errs = append(errs, &FieldError{Field: "egressFromConfig", Err: ErrAgentReachesOnlyCore})
	}
	if m.ClusterService != nil {
		errs = append(errs, &FieldError{Field: "clusterService", Err: ErrAgentReachesOnlyCore})
	}
	if len(m.Secrets) > 0 {
		errs = append(errs, &FieldError{Field: "secrets", Err: ErrAgentHoldsNoSecret})
	}
	for i, d := range m.DataTiers {
		if isPortfolioTier(d) {
			errs = append(errs, &FieldError{Field: indexed("dataTiers", i), Err: ErrAgentSeesNoPortfolio})
		}
	}
	return errs
}

// isPortfolioTier reports whether d names tierPortfolio, in either case.
func isPortfolioTier(d DataTier) bool { return strings.EqualFold(string(d), tierPortfolio) }

// checkAgent is validateAgent on what was compiled: it fails when w acts as an
// agent and is anything but a pod that reaches the core alone and holds no
// Secret. No valid manifest compiles to that. It looks at the result, so a
// later way out of a plugin's pod has to pass here too.
func (w *Workload) checkAgent() error {
	if !slices.Contains(w.Capabilities, CapabilityAgent) {
		return nil
	}
	if len(w.Capabilities) > 1 {
		return fmt.Errorf("plugin %q: %w", w.Plugin, ErrAgentStandsAlone)
	}
	if slices.ContainsFunc(w.NetworkPolicy.Egress, func(r NetworkRule) bool { return r.Peer != PeerCore }) ||
		len(w.EgressAllowList.Hosts) > 0 || w.EgressToken != nil || w.ClusterService != nil {
		return fmt.Errorf("plugin %q: %w", w.Plugin, ErrAgentReachesOnlyCore)
	}
	if len(w.Secrets) > 0 {
		return fmt.Errorf("plugin %q: %w", w.Plugin, ErrAgentHoldsNoSecret)
	}
	if slices.ContainsFunc(w.DataTiers, isPortfolioTier) {
		return fmt.Errorf("plugin %q: %w", w.Plugin, ErrAgentSeesNoPortfolio)
	}
	return nil
}
