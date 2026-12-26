package ui

import (
	"bytes"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// signedThesis is the version of a thesis in the tests' contents.
func signedThesis() approvals.Thesis {
	return approvals.Thesis{ID: "00000000000000a1", Version: 3, SHA256: strings.Repeat("0a", 32)}
}

// signedPlugin is the install of the agent's plugin in the tests' contents.
func signedPlugin() approvals.AgentPlugin {
	return approvals.AgentPlugin{UID: "uid-1", Image: `"registry.example/agent:1"`, Installed: "2026-10-01T09:00:00Z"}
}

func signedNewFief() approvals.NewFief {
	return approvals.NewFief{
		Fief: "fief-1", Agent: "agent-1", Plugin: signedPlugin(), Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1",
		Lease: approvals.Amount{Amount: "5000", Currency: "PLN"}, Mode: "approve_each", Gains: "compound",
		Ceiling: &approvals.Amount{Amount: "9000", Currency: "PLN"}, DrawdownLimit: "20", RuleSet: signedRuleSet(""),
	}
}

func signedLeaseChange() approvals.LeaseChange {
	return approvals.LeaseChange{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1",
		From: approvals.Amount{Amount: "5000", Currency: "PLN"}, To: approvals.Amount{Amount: "6000", Currency: "PLN"},
		Mode: "approve_each", Gains: "compound", Ceiling: &approvals.Amount{Amount: "9000", Currency: "PLN"},
	}
}

func signedModeChange() approvals.ModeChange {
	return approvals.ModeChange{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1", From: "approve_each", To: "autotrade",
		Gains: "sweep", Lease: &approvals.Amount{Amount: "5000", Currency: "PLN"},
	}
}

// signedCompounding is signedModeChange of a fief whose gains raise its lease.
func signedCompounding() approvals.ModeChange {
	c := signedModeChange()
	c.Gains, c.Lease, c.Ceiling = "compound", nil, &approvals.Amount{Amount: "9000", Currency: "PLN"}
	return c
}

// viewsOfFiefs are the views by kind.
func viewsOfFiefs() map[string]ApprovalView {
	out := map[string]ApprovalView{}
	for _, v := range FiefApprovalViews() {
		out[v.kind] = v
	}
	return out
}

// wordsOf returns what the view of the kind says of a content, or false when it can't
// read it.
func wordsOf[T approvals.Content](t *testing.T, kind string, content T) (ApprovalWords, bool) {
	t.Helper()
	b, err := approvals.Encode(content)
	if err != nil {
		t.Fatalf("Encode(%+v): %v", content, err)
	}
	v := viewsOfFiefs()[kind]
	words, again, err := v.readSafely("fief-1", b)
	if err != nil {
		return ApprovalWords{}, false
	}
	if !bytes.Equal(again, b) || !words.complete() {
		t.Errorf("%s: the view reads %s, and says %+v", kind, again, words)
	}
	return words, true
}

// checkEveryPartSaid checks that the view of the kind says something else for each part of
// whole that is changed, one at a time: nothing the owner signs is left out. whole has
// nothing at the paths of absent.
func checkEveryPartSaid[T approvals.Content](t *testing.T, kind string, whole T, others map[string]any, absent ...string) {
	t.Helper()
	said, ok := wordsOf(t, kind, whole)
	if !ok {
		t.Fatalf("%s: the view can't read %+v", kind, whole)
	}
	seen := map[string]bool{}
	for _, path := range slices.DeleteFunc(partsOf(reflect.TypeFor[T](), ""), func(p string) bool { return slices.Contains(absent, p) }) {
		other, known := others[path]
		if !known {
			t.Errorf("%s: the test has no other value of %s: add one, and say it in the view", kind, path)
			continue
		}
		seen[path] = true
		changed := changedAt(whole, strings.Split(path, "."), reflect.ValueOf(other))
		words, read := wordsOf(t, kind, changed)
		if neverRead(path) {
			if read {
				t.Errorf("%s: the view reads a content with another %s", kind, path)
			}
			continue
		}
		if !read || reflect.DeepEqual(words, said) {
			t.Errorf("%s: the view says the same whatever %s is (%v)", kind, path, read)
		}
	}
	if len(seen) != len(others) {
		t.Errorf("%s: the test changes %d parts, and the content has %d", kind, len(others), len(seen))
	}
}

// neverRead says whether no content with another part at path alone can be approved: another
// fief is another request's, and another gains setting goes with no such ceiling.
func neverRead(path string) bool {
	return path == "Fief" || path == "Gains" || strings.HasSuffix(path, ".Gains")
}

// partsOf returns the paths of the parts of a content of type t.
func partsOf(t reflect.Type, prefix string) []string {
	if t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return []string{strings.TrimSuffix(prefix, ".")}
	}
	var out []string
	for f := range t.Fields() {
		out = append(out, partsOf(f.Type, prefix+f.Name+".")...)
	}
	return out
}

// changedAt returns whole with the part at path set to other.
func changedAt[T any](whole T, path []string, other reflect.Value) T { //nolint:ireturn // T is a plain content
	at := reflect.ValueOf(&whole).Elem()
	for _, name := range path {
		if at.Kind() == reflect.Pointer {
			alone := reflect.New(at.Type().Elem())
			alone.Elem().Set(at.Elem())
			at.Set(alone)
			at = alone.Elem()
		}
		if at.Kind() == reflect.Slice {
			// The first of several is as good as any.
			alone := reflect.MakeSlice(at.Type(), at.Len(), at.Len())
			reflect.Copy(alone, at)
			at.Set(alone)
			at = alone.Index(0)
		}
		at = at.FieldByName(name)
	}
	at.Set(other)
	return whole
}

// TestFiefViewsSayAllThatIsSigned changes each part of each content in turn and checks that
// the words change with it (D-244).
func TestFiefViewsSayAllThatIsSigned(t *testing.T) {
	t.Parallel()
	with := func(more map[string]any) map[string]any {
		out := map[string]any{
			"Fief": "fief-2", "Agent": "agent-2", "Sleeve": "sleeve-2", "Account": "account-2",
			"Thesis.ID": "00000000000000a2", "Thesis.Version": 4, "Thesis.SHA256": strings.Repeat("0b", 32),
		}
		maps.Copy(out, more)
		return out
	}
	checkEveryPartSaid(t, approvals.KindLeaseChange, signedLeaseChange(), with(map[string]any{
		"From.Amount": "5000.01", "From.Currency": "EUR", "To.Amount": "6000.01", "To.Currency": "EUR",
		"Mode": "autotrade", "Gains": "sweep", "Ceiling.Amount": "9000.01", "Ceiling.Currency": "EUR",
	}))
	checkEveryPartSaid(t, approvals.KindModeChange, signedModeChange(), with(map[string]any{
		"From": "manual", "To": "draft_only", "Gains": "compound", "Lease.Amount": "900000", "Lease.Currency": "EUR",
	}), "Ceiling.Amount", "Ceiling.Currency")
	checkEveryPartSaid(t, approvals.KindModeChange, signedCompounding(), with(map[string]any{
		"From": "manual", "To": "draft_only", "Gains": "sweep", "Ceiling.Amount": "900000", "Ceiling.Currency": "EUR",
	}), "Lease.Amount", "Lease.Currency")
	whole := signedNewFief()
	said, _ := wordsOf(t, approvals.KindNewFief, whole)
	checkEveryPartSaid(t, approvals.KindNewFief, whole, with(map[string]any{
		"Lease.Amount": "5000.01", "Lease.Currency": "EUR", "Mode": "autotrade", "Gains": "sweep", "DrawdownLimit": "20.5",
		"Plugin.UID": "uid-2", "Plugin.Image": `"registry.example/agent:2"`, "Plugin.Installed": "2026-10-01T09:00:01Z", "RuleSet": signedRuleSet("max_intents=8"),
		"Ceiling.Amount": "9000.01", "Ceiling.Currency": "EUR",
	}))
	whole.Gains, whole.Ceiling = "sweep", nil
	if words, ok := wordsOf(t, approvals.KindNewFief, whole); !ok || reflect.DeepEqual(words, said) {
		t.Errorf("the view says the same of a fief that sweeps its gains (%v)", ok)
	}
}

// TestFiefViewsRefuseWhatTheyDontKnow checks that a mode or a gains setting the view has no
// words for, or a ceiling that goes with none, can't be approved.
func TestFiefViewsRefuseWhatTheyDontKnow(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*approvals.NewFief){
		"another mode":              func(f *approvals.NewFief) { f.Mode = "yolo" },
		"another gains setting":     func(f *approvals.NewFief) { f.Gains = "reinvest" },
		"a ceiling while it sweeps": func(f *approvals.NewFief) { f.Gains = "sweep" },
		"no ceiling":                func(f *approvals.NewFief) { f.Ceiling = nil },
	} {
		f := signedNewFief()
		edit(&f)
		if words, ok := wordsOf(t, approvals.KindNewFief, f); ok {
			t.Errorf("with %s the view says %+v", name, words)
		}
	}
	for _, c := range []approvals.ModeChange{{From: "yolo", To: "autotrade"}, {From: "manual", To: "yolo"}} {
		m := signedModeChange()
		m.From, m.To = c.From, c.To
		if words, ok := wordsOf(t, approvals.KindModeChange, m); ok {
			t.Errorf("from %s to %s the view says %+v", c.From, c.To, words)
		}
	}
}

// TestFiefApprovalOnItsPage checks that the UI takes the views and shows a lease change with
// all of it, ready to be approved.
func TestFiefApprovalOnItsPage(t *testing.T) {
	t.Parallel()
	content, err := approvals.Encode(signedLeaseChange())
	if err != nil {
		t.Fatal(err)
	}
	r := askedFor(waitingID, string(content))
	r.Approval.Kind, r.Approval.Subject, r.Approval.ContentFormat = approvals.KindLeaseChange, "fief-1", approvals.FormatLeaseChange
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{r}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Change the lease of a fief", "fief-1", "agent-1", "sleeve-1", "00000000000000a1, version 3", strings.Repeat("0a", 32), "account-1", "5000 PLN", "6000 PLN", "Approve-each", "up to 9000 PLN", "Approve with your passkey")
}

// TestModeChangeSaysTheMoney checks that a move to a more autonomous mode says how much
// money the agent then has: its lease, or how far its gains may raise it.
func TestModeChangeSaysTheMoney(t *testing.T) {
	t.Parallel()
	for want, c := range map[string]approvals.ModeChange{"The lease of 5000 PLN": signedModeChange(), "Up to 9000 PLN": signedCompounding()} {
		words, ok := wordsOf(t, approvals.KindModeChange, c)
		if !ok || !slices.ContainsFunc(words.Facts, func(f ApprovalFact) bool { return f.Label == "Money it is about" && strings.HasPrefix(f.Value, want) }) {
			t.Errorf("the view says %+v, want %q", words.Facts, want)
		}
	}
}

// TestInstallIsSaidToOutliveAnUpgrade checks that the pages of a new fief and of a reapproval
// say that an upgrade of the agent's plugin keeps the fief, since the image they show is
// compared only until the approval is taken.
func TestInstallIsSaidToOutliveAnUpgrade(t *testing.T) {
	t.Parallel()
	p, thesis := signedPlugin(), signedThesis()
	facts, err := leasedFacts("agent-1", &p, "sleeve-1", "Thesis", &thesis, "account-1")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(facts, func(f ApprovalFact) bool {
		return f.Label == "Agent installed" && strings.Contains(f.Value, "The image is the version that runs now. An upgrade of this one, also one that waits for its grant now, can change it later, and it keeps the fief")
	}) {
		t.Errorf("the facts %v don't say what an upgrade does", facts)
	}
}
