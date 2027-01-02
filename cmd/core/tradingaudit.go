package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	"github.com/arkadiuss/openfief/internal/thesis"
)

// tradingAudit is the outbox of the fiefs and the order gateway: it makes the audit entry
// of every event they publish and queues it in the transaction of the change (D-250). So a
// change is made with its entry or not at all, and neither context knows identity.
type tradingAudit struct {
	queue identityapp.EntryQueue
	fiefs namesOfFiefs
	// theses tells which version of its thesis a fief follows: the latest.
	theses latestReader
	// next is given the events afterwards, for whoever else acts on them; nil for nobody.
	next fiefsapp.Outbox
}

var _ fiefsapp.Outbox = (*tradingAudit)(nil)

// namesOfFiefs says whose a fief is, as the transaction ctx carries sees it. The fiefs' store
// implements it.
type namesOfFiefs interface {
	Names(ctx context.Context, id fiefs.ID) (fiefsapp.Names, error)
}

// Enqueue queues the entries of the events in the transaction ctx carries, and fails when
// one can't be: the change is then rolled back. It names in each event of a fief its thesis
// and the version of it that the fief follows, for the entry and for next.
func (t *tradingAudit) Enqueue(ctx context.Context, events []fiefsapp.Event) error {
	for i := range events {
		e, err := t.entryOf(ctx, &events[i])
		if err != nil {
			return fmt.Errorf("the audit entry of %s: %w", events[i].Kind, err)
		}
		if e == nil {
			continue
		}
		if err := t.queue.Enqueue(ctx, e); err != nil {
			return fmt.Errorf("the audit entry of %s: %w", events[i].Kind, err)
		}
	}
	if t.next == nil {
		return nil
	}
	return t.next.Enqueue(ctx, events) //nolint:wrapcheck // the caller says what it enqueues
}

// entryOf returns the entry of the event, nil for one that is no change of its own.
func (t *tradingAudit) entryOf(ctx context.Context, e *fiefsapp.Event) (*identity.AuditEntry, error) {
	names, err := t.named(ctx, e)
	if err != nil {
		return nil, err
	}
	return tradingEntry(e, &names)
}

// named names in the event its fief's thesis and the version it follows, and returns whose the
// fief is.
func (t *tradingAudit) named(ctx context.Context, e *fiefsapp.Event) (fiefsapp.Names, error) {
	if e.Fief == "" {
		return fiefsapp.Names{}, nil
	}
	// An unknown fief is named by its ID alone.
	names, err := t.fiefs.Names(ctx, e.Fief)
	if err != nil && !errors.Is(err, fiefsapp.ErrUnknownFief) {
		return fiefsapp.Names{}, fmt.Errorf("reading whose the fief is: %w", err)
	}
	e.Thesis = cmp.Or(e.Thesis, names.Thesis)
	e.ThesisVersion, err = t.followed(ctx, e.Thesis)
	return names, err
}

// followed returns the number of the latest version of the thesis id, or 0 when there is no
// such thesis: whoever proposed the fief named it, and its changes are entered all the same.
func (t *tradingAudit) followed(ctx context.Context, id string) (int, error) {
	if id == "" {
		return 0, nil
	}
	latest, err := t.theses.LatestVersion(ctx, id)
	if err != nil && !errors.Is(err, thesis.ErrNotFound) {
		return 0, fmt.Errorf("reading the version of the thesis: %w", err)
	}
	return latest, nil
}

// latestReader reads the number of a thesis's latest version: the thesis context's store.
// It is asked in the transaction of a change, so it makes no network call.
type latestReader interface {
	LatestVersion(ctx context.Context, id string) (int, error)
}

// errUnaudited reports a kind of event that no audit entry is made of.
var errUnaudited = errors.New("no audit entry is known for this event")

// audited is what an entry says of an event besides the records it names: what was done,
// what became of the record and why.
type audited struct {
	action        identity.AuditAction
	change, cause string
}

// tradingEntry returns the audit entry of the event e of a fief that names belong to: IDs,
// the version of the thesis and of the rules, the rules that denied, and words of closed
// sets. It is nil for what changes nothing (executionapp.OnlyTells).
func tradingEntry(e *fiefsapp.Event, names *fiefsapp.Names) (*identity.AuditEntry, error) {
	if executionapp.OnlyTells(e.Kind) {
		return nil, nil //nolint:nilnil // the function says nil for none
	}
	did, err := auditedOf(e)
	if err != nil {
		return nil, err
	}
	outcome := identity.OutcomeOK
	if did.action == identity.ActionIntentSubmitted && len(e.Rules) > 0 {
		outcome = identity.OutcomeRefused
	}
	out, err := identity.NewAuditEntry(e.At, tradingActor(e, names), did.action, outcome, tradingRefs(e, names, did)...)
	if err != nil {
		return nil, fmt.Errorf("building it: %w", err)
	}
	return &out, nil
}

// causeNotTheFiefs says in an entry that the owner answered that a fill is none of the fief's.
const causeNotTheFiefs = "not_the_fiefs"

// auditedOf says what the event is in the audit log.
func auditedOf(e *fiefsapp.Event) (audited, error) {
	did, ok := map[fiefsapp.EventKind]audited{
		fiefsapp.KindFillBooked:            {action: identity.ActionFillBooked},
		fiefsapp.KindFlowValued:            {action: identity.ActionFiefChanged, change: "flow_valued"},
		fiefsapp.KindKeptFillNotTheFiefs:   {action: identity.ActionFillKept, cause: causeNotTheFiefs},
		fiefsapp.KindKeptFillBookedOutside: {action: identity.ActionDirectTradeBooked, cause: causeNotTheFiefs},
		fiefsapp.KindDirectTradeBooked:     {action: identity.ActionDirectTradeBooked},
		fiefsapp.KindByHandNotTheOrder:     {action: identity.ActionFillKept, cause: causeNotTheFiefs},
		fiefsapp.KindByHandTheOrder:        {action: identity.ActionIntentChanged, change: "routed"},
		fiefsapp.KindByHandDayCorrected:    {action: identity.ActionIntentChanged, change: "routed"},
		fiefsapp.KindByHandTheOrderLate:    {action: identity.ActionIntentChanged, change: "released"},
		fiefsapp.KindKillRecorded:          {action: identity.ActionKillRecorded},
		fiefsapp.KindKillCleared:           {action: identity.ActionKillCleared},
	}[e.Kind]
	if ok {
		return did, nil
	}
	return auditedBySubject(e, e.Kind.Subject(), e.Kind.Word())
}

// auditedBySubject says what an event is whose kind says of what it is and then a word
// that goes into the entry.
func auditedBySubject(e *fiefsapp.Event, subject fiefsapp.EventSubject, word string) (audited, error) {
	if subject == fiefsapp.SubjectIntent && e.By == fiefsapp.PartyAgent && e.Policy != "" {
		return audited{action: identity.ActionIntentSubmitted, change: word}, nil
	}
	did, ok := map[fiefsapp.EventSubject]audited{
		fiefsapp.SubjectIntent:         {action: identity.ActionIntentChanged, change: word, cause: e.Cause},
		fiefsapp.SubjectOrder:          {action: identity.ActionOrderChanged, change: word, cause: e.Cause},
		fiefsapp.SubjectPlacement:      {action: identity.ActionOrderChanged, change: "answer_" + word},
		fiefsapp.SubjectFief:           {action: identity.ActionFiefChanged, change: word, cause: causeOf(e)},
		fiefsapp.SubjectBreach:         {action: identity.ActionFiefChanged, change: "breach", cause: word},
		fiefsapp.SubjectReconciliation: {action: identity.ActionBrokerDifference, cause: word},
		fiefsapp.SubjectBrokerEvent:    {action: identity.ActionBrokerReportKept, cause: word},
		fiefsapp.SubjectFill:           {action: identity.ActionFillKept, cause: word},
	}[subject]
	if !ok {
		return audited{}, errUnaudited
	}
	return did, nil
}

// causeOf returns why the fief changed, empty when its event says it all.
func causeOf(e *fiefsapp.Event) string {
	if e.Voiding != "" {
		return string(e.Voiding)
	}
	return e.Cause
}

// tradingActor returns who made the change: the owner in a session, the fief's agent, the
// broker by what it reported, or the core, also where it acts on an approval, which the
// entry then names.
//
// A kill whose session is no session's ID is the core's as well: nobody is named wrongly,
// and it is never refused for that. Any other change of the owner's then has no entry, and
// isn't made.
func tradingActor(e *fiefsapp.Event, names *fiefsapp.Names) identity.Actor {
	owner := identity.Actor{Kind: identity.ActorOwner, ID: string(e.Session)}
	switch {
	case e.Session != "" && (e.Kind != fiefsapp.KindKillRecorded || owner.Validate() == nil):
		return owner
	case e.By == fiefsapp.PartyAgent:
		return identity.Actor{Kind: identity.ActorAgent, ID: identity.RecordID(string(names.Agent))}
	case e.By == fiefsapp.PartyBroker:
		return identity.Actor{Kind: identity.ActorBroker, ID: identity.BrokerActorID}
	}
	return identity.Actor{Kind: identity.ActorSystem, ID: identity.SystemActorID}
}

// tradingRefs returns the records the entry of e names.
func tradingRefs(e *fiefsapp.Event, names *fiefsapp.Names, did audited) []identity.Ref {
	var refs []identity.Ref
	add := func(kind identity.RefKind, id string) {
		if id != "" {
			refs = append(refs, identity.Ref{Kind: kind, ID: id})
		}
	}
	// An ID another party chose never keeps the entry from being made.
	named := func(kind identity.RefKind, id string) {
		if id != "" {
			add(kind, identity.RecordID(id))
		}
	}
	number := func(kind identity.RefKind, n int64) {
		if n > 0 {
			add(kind, strconv.FormatInt(n, 10))
		}
	}
	named(identity.RefFief, string(e.Fief))
	named(identity.RefAgent, string(names.Agent)+string(e.Scope.Agent))
	// Whoever proposed the fief named its thesis. One that is no thesis's ID has no version, so
	// the fief was never approved with it, unless before versions were kept. Leaving it out is
	// better than having no entry: a kill couldn't stop such a fief then.
	if read := (identity.Ref{Kind: identity.RefThesis, ID: cmp.Or(e.Thesis, names.Thesis)}); read.Validate() == nil {
		refs = append(refs, read)
		// A thesis that is gone leaves the version the fief is approved with.
		number(identity.RefThesisVersion, int64(cmp.Or(e.ThesisVersion, names.Version.Number)))
	}
	number(identity.RefKill, int64(e.Kill))
	named(identity.RefSleeve, string(e.Scope.Sleeve))
	named(identity.RefIntent, e.Intent)
	named(identity.RefOrder, e.Order)
	if tradingNamesAccount(did.action) || e.Order != "" {
		named(identity.RefAccount, string(e.Account))
	}
	if tradingNamesFill(e, did.action) {
		named(identity.RefFill, string(e.Fill))
	}
	if e.Policy != "" {
		add(identity.RefPolicyVersion, identity.PolicyVersionID(e.Policy))
	}
	for _, r := range e.Rules {
		add(identity.RefRule, r)
	}
	add(identity.RefReconciliation, e.Reconciliation)
	add(identity.RefApproval, string(e.Approval))
	add(identity.RefChange, did.change)
	add(identity.RefCause, did.cause)
	return refs
}

// tradingNamesFill says whether the entry of e names its fill. Of the owner's answers that change
// an intent only a yes does: one that stands for a lost transaction books no fill, whose entry
// would name it.
func tradingNamesFill(e *fiefsapp.Event, action identity.AuditAction) bool {
	return action != identity.ActionIntentChanged || e.Kind == fiefsapp.KindByHandTheOrder
}

// tradingNamesAccount says whether the entries of action name an account: those of what the
// broker reported of no order the core knows. The account of any other is its fief's, but for
// an order that is named itself, whose fief isn't known.
func tradingNamesAccount(action identity.AuditAction) bool {
	return action == identity.ActionDirectTradeBooked || action == identity.ActionBrokerReportKept
}

// auditLate is how long an entry may wait to be written before the audit log counts as
// stopped: its writer writes one within a second or so, and goes on within auditSweepEvery
// once the log is back.
const auditLate = time.Minute

// auditAnswers is how long the audit log may take to say that it takes entries.
const auditAnswers = 2 * time.Second

// entriesWait says for how long the oldest entry not written yet has waited, by the
// database's clock; *valuationpg.Store, which owns River's tables, implements it.
type entriesWait interface {
	OldestJob(ctx context.Context, kind string) (time.Duration, error)
}

// logReady says whether the audit log can be written to now; *identitypg.Store implements it.
type logReady interface {
	AuditReady(ctx context.Context) error
}

// auditStopped is what the order gateway asks before it takes or sends anything new (D-248,
// executionapp.Sources): whether the audit log is written at all. That a change can't be
// made without its entry is tradingAudit's to see to, so nothing is lost while entries only
// wait. This keeps an agent from trading on while nobody can read what it does.
type auditStopped struct {
	jobs entriesWait
	log  logReady
}

// errAuditLate reports entries that wait for longer than auditLate.
var errAuditLate = errors.New("audit entries wait to be written")

// AuditLog fails while the audit log can't be written to, or its oldest entry has waited
// for longer than auditLate, as when its worker is stopped.
func (a *auditStopped) AuditLog(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, auditAnswers)
	defer cancel()
	if err := a.log.AuditReady(ctx); err != nil {
		return fmt.Errorf("the audit log: %w", err)
	}
	waited, err := a.jobs.OldestJob(ctx, auditEntryArgs{}.Kind())
	if err != nil {
		return fmt.Errorf("the audit entries that wait: %w", err)
	}
	if waited > auditLate {
		return errAuditLate
	}
	return nil
}
