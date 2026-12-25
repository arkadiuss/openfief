package ui

import (
	"context"

	"connectrpc.com/connect"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// approvalWorth is what a fief is worth now, beside what it was worth when the owner was
// asked (D-246). It is for the owner to read, and no part of what they sign.
type approvalWorth struct {
	// Value is nil when OpenFief can't value the fief, and when it gave no answer, which
	// Unread says.
	Value  *viewsv1.FiefValue
	Unread bool
}

// worthNow reads what the fief id is worth. The decision never waits for it: a core that
// fails leaves the worth unread.
func (s *server) worthNow(ctx context.Context, sess session, id string) *approvalWorth {
	if s.fiefs == nil {
		return &approvalWorth{Unread: true}
	}
	ctx, cancel := context.WithTimeout(ctx, s.approvalsTime)
	defer cancel()
	got, err := s.fiefs.GetFief(ctx, connect.NewRequest(&viewsv1.GetFiefRequest{Origin: sess.Origin, SessionToken: sess.Token, FiefId: id}))
	if err != nil {
		s.log.WarnContext(ctx, "reading a fief's worth for an approval", "code", connect.CodeOf(err).String())
		return &approvalWorth{Unread: true}
	}
	return &approvalWorth{Value: got.Msg.GetFief().GetValue()}
}
