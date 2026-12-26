package ui

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// Why the text of the thesis a request names isn't shown, so that the request can't be
// approved there.
const (
	thesisNotGiven = "OpenFief doesn't give the text of the thesis version this request names now, so you can't read what you would sign. Reload the page in a minute."
	thesisIsOther  = "OpenFief has no version of this thesis with the text this request names: it is missing, or its SHA-256 is another. So the text isn't shown."
	thesisNotWhole = "The text of the thesis version this request names lacks a part that every thesis has, or has a horizon this UI doesn't know. So the text isn't shown."
)

// approvalThesis is the text of the thesis version that a request names, as its page
// shows it, or why it doesn't.
type approvalThesis struct {
	// Missing says why there is no text; empty when there is.
	Missing string
	Version int
	Horizon string
	// The rest is somebody else's text: an agent may have written it.
	Statement                          [][]textPart
	Instruments, Invalidation, Sources [][][]textPart
}

// thesisSigned returns the text of the thesis version that a request names, once it has
// the hash the owner signs. Whatever else the core answers is not shown.
func (s *server) thesisSigned(ctx context.Context, sess session, named *approvals.Thesis) *approvalThesis {
	if s.theses == nil {
		return &approvalThesis{Missing: thesisNotGiven}
	}
	got, err := s.theses.GetThesis(ctx, connect.NewRequest(&thesisv1.GetThesisRequest{Origin: sess.Origin, SessionToken: sess.Token, ThesisId: named.ID}))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return &approvalThesis{Missing: thesisIsOther}
	}
	if err != nil {
		s.log.WarnContext(ctx, "reading the thesis of an approval", "code", connect.CodeOf(err).String())
		return &approvalThesis{Missing: thesisNotGiven}
	}
	for _, v := range got.Msg.GetThesis().GetVersions() {
		if int(v.GetVersion()) != named.Version {
			continue
		}
		if text := thesisTextOf(v.GetDraft()); text.SHA256() == named.SHA256 {
			if !wholeThesis(text) {
				return &approvalThesis{Missing: thesisNotWhole}
			}
			return shownThesis(named.Version, text)
		}
	}
	return &approvalThesis{Missing: thesisIsOther}
}

// thesisTextOf is d as its hash is worked out. A horizon this UI doesn't know stays empty,
// which no stored text's is.
func thesisTextOf(d *thesisv1.ThesisDraft) *approvals.ThesisText {
	t := &approvals.ThesisText{
		Statement: d.GetStatement(), Instruments: d.GetInstruments(), Invalidation: d.GetInvalidation(), Sources: d.GetSources(),
	}
	switch d.GetHorizon() {
	case thesisv1.Horizon_HORIZON_LONG_TERM:
		t.Horizon = horizonLongTerm
	case thesisv1.Horizon_HORIZON_SHORT_TERM:
		t.Horizon = horizonShortTerm
	case thesisv1.Horizon_HORIZON_UNSPECIFIED:
	}
	return t
}

// wholeThesis says whether t has every part of a thesis, so that none shows as a blank or as
// something it isn't.
func wholeThesis(t *approvals.ThesisText) bool {
	listed := func(items []string) bool { return len(items) > 0 && !slices.Contains(items, "") }
	return t.Statement != "" && (t.Horizon == horizonLongTerm || t.Horizon == horizonShortTerm) &&
		listed(t.Instruments) && listed(t.Invalidation) && listed(t.Sources)
}

// shownThesis is t in parts that show all it holds, hidden characters too.
func shownThesis(version int, t *approvals.ThesisText) *approvalThesis {
	list := func(items []string) [][][]textPart {
		out := make([][][]textPart, 0, len(items))
		for _, it := range items {
			out = append(out, shownText(it))
		}
		return out
	}
	horizon := horizonWords(thesisv1.Horizon_HORIZON_LONG_TERM)
	if t.Horizon == horizonShortTerm {
		horizon = horizonWords(thesisv1.Horizon_HORIZON_SHORT_TERM)
	}
	return &approvalThesis{
		Version: version, Horizon: horizon, Statement: shownText(t.Statement),
		Instruments: list(t.Instruments), Invalidation: list(t.Invalidation), Sources: list(t.Sources),
	}
}
