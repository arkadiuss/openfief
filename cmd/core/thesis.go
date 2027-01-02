package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	thesisapp "github.com/arkadiuss/openfief/internal/thesis/app"
	thesisconnect "github.com/arkadiuss/openfief/internal/thesis/connectapi"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// thesisAudit is the draft theses' Auditor over the identity context's audit
// log (D-211, D-229): a save is an entry of the action thesis_saved and an
// edit one of thesis_edited, each naming the thesis and its version, never its
// text. The entry of a text accepted from an agent's proposal (D-301) also
// names the fief and the wake. An entry is enqueued in the outbox inside the transaction that stores the version,
// so a version the log can't take is not stored.
type thesisAudit struct {
	out entryEnqueuer
}

var _ thesisapp.Auditor = thesisAudit{}

// RecordChange enqueues the entry of a save or an edit of a draft thesis.
func (a thesisAudit) RecordChange(ctx context.Context, c *thesisapp.Change) error {
	action := identity.ActionThesisSaved
	if c.Edited {
		action = identity.ActionThesisEdited
	}
	refs := []identity.Ref{{Kind: identity.RefThesis, ID: c.Thesis}, {Kind: identity.RefThesisVersion, ID: strconv.Itoa(c.Version)}}
	if c.Wake != 0 {
		refs = append(refs, identity.Ref{Kind: identity.RefFief, ID: c.Fief}, identity.Ref{Kind: identity.RefWake, ID: strconv.FormatInt(c.Wake, 10)})
	}
	e, err := identity.NewAuditEntry(c.At, identity.Actor{Kind: identity.ActorOwner, ID: c.Session}, action, identity.OutcomeOK, refs...)
	if err != nil {
		return fmt.Errorf("building the audit entry of a draft thesis: %w", err)
	}
	if err := a.out.Enqueue(ctx, &e); err != nil {
		return fmt.Errorf("enqueueing the audit entry of a draft thesis: %w", err)
	}
	return nil
}

// newTheses wires the thesis context over pool: the drafts in the thesis
// schema, owner-only (D-229), every save and edit audited in its transaction,
// and acc told of the edits. A text an agent proposed is read from its review,
// and the fief's thesis from the fiefs (D-301).
func newTheses(pool *pgxpool.Pool, out *outbox, acc *access, auth *identityapp.Auth, origins identity.Origins, now func() time.Time) *thesisapp.Theses {
	owners := &ownerSessions{auth: auth, origins: origins, noSession: thesisapp.ErrNoSession, notOwner: thesisapp.ErrNotOwner}
	return thesisapp.New(thesispg.New(joined(pool)), owners, acc.tellingEdits(thesisAudit{out: out}, out.insert), newCallID, now,
		proposedTheses{store: orchestrationpg.New(joined(pool))}, fiefsThesis{store: fiefspg.New(joined(pool))})
}

// proposedTheses answers the theses' Proposals from the agents' reviews, which the
// orchestration context keeps.
type proposedTheses struct{ store *orchestrationpg.Store }

var _ thesisapp.Proposals = proposedTheses{}

// Proposed returns what the review of the fief's wake proposes.
func (p proposedTheses) Proposed(ctx context.Context, fief, wake string) (thesisapp.Proposal, error) {
	w, err := p.store.ListedWake(ctx, fiefs.ID(fief), orchestrationapp.WakeName(wake))
	if errors.Is(err, orchestrationapp.ErrUnknownWake) {
		return thesisapp.Proposal{}, thesisapp.ErrNoProposal
	}
	if err != nil {
		return thesisapp.Proposal{}, err //nolint:wrapcheck // the store says what it did
	}
	r, err := p.store.ReviewOf(ctx, w.ID)
	if err != nil {
		return thesisapp.Proposal{}, err //nolint:wrapcheck // as above
	}
	if r == nil || r.Review.Proposal == nil {
		return thesisapp.Proposal{}, thesisapp.ErrNoProposal
	}
	return thesisapp.Proposal{Wake: int64(w.ID), Base: r.ThesisVersion, Draft: r.Review.Proposal.Draft}, nil
}

// fiefsThesis answers the theses' FiefTheses from the fiefs context's store.
type fiefsThesis struct{ store *fiefspg.Store }

var _ thesisapp.FiefTheses = fiefsThesis{}

// ThesisOf returns the ID of the fief's thesis.
func (f fiefsThesis) ThesisOf(ctx context.Context, fief string) (string, error) {
	a, err := f.store.AccessOf(ctx, fiefs.ID(fief))
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return "", thesisapp.ErrNoProposal
	}
	if err != nil {
		return "", err //nolint:wrapcheck // the store says what it did
	}
	return a.Thesis, nil
}

// withThesisService returns h with the ThesisService mounted next to it
// (D-229): its calls go to the draft theses' handler, admitted like the
// ModelSettingsService's, view plugins only, every other path to h. It is on
// the plugin port and not on the read API, so no script token or demo session
// reaches it. Nothing may store its responses.
func withThesisService(h http.Handler, theses *thesisapp.Theses, callers identityconnect.Callers, log *slog.Logger) http.Handler {
	path, handler := thesisconnect.New(theses, identityconnect.NewCallerInterceptor(callers, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", h)
	return mux
}
