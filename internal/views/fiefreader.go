package views

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// FiefVoidedWithheld is all a reader is told of why an approval was voided: that it was. The
// reasons are the owner's alone, since they tell of their passkeys and sessions (D-297).
const FiefVoidedWithheld = "withheld"

// ForReader returns what of f somebody else than the owner is given who may view its account
// (D-297), without its thesis: WithThesis gives that. It names each field that is given, so a
// field that is new is the owner's alone until it is added here. Left out are what waits for
// the owner, disputed prices and what a kill has still to do among them, and why an approval was
// voided.
func (f *Fief) ForReader() Fief {
	out := Fief{
		ID: f.ID, State: f.State, Since: f.Since, Unreadable: f.Unreadable, ThesisWithheld: true,
		Agent: f.Agent, Sleeve: f.Sleeve, SleeveName: f.SleeveName, Account: f.Account, AccountName: f.AccountName,
		Mode: f.Mode, Lease: f.Lease, Gains: f.Gains, Ceiling: f.Ceiling, DrawdownLimit: f.DrawdownLimit, Usage: f.Usage,
		Value: f.Value, Latest: f.Latest, Unvalued: f.Unvalued, Holdings: f.Holdings, Tradable: f.Tradable,
		AgentImage: f.AgentImage, AgentImageSince: f.AgentImageSince, AgentInstalled: f.AgentInstalled,
		Rules: f.Rules, RulesVersion: f.RulesVersion, Connected: f.Connected,
		Suspension: f.Suspension, Voided: voidedForReader(f.Voided), HandedOverAt: f.HandedOverAt,
	}
	for i := range f.Reservations {
		r := f.Reservations[i]
		r.ID = FiefOrderAlias(r.ID)
		out.Reservations = append(out.Reservations, r)
	}
	for _, k := range f.Kills {
		if !k.Uncertain {
			out.Kills = append(out.Kills, FiefKill{Sleeve: k.Sleeve, Agent: k.Agent, At: k.At})
		}
	}
	return out
}

// WithThesis returns f with the thesis t.
func (f *Fief) WithThesis(t *FiefThesis) Fief {
	out := *f
	out.Thesis, out.ThesisWithheld = *t, false
	return out
}

// At returns the thesis as it was at version, as if none had been written since, and false when
// it has no such version.
func (t *FiefThesis) At(version int) (FiefThesis, bool) {
	at := slices.IndexFunc(t.Versions, func(v FiefThesisVersion) bool { return v.Version == version })
	if at < 0 {
		return FiefThesis{}, false
	}
	return NewFiefThesis(t.ID, t.Versions[:at+1], t.Approved), true
}

// ForReader returns what of o is given to somebody else than the owner who may view the fief's
// account: all of it, but for its own ID (FiefOrderAlias) and those of its fills, which a broker
// may make from an order's.
func (o *FiefOrder) ForReader() FiefOrder {
	out := *o
	out.ID, out.Fills = FiefOrderAlias(o.ID), slices.Clone(o.Fills)
	for i := range out.Fills {
		out.Fills[i].ID = ""
	}
	return out
}

// ForReader returns what of e is given to somebody else than the owner who may view the fief's
// account: all of it, but for why an approval was voided and which fill a breach came with. A
// broker may name a fill after its order, and so after what the agent called that.
func (e *FiefHistoryEntry) ForReader() FiefHistoryEntry {
	out := *e
	if e.Transition != nil {
		t := *e.Transition
		t.Voided = voidedForReader(t.Voided)
		out.Transition = &t
	}
	if e.Breach != nil {
		out.Breach = &FiefBreach{Kind: e.Breach.Kind}
	}
	return out
}

func voidedForReader(why string) string {
	if why == "" {
		return ""
	}
	return FiefVoidedWithheld
}

// FiefOrderAlias returns the name a reader gets for the order id. An order's own ID starts with
// what the agent called it, which is text of the agent's as its thesis is, so it would get
// around the thesis grant. The alias is always the same for an order and tells nothing of the ID.
func FiefOrderAlias(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
