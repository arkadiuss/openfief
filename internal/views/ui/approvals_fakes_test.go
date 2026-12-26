package ui

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1/identityv1connect"
	thesisv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/thesis/v1"
)

// The test-only kind of approval: no kind is in the product yet.
const (
	testKind      = "test.change"
	testFormat    = "test.change.v1"
	waitingID     = "00112233445566aa"
	approvedID    = "00112233445566bb"
	unknownKindID = "00112233445566cc"
	freeTextID    = "00112233445566dd"
	newFiefID     = "00112233445566ee"
	reapprovalID  = "00112233445566ff"
)

var (
	errOtherRecord = errors.New("about another record")
	errNotOpen     = errors.New("the approval request is not open")
)

// testChange is the content of the test-only kind.
type testChange struct {
	To    string `json:"to"`
	Note  string `json:"note,omitempty"`
	About string `json:"about,omitempty"`
}

// testApprovalView reads the test-only kind: where to change something to, and a
// note in anybody's words.
func testApprovalView() ApprovalView {
	return NewApprovalView(testKind, testFormat, "Test change", ApprovalCodec[testChange]{Decode: decodeTestChange, Encode: encodeTestChange}, wordTestChange)
}

func encodeTestChange(c testChange) ([]byte, error) { return json.Marshal(c) } //nolint:wrapcheck // the page drops it

func decodeTestChange(content []byte) (testChange, error) {
	var c testChange
	if err := json.Unmarshal(content, &c); err != nil {
		return testChange{}, fmt.Errorf("a test change: %w", err)
	}
	return c, nil
}

func wordTestChange(subject string, c testChange) (ApprovalWords, error) {
	if c.About != "" && c.About != subject {
		return ApprovalWords{}, errOtherRecord
	}
	w := ApprovalWords{Asks: "Change the setting of a test record.", About: "Test record " + subject, Does: "Sets the test record's setting.", Facts: []ApprovalFact{{"To", c.To}}}
	if c.Note != "" {
		w.Facts = append(w.Facts, ApprovalFact{"Note", c.Note})
	}
	return w, nil
}

// approvalsNow is the clock of the approvals' tests: half an hour after the
// requests were made, and half an hour before they end.
func approvalsNow() time.Time { return time.Date(2026, 11, 2, 9, 30, 0, 0, time.UTC) }

// askedFor is an open request of the test-only kind, made half an hour before
// approvalsNow.
func askedFor(id, content string) *identityv1.GetApprovalResponse {
	return &identityv1.GetApprovalResponse{
		Approval: &identityv1.Approval{
			Id: id, Kind: testKind, Subject: "subject-1", ContentFormat: testFormat, State: identityv1.ApprovalState_APPROVAL_STATE_OPEN,
			RequestedAt: timestamppb.New(approvalsNow().Add(-30 * time.Minute)), ExpiresAt: timestamppb.New(approvalsNow().Add(30 * time.Minute)),
		},
		Content: []byte(content),
	}
}

// inState is r in another state, decided on five minutes before approvalsNow.
func inState(r *identityv1.GetApprovalResponse, state identityv1.ApprovalState) *identityv1.GetApprovalResponse {
	r.Approval.State, r.Approval.DecidedAt = state, timestamppb.New(approvalsNow().Add(-5*time.Minute))
	return r
}

// fakeApprovals is an in-memory ApprovalService. Until served is set it answers as
// a core without a kind of approval, or older than them.
type fakeApprovals struct {
	identityv1connect.UnimplementedApprovalServiceHandler

	mu       sync.Mutex
	served   bool
	down     bool
	requests []*identityv1.GetApprovalResponse
	// silent has the core do what it is asked and its answer get lost; unread is the ID
	// of a request GetApproval fails for.
	silent bool
	unread string
	// stuck has GetApproval answer nothing, and late a take-back come too late.
	stuck, late bool
	// tired has GetApproval say at once that its time is over.
	tired bool
	// notTaken has a good signature leave the request open.
	notTaken *identityv1.ApprovalNotTaken
	// calls are the methods called with their request's ID.
	calls []string
}

func (f *fakeApprovals) ListApprovals(_ context.Context, r *connect.Request[identityv1.ListApprovalsRequest]) (*connect.Response[identityv1.ListApprovalsResponse], error) {
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "list", r.Msg.GetPageToken()); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := &identityv1.ListApprovalsResponse{}
	for _, req := range f.requests {
		a := req.GetApproval()
		if a.GetState() != identityv1.ApprovalState_APPROVAL_STATE_OPEN && a.GetState() != identityv1.ApprovalState_APPROVAL_STATE_APPROVED || a.GetId() <= r.Msg.GetPageToken() {
			continue
		}
		if len(out.GetApprovals()) == int(r.Msg.GetPageSize()) {
			out.NextPageToken = out.GetApprovals()[len(out.GetApprovals())-1].GetId()
			break
		}
		out.Approvals = append(out.Approvals, proto.CloneOf(a))
	}
	return connect.NewResponse(out), nil
}

func (f *fakeApprovals) GetApproval(ctx context.Context, r *connect.Request[identityv1.GetApprovalRequest]) (*connect.Response[identityv1.GetApprovalResponse], error) {
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "get", r.Msg.GetApprovalId()); err != nil {
		return nil, err
	}
	got, err := f.find(r.Msg.GetApprovalId())
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stuck {
		f.mu.Unlock()
		<-ctx.Done()
		f.mu.Lock()
		return nil, codeErr(connect.CodeDeadlineExceeded, nil)
	}
	if f.tired {
		return nil, codeErr(connect.CodeDeadlineExceeded, nil)
	}
	if f.unread == r.Msg.GetApprovalId() {
		return nil, codeErr(connect.CodeInternal, nil)
	}
	return connect.NewResponse(proto.CloneOf(got)), nil
}

func (f *fakeApprovals) BeginApproval(_ context.Context, r *connect.Request[identityv1.BeginApprovalRequest]) (*connect.Response[identityv1.BeginApprovalResponse], error) {
	id := r.Msg.GetApprovalId()
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "begin", id); err != nil {
		return nil, err
	}
	got, err := f.find(id)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if got.GetApproval().GetState() != identityv1.ApprovalState_APPROVAL_STATE_OPEN {
		return nil, codeErr(connect.CodeFailedPrecondition, errNotOpen)
	}
	v := testApprovalView()
	if want := shownDigest(&v, got.GetApproval(), got.GetContent()); !bytes.Equal(want[:], r.Msg.GetShownSha256()) {
		return nil, codeErr(connect.CodeInvalidArgument, nil)
	}
	return connect.NewResponse(&identityv1.BeginApprovalResponse{CeremonyId: "c-approve-" + id, OptionsJson: checkOptions}), nil
}

func (f *fakeApprovals) FinishApproval(_ context.Context, r *connect.Request[identityv1.FinishApprovalRequest]) (*connect.Response[identityv1.FinishApprovalResponse], error) {
	id, begun := bytes.CutPrefix([]byte(r.Msg.GetCeremonyId()), []byte("c-approve-"))
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "finish", string(id)); err != nil {
		return nil, err
	}
	if !begun || r.Msg.GetCredentialJson() == "" {
		return nil, codeErr(connect.CodeFailedPrecondition, nil)
	}
	f.mu.Lock()
	why := f.notTaken
	f.mu.Unlock()
	if why != nil {
		return connect.NewResponse(&identityv1.FinishApprovalResponse{Approval: &identityv1.Approval{Id: string(id)}, NotTaken: why}), nil
	}
	a, err := f.move(string(id), identityv1.ApprovalState_APPROVAL_STATE_OPEN, identityv1.ApprovalState_APPROVAL_STATE_APPROVED)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.FinishApprovalResponse{Approval: proto.CloneOf(a)}), nil
}

func (f *fakeApprovals) DenyApproval(_ context.Context, r *connect.Request[identityv1.DenyApprovalRequest]) (*connect.Response[identityv1.DenyApprovalResponse], error) {
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "deny", r.Msg.GetApprovalId()); err != nil {
		return nil, err
	}
	a, err := f.move(r.Msg.GetApprovalId(), identityv1.ApprovalState_APPROVAL_STATE_OPEN, identityv1.ApprovalState_APPROVAL_STATE_DENIED)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.DenyApprovalResponse{Approval: proto.CloneOf(a)}), nil
}

func (f *fakeApprovals) WithdrawApproval(_ context.Context, r *connect.Request[identityv1.WithdrawApprovalRequest]) (*connect.Response[identityv1.WithdrawApprovalResponse], error) {
	if err := f.enter(r.Header().Get("Authorization"), r.Msg.GetSessionToken(), "withdraw", r.Msg.GetApprovalId()); err != nil {
		return nil, err
	}
	if f.late {
		return nil, codeErr(connect.CodeFailedPrecondition, errNotOpen)
	}
	a, err := f.move(r.Msg.GetApprovalId(), identityv1.ApprovalState_APPROVAL_STATE_APPROVED, identityv1.ApprovalState_APPROVAL_STATE_WITHDRAWN)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&identityv1.WithdrawApprovalResponse{Approval: proto.CloneOf(a)}), nil
}

func (f *fakeApprovals) locked(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// enter records the call and admits the owner's session from the plugin alone.
func (f *fakeApprovals) enter(auth, session, method, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case !f.served:
		return codeErr(connect.CodeUnimplemented, nil)
	case auth != "Bearer "+pluginToken:
		return codeErr(connect.CodePermissionDenied, nil)
	case f.down:
		return codeErr(connect.CodeUnavailable, nil)
	}
	f.calls = append(f.calls, method+" "+id)
	return owner(session)
}

// find returns the request id.
func (f *fakeApprovals) find(id string) (*identityv1.GetApprovalResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := slices.IndexFunc(f.requests, func(r *identityv1.GetApprovalResponse) bool { return r.GetApproval().GetId() == id })
	if i < 0 {
		return nil, codeErr(connect.CodeNotFound, nil)
	}
	return f.requests[i], nil
}

// move moves the request id from one state to another.
func (f *fakeApprovals) move(id string, from, to identityv1.ApprovalState) (*identityv1.Approval, error) {
	r, err := f.find(id)
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.GetApproval().GetState() != from {
		return nil, codeErr(connect.CodeFailedPrecondition, errNotOpen)
	}
	inState(r, to)
	if f.silent {
		return nil, codeErr(connect.CodeDeadlineExceeded, nil)
	}
	return r.GetApproval(), nil
}

// newApprovalsHarness is the UI with the test-only kind, over a core that asks for
// requests.
func newApprovalsHarness(t *testing.T, requests ...*identityv1.GetApprovalResponse) *harness {
	t.Helper()
	h := newHarnessWith(t, nil, func(c *Config) {
		c.ApprovalViews, c.Now = []ApprovalView{testApprovalView()}, approvalsNow
	})
	h.approvals.served, h.approvals.requests = true, requests
	return h
}

// reads returns how many requests were read.
func (f *fakeApprovals) reads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(f.calls), func(c string) bool { return c[:4] != "get " }))
}

// decisions returns the calls that decide something, or start to.
func (f *fakeApprovals) decisions() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(f.calls), func(c string) bool { return c[:4] == "list" || c[:4] == "get " })
}

// newFiefRequest is an open request for a new fief of a thesis with one version, draft,
// which it keeps outside the owner's list.
func newFiefRequest(h *harness, id string, draft *thesisv1.ThesisDraft) *identityv1.GetApprovalResponse {
	f := signedNewFief()
	f.Thesis = approvals.Thesis{ID: "00000000000000a1", Version: 1, SHA256: thesisTextOf(draft).SHA256()}
	h.theses.byID[f.Thesis.ID] = []*thesisv1.ThesisVersion{h.theses.version(1, draft)}
	content, err := approvals.Encode(f)
	if err != nil {
		panic(err) // signedNewFief is whole
	}
	asked := askedFor(id, string(content))
	asked.Approval.Kind, asked.Approval.ContentFormat, asked.Approval.Subject = approvals.KindNewFief, approvals.FormatNewFief, f.Fief
	return asked
}

// reapprovalRequest is an open request to make a suspended fief active again.
func reapprovalRequest(id string) *identityv1.GetApprovalResponse {
	r := signedReapproval()
	content, err := approvals.Encode(r)
	if err != nil {
		panic(err) // signedReapproval is whole
	}
	asked := askedFor(id, string(content))
	asked.Approval.Kind, asked.Approval.ContentFormat, asked.Approval.Subject = approvals.KindReapproval, approvals.FormatReapproval, r.Fief
	return asked
}

// browserApprovals has the served core ask for approvals that wait until far in the
// future: one this UI reads, one it doesn't, one with a text in anybody's words, a new fief,
// a suspended fief to be active again, and one approved already.
func browserApprovals(h *harness) {
	unknown := askedFor(unknownKindID, `{"limit":"5"}`)
	unknown.Approval.Kind, unknown.Approval.ContentFormat = "test.later", "test.later.v1"
	newFief := newFiefRequest(h, newFiefID, agentsDraft())
	h.approvals.served = true
	h.approvals.requests = []*identityv1.GetApprovalResponse{
		askedFor(waitingID, `{"to":"1000.00 PLN"}`),
		inState(askedFor(approvedID, `{"to":"b"}`), identityv1.ApprovalState_APPROVAL_STATE_APPROVED),
		unknown,
		askedFor(freeTextID, `{"to":"c","note":"  two blanks first אב 12\n\nand a line without a space `+hex.EncodeToString(bytes.Repeat([]byte{0xab}, 60))+`"}`),
		newFief,
		reapprovalRequest(reapprovalID),
	}
	for _, r := range h.approvals.requests {
		r.Approval.ExpiresAt = timestamppb.New(time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC))
	}
}
