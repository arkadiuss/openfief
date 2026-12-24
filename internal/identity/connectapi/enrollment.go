package connectapi

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// BeginPasskeyEnrollment starts adding another passkey of the owner's (D-183).
func (s *authService) BeginPasskeyEnrollment(ctx context.Context, req *connect.Request[identityv1.BeginPasskeyEnrollmentRequest]) (*connect.Response[identityv1.BeginPasskeyEnrollmentResponse], error) {
	st, err := s.auth.BeginPasskeyEnrollment(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.BeginPasskeyEnrollmentResponse{
		CeremonyId: st.CeremonyID, OptionsJson: string(st.Options), ExpiresAt: timestamppb.New(st.ExpiresAt),
	}), nil
}

// SignPasskeyEnrollment keeps the new passkey aside and starts its signature.
func (s *authService) SignPasskeyEnrollment(ctx context.Context, req *connect.Request[identityv1.SignPasskeyEnrollmentRequest]) (*connect.Response[identityv1.SignPasskeyEnrollmentResponse], error) {
	m := req.Msg
	st, err := s.auth.SignPasskeyEnrollment(ctx, m.GetOrigin(), m.GetSessionToken(), m.GetCeremonyId(), []byte(m.GetCredentialJson()), m.GetName())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.SignPasskeyEnrollmentResponse{
		CeremonyId: st.CeremonyID, OptionsJson: string(st.Options), ExpiresAt: timestamppb.New(st.ExpiresAt),
		Name: st.Passkey.Name, RpId: st.Passkey.RPID,
	}), nil
}

// FinishPasskeyEnrollment stores the new passkey once it is signed.
func (s *authService) FinishPasskeyEnrollment(ctx context.Context, req *connect.Request[identityv1.FinishPasskeyEnrollmentRequest]) (*connect.Response[identityv1.FinishPasskeyEnrollmentResponse], error) {
	m := req.Msg
	p, err := s.auth.FinishPasskeyEnrollment(ctx, m.GetOrigin(), m.GetSessionToken(), m.GetCeremonyId(), []byte(m.GetCredentialJson()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.FinishPasskeyEnrollmentResponse{Passkey: pbPasskey(&p)}), nil
}

// BeginEnrollmentLink starts the signature of an enrollment link (D-183).
func (s *authService) BeginEnrollmentLink(ctx context.Context, req *connect.Request[identityv1.BeginEnrollmentLinkRequest]) (*connect.Response[identityv1.BeginEnrollmentLinkResponse], error) {
	m := req.Msg
	spec := app.NewLink{Target: m.GetTargetOrigin(), TTL: m.GetTtl().AsDuration()}
	if v := m.GetViewer(); v != nil {
		targets, err := grantTargets(v.GetGrants())
		if err != nil {
			return nil, s.fail(ctx, err)
		}
		spec.Viewer = &identity.ViewerInvite{Name: v.GetName(), Targets: targets}
	}
	st, err := s.auth.BeginEnrollmentLink(ctx, m.GetOrigin(), m.GetSessionToken(), spec)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.BeginEnrollmentLinkResponse{
		CeremonyId: st.CeremonyID, OptionsJson: string(st.Options), ExpiresAt: timestamppb.New(st.ExpiresAt),
		TargetOrigin: st.Code.Origin.String(), LinkExpiresAt: timestamppb.New(st.Code.ExpiresAt),
	}), nil
}

// FinishEnrollmentLink issues the link once it is signed.
func (s *authService) FinishEnrollmentLink(ctx context.Context, req *connect.Request[identityv1.FinishEnrollmentLinkRequest]) (*connect.Response[identityv1.FinishEnrollmentLinkResponse], error) {
	m := req.Msg
	link, err := s.auth.FinishEnrollmentLink(ctx, m.GetOrigin(), m.GetSessionToken(), m.GetCeremonyId(), []byte(m.GetCredentialJson()))
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.FinishEnrollmentLinkResponse{
		Url: link.URL, ExpiresAt: timestamppb.New(link.ExpiresAt), ViewerName: link.ViewerName,
	}), nil
}

// ListEnrollmentLinks returns the owner's own links nobody used yet.
func (s *authService) ListEnrollmentLinks(ctx context.Context, req *connect.Request[identityv1.ListEnrollmentLinksRequest]) (*connect.Response[identityv1.ListEnrollmentLinksResponse], error) {
	links, err := s.auth.EnrollmentLinks(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &identityv1.ListEnrollmentLinksResponse{Links: make([]*identityv1.PendingLink, 0, len(links))}
	for i := range links {
		out.Links = append(out.Links, &identityv1.PendingLink{
			Id: string(links[i].ID), TargetOrigin: links[i].Origin.String(), SignedBy: (&identity.Passkey{CredentialID: links[i].SignedBy}).ID(),
			CreatedAt: timestamppb.New(links[i].CreatedAt), ExpiresAt: timestamppb.New(links[i].ExpiresAt),
		})
	}
	return connect.NewResponse(out), nil
}

// CancelEnrollmentLink cancels one of them.
func (s *authService) CancelEnrollmentLink(ctx context.Context, req *connect.Request[identityv1.CancelEnrollmentLinkRequest]) (*connect.Response[identityv1.CancelEnrollmentLinkResponse], error) {
	if err := s.auth.CancelEnrollmentLink(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetLinkId()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&identityv1.CancelEnrollmentLinkResponse{}), nil
}
