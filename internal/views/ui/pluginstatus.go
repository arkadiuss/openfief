package ui

import viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"

// The tones of a status pill, beside toneNeutral.
const (
	toneOK     = "ok"
	toneWarn   = "warn"
	toneDanger = "danger"
)

// approvalLabel is the status pill of a plugin that waits for the owner's approval.
const approvalLabel = "Waits for approval"

// waitsForApproval reports whether p runs once the owner approves what it asks for.
func waitsForApproval(p *viewsv1.Plugin) bool {
	return pluginStatusOf(p).Label == approvalLabel
}

// starts reports whether p is on its way to running, which ends by itself.
func starts(p *viewsv1.Plugin) bool {
	return p.GetPhase() == "Progressing" || p.GetPhase() == "Pending"
}

// pluginStatus is a plugin's status in words with its next step (D-310).
type pluginStatus struct {
	// Label is the status pill's word and Tone its tone: ok, neutral, warn or danger.
	Label, Tone string
	// Why says what keeps the plugin from running; empty for one that runs.
	Why string
	// Command is what the owner types to change that or to see its cause; empty when
	// nothing is to be done.
	Command string
}

// ownerStep is what the owner types about a plugin's status.
type ownerStep int

const (
	// noStep is for a status that ends by itself, or is fine.
	noStep ownerStep = iota
	// approveStep upgrades to the version the Plugin already names, which shows what it asks
	// for and approves it.
	approveStep
	// detailsStep shows the operator's message.
	detailsStep
	// podStep shows what keeps the plugin's pod from starting, which the operator doesn't say.
	podStep
)

// command is what the owner types for the step about p.
func (s ownerStep) command(p *viewsv1.Plugin) string {
	switch s {
	case approveStep:
		return "openfief plugin upgrade " + p.GetInstance() + " " + p.GetImage()
	case detailsStep:
		return "kubectl -n openfief describe plugin.openfief.io/" + p.GetInstance()
	case podStep:
		return "kubectl -n openfief describe pods -l openfief.io/plugin=" + p.GetInstance()
	case noStep:
	}
	return ""
}

// phaseWords is a phase in words: the pill, what keeps the plugin from running and the step.
type phaseWords struct {
	label, tone, why string
	step             ownerStep
}

// pluginPhases is each phase a plugin can have, the operator's Ready reason, in words.
func pluginPhases() map[string]phaseWords {
	const cantRun = "Can't run"
	approval := phaseWords{approvalLabel, toneWarn, "It runs once what it asks for is approved. See what that is and approve it:", approveStep}
	badSettings := phaseWords{cantRun, toneDanger, "Its settings in the cluster have an error. See which:", detailsStep}
	nameInUse := phaseWords{cantRun, toneDanger, "A name it needs in the cluster is already in use. See which:", detailsStep}
	return map[string]phaseWords{
		"Running":                {"Running", toneOK, "", noStep},
		"RunningPreviousVersion": {"Running the version before", toneWarn, "Something keeps its new version from running, so the version before it runs on. See what:", detailsStep},
		"Progressing":            {"Starting", toneNeutral, "It isn't ready yet. This usually ends by itself within a few minutes. If it doesn't, see what keeps it from starting:", podStep},
		"Pending":                {"Waiting to be checked", toneNeutral, "OpenFief hasn't checked it yet. Nothing to do: this ends by itself.", noStep},
		"Removing":               {"Being removed", toneNeutral, "Nothing to do: this ends by itself.", noStep},
		"ClusterUnavailable":     {"Can't run now", toneWarn, "It doesn't run, because OpenFief couldn't find or read something it needs in the cluster. OpenFief tries again by itself. See what:", detailsStep},
		"AwaitingApproval":       approval,
		// Upgrading can't approve it: that needs the grant it replaces.
		"NoGrant":                {approvalLabel, toneWarn, "Nothing is approved for it, because it has no PluginGrant. Apply one with its name that approves what it asks for. See what that is:", detailsStep},
		"NothingGranted":         approval,
		"SignatureNotVerified":   {"Blocked", toneDanger, "OpenFief couldn't verify the signature of its image, so it doesn't run. See why:", detailsStep},
		"InvalidConfig":          {"Config refused", toneDanger, "Its config isn't what the plugin accepts, so it doesn't run. See what is wrong:", detailsStep},
		"InvalidSpec":            badSettings,
		"InvalidGrant":           badSettings,
		"InvalidPreviousVersion": badSettings,
		"BrowserPathHeld":        {cantRun, toneDanger, "Another plugin already serves the pages it asks for. See which:", detailsStep},
		"SecretHeld":             nameInUse,
		"NameTaken":              nameInUse,
	}
}

// pluginStatusOf puts p's phase into words. A phase the UI doesn't know, of a newer
// operator, is shown as it is.
func pluginStatusOf(p *viewsv1.Plugin) pluginStatus {
	w, ok := pluginPhases()[p.GetPhase()]
	if !ok {
		return pluginStatus{Label: p.GetPhase(), Tone: toneNeutral}
	}
	return pluginStatus{Label: w.label, Tone: w.tone, Why: w.why, Command: w.step.command(p)}
}
