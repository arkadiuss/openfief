package identity

import "fmt"

// The actions of the signatures that change a fief without an approval (D-275):
// a kill, a sale and a revocation. Only a refused one is entered: what a good one
// does has entries of its own.
const (
	// ActionKillSigned is a kill's signature. The entry names the agent or the
	// sleeve it was for, and nothing for all of them.
	ActionKillSigned AuditAction = "kill_signed"
	// ActionSaleSigned is a sale's signature. The entry names its fiefs.
	ActionSaleSigned AuditAction = "sale_signed"
	// ActionRevocationSigned is a revocation's signature. The entry names its
	// fief.
	ActionRevocationSigned AuditAction = "revocation_signed"
)

// signatureActionKinds maps each action of a signature to the kinds of record
// its entries may name.
func signatureActionKinds() map[AuditAction][]RefKind {
	return map[AuditAction][]RefKind{
		ActionKillSigned:       {RefAgent, RefSleeve},
		ActionSaleSigned:       {RefFief},
		ActionRevocationSigned: {RefFief},
	}
}

// isSignatureAction reports whether a is an action of a signature.
func isSignatureAction(a AuditAction) bool {
	_, ok := signatureActionKinds()[a]
	return ok
}

// validateSignatureEntry checks an entry of a signature: it is of a refused one,
// a kill's names at most one record and a revocation's at most its fief.
func validateSignatureEntry(e *AuditEntry) error {
	if e.Outcome != OutcomeRefused || e.Action != ActionSaleSigned && len(e.Refs) > 1 {
		return fmt.Errorf("%w: a %s entry is of a refused signature, and names what it was for", ErrInvalidAuditEntry, e.Action)
	}
	return nil
}

// SignedRefs returns the records the entry for a refused kill of s names: the
// agent or the sleeve. One whose ID no entry can hold is left out, so the entry
// is written all the same.
func (s *KillScope) SignedRefs() []Ref {
	var r Ref
	switch s.Kind {
	case KillAgent:
		r = Ref{Kind: RefAgent, ID: RecordID(s.ID)}
	case KillSleeve:
		r = Ref{Kind: RefSleeve, ID: s.ID}
	case KillGlobal:
	}
	if r.Validate() != nil {
		return nil
	}
	return []Ref{r}
}

// SignedRefs returns the fiefs the entry for a refused sale names: each once, and
// no more than an entry holds.
func (o *SaleOrder) SignedRefs() []Ref {
	var out []Ref
	seen := map[string]bool{}
	for i := range o.Holdings {
		if id := o.Holdings[i].Fief; id != "" && !seen[id] && len(out) < maxRefs {
			seen[id] = true
			out = append(out, Ref{Kind: RefFief, ID: RecordID(id)})
		}
	}
	return out
}

// SignedRefs returns the fief the entry for a refused revocation names.
func (r *RevocationOrder) SignedRefs() []Ref {
	if r.Fief == "" {
		return nil
	}
	return []Ref{{Kind: RefFief, ID: RecordID(r.Fief)}}
}
