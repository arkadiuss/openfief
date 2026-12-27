package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/plugins"
)

// errBadScripted reports a --scripted-agent-digests that names something else than images by
// their digests.
var errBadScripted = errors.New("--scripted-agent-digests must be sha256 digests, comma-separated")

// digestList is a flag's list of image digests.
type digestList []string

// String implements flag.Value.
func (d *digestList) String() string { return strings.Join(*d, ",") }

// Set implements flag.Value. An empty text is no digest.
func (d *digestList) Set(text string) error {
	*d = nil
	if text == "" {
		return nil
	}
	for one := range strings.SplitSeq(text, ",") {
		if _, err := plugins.ParseImageRef("agent@" + one); err != nil {
			return fmt.Errorf("%w: %q", errBadScripted, one)
		}
		*d = append(*d, one)
	}
	return nil
}

// agentEvals say which versions of an agent may trade beyond draft_only mode (D-256). Nothing
// records a passed agent eval yet, so the only one is OpenFief's own scripted agent, which
// calls no model and needs none: by the exact digest of the image that the operator verified and
// runs, and on the simulated broker alone. No tag, name, label or manifest counts.
type agentEvals struct {
	scripted    digestList
	connections tradingConnections
}

var _ fiefsapp.AgentEvals = agentEvals{}

// MayTrade implements fiefsapp.AgentEvals. An image that isn't named by its digest may not.
func (a agentEvals) MayTrade(_ context.Context, image string, account ledger.AccountID) (bool, error) {
	on := a.connections.find(account)
	if on == nil || !on.simulated {
		return false, nil
	}
	ref, err := plugins.ParseImageRef(image)
	return err == nil && slices.Contains(a.scripted, ref.Digest()), nil
}
