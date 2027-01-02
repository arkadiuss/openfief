package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/plugins/app"
)

// handover runs `openfief plugin handover` (D-308): it shows what only the
// CLI holds of an instance that Git applies, which is what would go, and
// gives up that ownership when the owner confirms.
func handover(ctx context.Context, env *Env, o *options, instance string) error {
	cluster, err := env.Cluster(o.kubeconfig, o.context)
	if err != nil {
		return fmt.Errorf("cluster: %w", err)
	}
	own, err := cluster.Ownership(ctx, instance)
	if err != nil {
		return fmt.Errorf("handover: %w", err)
	}
	if err := app.CheckHandover(&own); err != nil {
		return fmt.Errorf("handover: %w", err)
	}
	if !own.CLI {
		return say(env.Out, "The openfief CLI holds nothing of "+shown(instance)+": Git has it all. Nothing changed.\n")
	}
	if err := say(env.Out, RenderHandover(instance, &own)); err != nil {
		return err
	}
	if err := confirm(env, o, "Hand "+instance+" over to Git"); err != nil {
		return err
	}
	if err := cluster.Release(ctx, instance, &own); err != nil {
		return fmt.Errorf("handover: %w", err)
	}
	return say(env.Out, "Handed "+shown(instance)+" over. From now on what Git drops goes with its next apply.\n")
}

// RenderHandover describes a handover for the owner's confirmation: who
// applies the instance, what goes, permissions first, and what stays that
// Git's files don't have. It names config settings, never their values.
func RenderHandover(instance string, own *app.Ownership) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("Instance:       %s", shown(instance))
	line("Plugin:         applied by %s", strings.Join(shownAll(own.PluginGit), ", "))
	line("PluginGrant:    applied by %s", strings.Join(shownAll(own.GrantGit), ", "))
	var grant, plugin []string
	for _, f := range own.Removes {
		if f.Resource == app.ResourceGrant {
			grant = append(grant, grantWords(&f))
		} else {
			plugin = append(plugin, pluginWords(&f))
		}
	}
	list := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		line("\n%s", title)
		for _, i := range items {
			line("  - %s", i)
		}
	}
	if len(own.Removes) == 0 {
		line("\nNothing is removed: Git's files hold everything the CLI wrote. The plugin doesn't restart.")
	} else {
		line("\nOnly the CLI wrote what follows. Git's files don't have it, so it is removed.")
	}
	list("Permissions taken away:", grant)
	list("Removed from the Plugin:", plugin)
	stays := make([]string, 0, len(own.Stays))
	for _, f := range own.Stays {
		words := pluginWords(&f)
		if f.Resource == app.ResourceGrant {
			words = grantWords(&f)
		}
		stays = append(stays, words+" (held by "+strings.Join(shownAll(f.Managers), ", ")+")")
	}
	list("Stays, though Git didn't apply it:", stays)
	return b.String()
}

// grantWords is one entry of a PluginGrant as what it permits.
func grantWords(f *app.Field) string {
	v := shown(f.Value)
	switch f.Path[0] {
	case "capabilities":
		return "the capability " + v
	case "egress":
		return "reaching " + v
	case "secrets":
		return "mounting the Secret " + v
	case "dataTiers":
		return "the data tier " + v
	case "browserPaths":
		return "serving browsers under " + v
	case "clusterServices":
		return "calling the in-cluster service " + v
	case "institutions":
		return "booking for the institution " + v
	}
	return "the permission " + shown(strings.Join(f.Path, "."))
}

// pluginWords is one entry of a Plugin's spec.
func pluginWords(f *app.Field) string {
	switch {
	case f.Path[0] == "config" && len(f.Path) > 1:
		return "the config setting " + shown(strings.Join(f.Path[1:], "."))
	case f.Path[0] == "manifest" && len(f.Path) > 1:
		what := "its request for " + shown(strings.Join(f.Path[1:], "."))
		if f.Path[1] == "configSchema" {
			return "the copy of the config schema (the operator reads the signed one)"
		}
		if f.Value != "" {
			what += " " + shown(f.Value)
		}
		return what
	}
	what := "spec." + shown(strings.Join(f.Path, "."))
	if f.Value != "" {
		what += " " + shown(f.Value)
	}
	return what
}

// checkInGit asks before the CLI writes an instance that Git applies: what
// the CLI writes stays when Git drops it. It asks apart from the command's
// own question, and --yes doesn't answer it.
func checkInGit(ctx context.Context, env *Env, o *options, cluster Cluster, instance string) error {
	own, err := cluster.Ownership(ctx, instance)
	if err != nil {
		return fmt.Errorf("who applies %s: %w", instance, err)
	}
	if !own.InGit() {
		return nil
	}
	managers := strings.Join(shownAll(append(own.PluginGit, own.GrantGit...)), ", ")
	warning := "\nWarning: Git applies " + shown(instance) + " (" + managers + "). What the CLI writes there can stay after Git drops it,\n" +
		"and Git's next apply can undo this upgrade. Use --export and commit the result instead.\n"
	if err := say(env.Out, warning); err != nil {
		return err
	}
	asking := *o
	asking.yes = false
	return confirm(env, &asking, "Change the cluster anyway")
}
