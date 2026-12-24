package ui

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// errNotSigned is the fake core's refusal of a signature.
var errNotSigned = errors.New("your passkey did not confirm this: nothing was issued")

// creationOptions are creation options a browser's virtual authenticator can
// answer on localhost.
const creationOptions = `{"rp":{"id":"localhost","name":"OpenFief"},"user":{"id":"c3ludGhldGljLW93bmVy","name":"owner","displayName":"Owner"},` +
	`"challenge":"c3ludGhldGljLWNoYWxsZW5nZQ","pubKeyCredParams":[{"type":"public-key","alg":-7}],"timeout":60000,` +
	`"authenticatorSelection":{"residentKey":"required","requireResidentKey":true,"userVerification":"required"},"attestation":"none"}`

// ownerCall records a call and refuses any session but the owner's.
func (f *fakeAuth) ownerCall(h http.Header, origin, token string) error {
	if err := f.record(h, origin); err != nil {
		return err
	}
	return owner(token)
}

func (f *fakeAuth) BeginPasskeyEnrollment(_ context.Context, r *connect.Request[identityv1.BeginPasskeyEnrollmentRequest]) (*connect.Response[identityv1.BeginPasskeyEnrollmentResponse], error) {
	if err := f.ownerCall(r.Header(), r.Msg.GetOrigin(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.BeginPasskeyEnrollmentResponse{CeremonyId: "c-new", OptionsJson: creationOptions}), nil
}

func (f *fakeAuth) SignPasskeyEnrollment(_ context.Context, r *connect.Request[identityv1.SignPasskeyEnrollmentRequest]) (*connect.Response[identityv1.SignPasskeyEnrollmentResponse], error) {
	if err := f.ownerCall(r.Header(), r.Msg.GetOrigin(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if r.Msg.GetCeremonyId() != "c-new" || r.Msg.GetCredentialJson() == "" {
		return nil, codeErr(connect.CodeFailedPrecondition, nil)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.newKey = r.Msg.GetName()
	return connect.NewResponse(&identityv1.SignPasskeyEnrollmentResponse{
		CeremonyId: "c-sign", OptionsJson: checkOptions, Name: r.Msg.GetName(), RpId: "localhost",
	}), nil
}

// takeSignature records the signature of the ceremony got, which must be want.
func (f *fakeAuth) takeSignature(got, want, credential string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.signErr != nil {
		return f.signErr
	}
	if got != want || credential == "" {
		return codeErr(connect.CodeFailedPrecondition, nil)
	}
	f.signed = append(f.signed, credential)
	return nil
}

func (f *fakeAuth) FinishPasskeyEnrollment(_ context.Context, r *connect.Request[identityv1.FinishPasskeyEnrollmentRequest]) (*connect.Response[identityv1.FinishPasskeyEnrollmentResponse], error) {
	if err := f.ownerCall(r.Header(), r.Msg.GetOrigin(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.takeSignature(r.Msg.GetCeremonyId(), "c-sign", r.Msg.GetCredentialJson()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.FinishPasskeyEnrollmentResponse{Passkey: &identityv1.Passkey{Id: "pk2"}}), nil
}

func (f *fakeAuth) BeginEnrollmentLink(_ context.Context, r *connect.Request[identityv1.BeginEnrollmentLinkRequest]) (*connect.Response[identityv1.BeginEnrollmentLinkResponse], error) {
	if err := f.ownerCall(r.Header(), r.Msg.GetOrigin(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.linkErr != nil {
		return nil, f.linkErr
	}
	f.linkReq = r.Msg
	target := r.Msg.GetTargetOrigin()
	if target == "" {
		target = r.Msg.GetOrigin()
	}
	return connect.NewResponse(&identityv1.BeginEnrollmentLinkResponse{
		CeremonyId: "c-link", OptionsJson: checkOptions, TargetOrigin: target, LinkExpiresAt: linkExpiry(),
	}), nil
}

func (f *fakeAuth) FinishEnrollmentLink(_ context.Context, r *connect.Request[identityv1.FinishEnrollmentLinkRequest]) (*connect.Response[identityv1.FinishEnrollmentLinkResponse], error) {
	if err := f.ownerCall(r.Header(), r.Msg.GetOrigin(), r.Msg.GetSessionToken()); err != nil {
		return nil, err
	}
	if err := f.takeSignature(r.Msg.GetCeremonyId(), "c-link", r.Msg.GetCredentialJson()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	resp := &identityv1.FinishEnrollmentLinkResponse{Url: f.linkReq.GetTargetOrigin() + "/enroll#code=synthetic-code", ExpiresAt: linkExpiry()}
	if v := f.linkReq.GetViewer(); v != nil {
		resp.Url, resp.ViewerName = testOrigin+"/enroll#code=synthetic-invite-code", v.GetName()
	}
	return connect.NewResponse(resp), nil
}

// linkExpiry is when the fake core's links expire.
func linkExpiry() *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2026, 3, 2, 12, 30, 0, 0, time.UTC))
}

// TestAddPasskeyInASession checks the three calls that add a passkey from the
// settings (D-183): the browser gets creation options, then the name and host
// that a passkey the owner has must sign, and finishing goes to the settings
// with no new cookie; a refused signature shows the core's reason, and a read
// session or none gets nowhere.
func TestAddPasskeyInASession(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(request(http.MethodPost, "/settings/passkeys/begin", `{}`), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `"ceremonyId":"c-new"`, "pubKeyCredParams")
	rec = h.serve(t, withSession(request(http.MethodPost, "/settings/passkeys/sign", `{"ceremonyId":"c-new","credential":"{}","name":"phone"}`), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `"ceremonyId":"c-sign"`, `"name":"phone"`, `"host":"localhost"`, "userVerification")
	finish := `{"ceremonyId":"c-sign","credential":"{\"id\":\"x\"}"}`
	rec = h.serve(t, withSession(request(http.MethodPost, "/settings/passkeys/finish", finish), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `"redirect":"/settings"`)
	if responseCookie(rec) != nil {
		t.Error("adding a passkey in a session set a new cookie")
	}
	signed := func() []string { return seen(h.auth, func() []string { return h.auth.signed }) }
	if diff := cmp.Diff([]string{`{"id":"x"}`}, signed()); diff != "" {
		t.Errorf("signatures (-want +got):\n%s", diff)
	}

	h.auth.locked(func() { h.auth.signErr = codeErr(connect.CodeFailedPrecondition, errNotSigned) })
	rec = h.serve(t, withSession(request(http.MethodPost, "/settings/passkeys/finish", finish), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "your passkey did not confirm this")
	for _, path := range []string{"/settings/passkeys/begin", "/settings/passkeys/sign", "/settings/passkeys/finish"} {
		rec = h.serve(t, withSession(request(http.MethodPost, path, finish), readSession))
		wantStatus(t, rec, http.StatusForbidden)
		rec = h.serve(t, request(http.MethodPost, path, finish))
		if rec.Code < http.StatusMultipleChoices {
			t.Errorf("%s without a session = %d, want no success", path, rec.Code)
		}
	}
	if n := len(signed()); n != 1 {
		t.Errorf("%d signatures reached the core, want the owner's one", n)
	}
}

// TestCreateEnrollmentLink checks the link for a passkey on another host
// (D-60): the page first shows the host and the expiry that the owner signs
// (D-183), with no link, and then the link once.
func TestCreateEnrollmentLink(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(form("/settings/enrollment-links", "target_origin=https%3A%2F%2Fother.example.com"), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Confirm the enrollment link", "other.example.com", "2026-03-02 12:30 UTC", "can sign in as you",
		`data-webauthn="sign"`, `action="/settings/enrollment-links/issue"`, `name="ceremony" value="c-link"`)
	wantNoBody(t, rec, "synthetic-code")
	if got := h.linkRequest(); got.GetTargetOrigin() != "https://other.example.com" || got.GetViewer() != nil {
		t.Errorf("BeginEnrollmentLink = %v, want the owner's link for other.example.com", got)
	}
	rec = h.serve(t, signedForm("/settings/enrollment-links/issue"))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Enrollment link created", "https://other.example.com/enroll#code=synthetic-code", "2026-03-02 12:30 UTC")

	h.auth.locked(func() { h.auth.signErr = codeErr(connect.CodeFailedPrecondition, errNotSigned) })
	rec = h.serve(t, signedForm("/settings/enrollment-links/issue"))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "your passkey did not confirm this", "Passkeys")
	wantNoBody(t, rec, "synthetic-code")
}
