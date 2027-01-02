package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// Errors of the handover of an instance to Git (D-308).
var (
	// ErrNotInGit reports a handover of an instance whose Plugin and
	// PluginGrant Git hasn't both applied.
	ErrNotInGit = errors.New("git has not applied both resources")
	// ErrRequiredByCLI reports a handover that would remove a field the
	// resources can't be without.
	ErrRequiredByCLI = errors.New("only the CLI wrote a required field")
	// ErrOwnershipChanged reports resources that changed after the owner
	// was shown what a handover removes.
	ErrOwnershipChanged = errors.New("the resources changed while you were asked; run the command again")
)

// The resources of an instance.
const (
	ResourcePlugin = "Plugin"
	ResourceGrant  = "PluginGrant"
)

// Field is one entry of an instance's Plugin or PluginGrant spec: the names
// of the fields that lead to it and, for a list's item or a scalar outside
// the config, its value.
type Field struct {
	Resource string
	Path     []string
	Value    string
	// Managers are the field managers that hold it, set for Ownership.Stays.
	Managers []string
}

// Ownership is who wrote what in an instance's resources, as Kubernetes'
// server-side apply remembers it (D-308).
type Ownership struct {
	// PluginGit and GrantGit name the field managers, other than OpenFief's
	// own and kubectl, that applied the resource: a Git controller.
	PluginGit, GrantGit []string
	// CLI reports that the openfief CLI holds anything in either resource.
	CLI bool
	// Removes is what only the CLI holds, which a handover removes.
	Removes []Field
	// Stays is what Git didn't apply and another manager holds, which a
	// handover leaves.
	Stays []Field
	// Required names the required fields among Removes.
	Required []string
}

// InGit reports whether Git applies either resource.
func (o *Ownership) InGit() bool { return len(o.PluginGit)+len(o.GrantGit) > 0 }

// CheckHandover reports why the instance can't be handed to Git: Git must
// have applied both resources, and hold every field they can't be without.
func CheckHandover(o *Ownership) error {
	var missing []string
	if len(o.PluginGit) == 0 {
		missing = append(missing, ResourcePlugin)
	}
	if len(o.GrantGit) == 0 {
		missing = append(missing, ResourceGrant)
	}
	if len(missing) > 0 {
		names := strings.Join(missing, " nor the ")
		return fmt.Errorf("check: %w", kernel.Refuse(fmt.Errorf("%w: not the %s", ErrNotInGit, names), kernel.PublicText(
			"Git has not applied the "+names+". Write the plugin with --export, commit it, wait until your controller "+
				"has applied it with server-side apply (Argo CD: sync option ServerSideApply=true), then run this again")))
	}
	if len(o.Required) > 0 {
		fields := strings.Join(o.Required, ", ")
		return fmt.Errorf("check: %w", kernel.Refuse(fmt.Errorf("%w: %s", ErrRequiredByCLI, fields), kernel.PublicText(
			"Only the openfief CLI wrote "+fields+", which the resources need. Add it to the file in Git, "+
				"let your controller apply it, then run this again")))
	}
	return nil
}

// HandoverStore reads and changes who holds an instance's resources.
type HandoverStore interface {
	// Ownership reads it. It fails with ErrNotInstalled when either
	// resource is missing.
	Ownership(ctx context.Context, name string) (Ownership, error)
	// Release gives up the CLI's ownership, so that shown.Removes goes and
	// everything else stays, the PluginGrant first. It fails with
	// ErrOwnershipChanged when what it would remove is no longer that.
	Release(ctx context.Context, name string, shown *Ownership) error
}
