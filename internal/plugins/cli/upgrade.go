package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/app"
)

// upgrade runs `openfief plugin upgrade` (D-90): it verifies the new image
// as an install does, shows how its requested permissions differ from the
// installed version's, and applies it only when the owner confirms.
func upgrade(ctx context.Context, env *Env, o *options, instance, version string) error {
	cluster, err := env.Cluster(o.kubeconfig, o.context)
	if err != nil {
		return fmt.Errorf("cluster: %w", err)
	}
	config, err := readConfig(env, o.config)
	if err != nil {
		return err
	}
	in, err := installer(ctx, env, o, cluster)
	if err != nil {
		return err
	}
	up, err := in.PrepareUpgrade(ctx, cluster, app.UpgradeRequest{Instance: instance, Version: version, Config: config, ExtraCA: o.extraCAChoice()})
	if err != nil {
		return fmt.Errorf("upgrade: %w", err)
	}
	rule, err := checkClusterService(ctx, env, cluster, &up.Plugin)
	if err != nil {
		return err
	}
	if o.export {
		return exportUpgrade(env, &up, rule)
	}
	if err := say(env.Out, RenderUpgrade(&up)+rule); err != nil {
		return err
	}
	if err := confirmUpgrade(ctx, env, o, cluster, instance); err != nil {
		return err
	}
	if err := app.Upgrade(ctx, cluster, &up); err != nil {
		return fmt.Errorf("upgrade: %w", err)
	}
	return say(env.Out, "Upgraded "+instance+". The operator verifies the new image again and replaces the running version.\n")
}

// confirmUpgrade asks before an upgrade changes the cluster: apart for an
// instance Git applies, then as every upgrade does.
func confirmUpgrade(ctx context.Context, env *Env, o *options, cluster Cluster, instance string) error {
	if err := checkInGit(ctx, env, o, cluster, instance); err != nil {
		return err
	}
	return confirm(env, o, "Upgrade "+instance)
}

// exportUpgrade runs `openfief plugin upgrade --export` (D-308): the
// summary goes to Err and the new Plugin and PluginGrant to Out. Nothing is
// applied.
func exportUpgrade(env *Env, up *app.UpgradeProposal, rule string) error {
	if err := checkExport(&up.Proposal, up.Secrecy); err != nil {
		return err
	}
	if err := say(env.Err, RenderUpgrade(up)+rule); err != nil {
		return err
	}
	return writeResources(env, &up.Proposal)
}

// extraCAChoice is what --extra-ca or --no-extra-ca asked of an upgrade;
// nil keeps what the instance expects.
func (o *options) extraCAChoice() *bool {
	switch {
	case o.extraCA:
		on := true
		return &on
	case o.noExtraCA:
		off := false
		return &off
	}
	return nil
}

// RenderUpgrade describes an upgrade for the owner's confirmation (D-90): the
// instance, the installed and the new image and why the new one is trusted,
// and how the permissions it requests differ; the PluginGrant will approve
// exactly the new version's.
func RenderUpgrade(up *app.UpgradeProposal) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Instance:     %s\n", shown(up.Plugin.Name))
	fmt.Fprintf(&b, "From:         %s\n", shown(up.From.Image))
	fmt.Fprintf(&b, "To:           %s\n", shown(up.Plugin.Image))
	fmt.Fprintf(&b, "Trust:        %s\n", trustText(&up.Proposal))
	if up.Diff.IsEmpty() {
		b.WriteString("\nIt requests the same permissions as the installed version.\n")
	} else {
		b.WriteString("\nIts requested permissions change; the PluginGrant will approve exactly the new ones:\n")
		writePermissions(&b, "  + ", &up.Diff.Added)
		writePermissions(&b, "  - ", &up.Diff.Removed)
	}
	if !up.Regranted.IsEmpty() {
		b.WriteString("\nThe new PluginGrant also approves what the installed one doesn't:\n")
		writePermissions(&b, "  + ", &up.Regranted)
	}
	writeSettings(&b, up)
	writeShared(&b, up.Shared)
	writeExtraCA(&b, up)
	if r := up.Plugin.Manifest.ClusterService; r != nil {
		writeClusterService(&b, r, up.Plugin.ClusterService)
	}
	config := noneText
	if len(up.Plugin.Config) > 0 {
		config = shown(string(up.Secrecy.Redact(up.Plugin.Config)))
	}
	fmt.Fprintf(&b, "\nConfig:       %s\n", config)
	return b.String()
}

// writeSettings says how the plugin's settings change, from the two
// versions' signed manifests (D-308).
func writeSettings(b *strings.Builder, up *app.UpgradeProposal) {
	d := &up.Settings
	switch {
	case up.SettingsUnknown != nil:
		fmt.Fprintf(b, "\nSettings:     can't compare, since the installed version's can't be read: %s\n", shown(up.SettingsUnknown.Error()))
		return
	case d.IsEmpty():
		b.WriteString("\nIts settings don't change.\n")
		return
	case d.Other:
		b.WriteString("\nIts config schema changes in something other than its settings, types and defaults, such as a limit.\n")
		return
	}
	b.WriteString("\nIts settings change:\n")
	line := func(mark, name, what string) { fmt.Fprintf(b, "  %s %-20s %s\n", mark, shown(name), what) }
	for _, s := range d.Added {
		line("+", s.Name, settingText(s, s.Required))
	}
	for _, s := range d.Removed {
		line("-", s.Name, settingText(s, false))
	}
	for _, c := range d.Changed {
		line("~", c.To.Name, settingText(c.From, false)+" -> "+settingText(c.To, false))
	}
	for _, s := range d.NewlyRequired {
		line("!", s.Name, "required from now on")
	}
}

// settingText is a setting's type and default, and whether it is required.
func settingText(s plugins.Setting, required bool) string {
	text := shown(s.Type)
	if s.Default != "" {
		def := s.Default
		if s.Secret {
			def = plugins.RedactedValue
		}
		text += ", default " + shown(def)
	}
	if required {
		text += ", required"
	}
	return text
}

// writePermissions writes one line per permission in p, each after prefix.
func writePermissions(b *strings.Builder, prefix string, p *plugins.Permissions) {
	line := func(kind, value string) { fmt.Fprintf(b, "%s%-13s %s\n", prefix, kind, shown(value)) }
	for _, c := range p.Capabilities {
		if c == plugins.CapabilityAgent {
			line("capability", "agent: it trades for a fief you lease to it, within the fief's rules (D-240)")
			continue
		}
		line("capability", string(c))
	}
	for _, h := range p.Egress {
		line("egress host", h.String())
	}
	for _, s := range p.Secrets {
		line("Secret", s)
	}
	for _, d := range p.DataTiers {
		line("data tier", string(d))
	}
	for _, bp := range p.BrowserPaths {
		line("browser path", bp)
	}
	for _, cs := range p.ClusterServices {
		line("in-cluster", cs.String()+", outside the egress proxy")
	}
	writeDeliveries(line, p)
}

// writeDeliveries writes, with line, what a connector is told and what of
// its deliveries the core accepts: market data (D-123), bond terms and
// index levels (D-179), index readings (D-186) and the institutions it
// books for (D-185).
func writeDeliveries(line func(kind, value string), p *plugins.Permissions) {
	if p.MarketData {
		line("market data", "each sync tells it every instrument you hold and the model's targets (D-123)")
	}
	if p.FiefInstruments {
		line("fiefs", "each sync tells it the instruments your fiefs may trade (D-123)")
	}
	if p.BondTerms {
		line("bond terms", "the core stores the treasury bond series terms it delivers, which value your bonds (D-179)")
	}
	if p.IndexLevels {
		line("index levels", "the core stores the market index levels it delivers (D-179)")
	}
	if p.IndexReadings {
		line("readings", "the core stores the index readings it delivers, such as CPI, which value your bonds (D-186)")
	}
	for _, in := range p.Institutions {
		line("institution", in+", which the core accepts its deliveries for (D-185)")
	}
}

// writeShared warns about each institution another installed instance
// already books for, naming that instance (D-185). Both may book for it, as
// two accounts at one broker do; the owner decides.
func writeShared(b *strings.Builder, shared []plugins.SharedInstitution) {
	for _, s := range shared {
		fmt.Fprintf(b, "\nWarning: %s already books for %s. Both instances will book for it; make sure that is what you want (D-185).\n",
			shown(s.Instance), shown(s.Institution))
	}
}

// writeExtraCA says, for a new version whose manifest asks for the CA bundle
// role, whether the instance expects an extra CA bundle, and what a change
// of it means; nothing for one that doesn't ask for the role.
func writeExtraCA(b *strings.Builder, up *app.UpgradeProposal) {
	p := &up.Plugin
	if !p.Manifest.AsksForCABundle() {
		return
	}
	switch {
	case p.ExtraCA && !up.From.ExtraCA:
		fmt.Fprintf(b, "\nExtra CA:     expected from now on: set it with `openfief plugin ca-bundle set %s <pem-file>`\n", shown(p.Name))
	case p.ExtraCA:
		fmt.Fprintf(b, "\nExtra CA:     expected, %s\n", stampText(p.CABundleSHA256))
	case up.From.ExtraCA:
		b.WriteString("\nExtra CA:     no longer expected: the bundle isn't mounted and its stamp is cleared\n")
	default:
		b.WriteString("\nExtra CA:     not expected; --extra-ca expects one\n")
	}
}

// stampText says whether a CA bundle checksum is stamped.
func stampText(checksum string) string {
	if checksum == "" {
		return "none set yet"
	}
	return "set (sha256 " + checksum + ")"
}
