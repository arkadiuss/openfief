package ui

import (
	"context"
	"strconv"

	"connectrpc.com/connect"

	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// writtenUnder is the version of a thesis that an order was written under.
type writtenUnder struct {
	thesis  string
	version int
}

// thesisSince says whether the owner changed the text of a thesis since an order was written
// under the version by names. It is for the owner to read, and no part of what they
// sign: the order stays as it is, and the decision never waits for it.
func (s *server) thesisSince(ctx context.Context, sess session, by *writtenUnder) string {
	const unread = "Not known: OpenFief gave no answer. Reload the page in a minute to see it."
	if s.theses == nil {
		return unread
	}
	got, err := s.theses.GetThesis(ctx, connect.NewRequest(&thesisv1.GetThesisRequest{Origin: sess.Origin, SessionToken: sess.Token, ThesisId: by.thesis}))
	var versions []*thesisv1.ThesisVersion
	switch {
	case err == nil:
		versions = got.Msg.GetThesis().GetVersions()
	case connect.CodeOf(err) != connect.CodeNotFound:
		s.log.WarnContext(ctx, "reading the thesis of an order", "code", connect.CodeOf(err).String())
		return unread
	}
	latest, found := 0, false
	for _, v := range versions {
		latest, found = max(latest, int(v.GetVersion())), found || int(v.GetVersion()) == by.version
	}
	switch {
	case !found:
		return "OpenFief has no version " + strconv.Itoa(by.version) + " of this thesis, though the agent names it."
	case latest > by.version:
		return "Its text has changed since the agent wrote this order: it is at version " + strconv.Itoa(latest) + " now."
	default:
		return "Its text is the same as when the agent wrote this order."
	}
}
