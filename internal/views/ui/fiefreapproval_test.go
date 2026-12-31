package ui

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// signedReapproval has something in every part, with one order and one fill settled by
// hand.
func signedReapproval() approvals.Reapproval {
	pln := func(n string) *approvals.Amount { return &approvals.Amount{Amount: n, Currency: "PLN"} }
	return approvals.Reapproval{
		Fief: "fief-1", Agent: "agent-1", Plugin: signedPlugin(), Sleeve: "sleeve-1", Thesis: signedThesis(), Account: "account-1",
		Suspension: approvals.Suspension{Cause: "reconciliation_mismatch", Change: 14, Breaches: 2, Differences: 1, Kills: 7, Compared: "2026-10-31T08:30:00Z", Standing: []approvals.Difference{
			{Kind: "missing_units", Intent: `"buy-3"`, Order: `"order-3"`, ISIN: "PL0000000004", Symbol: `"EEE"`, Currency: "PLN", Short: "1", Units: "5", Limit: pln("99")},
		}},
		Lease: *pln("5000"),
		Was:   approvals.Autonomy{Mode: "autotrade", Gains: "compound", Ceiling: pln("9000"), DrawdownLimit: "20"},
		To:    approvals.Autonomy{Mode: "approve_each", Gains: "compound", Ceiling: pln("8000"), DrawdownLimit: "30"},
		Worth: approvals.Worth{Oldest: "2026-10-30", Peak: *pln("5600"), Value: *pln("4900"), Fall: "12.5"},
		TopUp: pln("250"), RestoreExitReserve: true, Rules: approvals.Rules{Now: signedRuleSet(""), Change: "fiefs.rule-change.v1\nseen=3\n" + signedRuleSet("max_intents=8")},
		SettledOrders: []approvals.SettledOrder{{
			Intent: approvals.Quote("buy-1\nMode: manual"), Side: "buy", ISIN: "PL0000000001", Symbol: `"AAA"`, Units: "5", Filled: "3", Limit: *pln("100"),
		}},
		AnsweredFills: []approvals.AnsweredFill{{
			Fill: `"exec-7"`, Order: `"order-8"`, Account: `"account-9"`, Side: "sell", ISIN: "PL0000000002", Symbol: `"BBB"`, Units: "2", Price: *pln("101"),
		}},
	}
}

// TestReapprovalSaysAllThatIsSigned changes each part of a reapproval in turn, those of its
// orders and fills too, and checks that the words change with it (D-244, D-270).
func TestReapprovalSaysAllThatIsSigned(t *testing.T) {
	t.Parallel()
	checkEveryPartSaid(t, approvals.KindReapproval, signedReapproval(), map[string]any{
		"Fief": "fief-2", "Agent": "agent-2", "Sleeve": "sleeve-2", "Account": "account-2",
		"Plugin.UID": "uid-2", "Plugin.Image": `"registry.example/agent:2"`, "Plugin.Installed": "2026-10-01T09:00:01Z",
		"Thesis.ID": "00000000000000a2", "Thesis.Version": 4, "Thesis.SHA256": strings.Repeat("0b", 32),
		"Suspension.Cause": "kill", "Suspension.Change": int64(15), "Suspension.Breaches": 3, "Suspension.Differences": 0, "Suspension.Kills": 8,
		"Suspension.Standing.Kind": "overbooked", "Suspension.Standing.Intent": `"buy-4"`, "Suspension.Standing.Order": `"order-4"`, "Suspension.Standing.ISIN": "PL0000000005",
		"Suspension.Standing.Symbol": `"FFF"`, "Suspension.Standing.Currency": "EUR", "Suspension.Standing.Short": "-1", "Suspension.Standing.Units": "6",
		"Suspension.Standing.Limit.Amount": "98", "Suspension.Standing.Limit.Currency": "EUR", "Suspension.Compared": "2026-10-31T08:30:01Z",
		"Lease.Amount": "5001", "Lease.Currency": "EUR",
		"Was.Mode": "manual", "Was.Gains": "sweep", "Was.Ceiling.Amount": "9001", "Was.Ceiling.Currency": "EUR", "Was.DrawdownLimit": "21",
		"To.Mode": "autotrade", "To.Gains": "sweep", "To.Ceiling.Amount": "8001", "To.Ceiling.Currency": "EUR", "To.DrawdownLimit": "31",
		"Worth.Oldest": "2026-10-29", "Worth.Peak.Amount": "5601", "Worth.Peak.Currency": "EUR", "Worth.Value.Amount": "4901", "Worth.Value.Currency": "EUR", "Worth.Fall": "12.6",
		"TopUp.Amount": "251", "TopUp.Currency": "EUR", "RestoreExitReserve": false,
		"Rules.Now": signedRuleSet("max_intents=9"), "Rules.Change": "fiefs.rule-change.v1\nseen=4\n" + signedRuleSet("max_intents=8"),
		"SettledOrders.Intent": `"buy-2"`, "SettledOrders.Side": "sell", "SettledOrders.ISIN": "PL0000000003", "SettledOrders.Symbol": `"CCC"`,
		"SettledOrders.Units": "6", "SettledOrders.Filled": "4", "SettledOrders.Limit.Amount": "102", "SettledOrders.Limit.Currency": "EUR",
		"AnsweredFills.Fill": `"exec-6"`, "AnsweredFills.Order": `"order-6"`, "AnsweredFills.Account": `"account-6"`, "AnsweredFills.Side": "", "AnsweredFills.ISIN": "",
		"AnsweredFills.Symbol": `"DDD"`, "AnsweredFills.Units": "3", "AnsweredFills.Price.Amount": "103", "AnsweredFills.Price.Currency": "EUR",
	})
}

// TestReapprovalNamesEveryOne checks that each of several orders and fills is said, and that
// none is said to be none.
func TestReapprovalNamesEveryOne(t *testing.T) {
	t.Parallel()
	r := signedReapproval()
	second := r.SettledOrders[0]
	second.Intent = `"buy-2"`
	r.SettledOrders = append(r.SettledOrders, second)
	words, ok := wordsOf(t, approvals.KindReapproval, r)
	if !ok {
		t.Fatal("the view can't read it")
	}
	for _, name := range []string{`"buy-1\nMode: manual"`, `"buy-2"`, `"exec-7"`} {
		if n := len(slices.DeleteFunc(slices.Clone(words.Facts), func(f ApprovalFact) bool { return !strings.Contains(f.Value, name) })); n != 1 {
			t.Errorf("%d facts name %s, want 1", n, name)
		}
	}
	r.SettledOrders, r.AnsweredFills, r.TopUp = []approvals.SettledOrder{}, []approvals.AnsweredFill{}, nil
	words, ok = wordsOf(t, approvals.KindReapproval, r)
	if !ok || !slices.Contains(words.Facts, ApprovalFact{"Settled by hand", "Nothing"}) || !slices.Contains(words.Facts, ApprovalFact{"Top-up", "None"}) {
		t.Errorf("with nothing settled the view says %+v", words.Facts)
	}
}

// TestReapprovalRefusesWhatItDoesntKnow checks that a cause, a mode or a gains setting that
// the view has no words for can't be approved.
func TestReapprovalRefusesWhatItDoesntKnow(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*approvals.Reapproval){
		"another cause":              func(r *approvals.Reapproval) { r.Suspension.Cause = "weather" },
		"another mode before":        func(r *approvals.Reapproval) { r.Was.Mode = "yolo" },
		"another mode":               func(r *approvals.Reapproval) { r.To.Mode = "yolo" },
		"another gains setting":      func(r *approvals.Reapproval) { r.To.Gains = "reinvest" },
		"a ceiling while it sweeps":  func(r *approvals.Reapproval) { r.To.Gains = "sweep" },
		"no ceiling while it did it": func(r *approvals.Reapproval) { r.Was.Ceiling = nil },
	} {
		r := signedReapproval()
		edit(&r)
		if words, ok := wordsOf(t, approvals.KindReapproval, r); ok {
			t.Errorf("with %s the view says %+v", name, words)
		}
	}
	for _, cause := range []string{"kill", "lease_breach", "drawdown_limit"} {
		r := signedReapproval()
		r.Suspension.Cause = cause
		if _, ok := wordsOf(t, approvals.KindReapproval, r); !ok {
			t.Errorf("the view has no words for %s", cause)
		}
	}
}

// TestReapprovalOnItsPage checks that the page of a reapproval says why the fief is
// suspended, what it was worth and when, and each order and fill, and that a text of the
// agent's stays inside its quotation marks.
func TestReapprovalOnItsPage(t *testing.T) {
	t.Parallel()
	h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
	h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{reapprovalRequest(waitingID)}
	rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, "Make a suspended fief active again", "the broker&#39;s report didn&#39;t match", "Approve-each", "Before: Autotrade", "30% below its highest value",
		"Worth when you were asked", "4900 PLN, which is 12.5% below its highest value, 5600 PLN", "the close of 2026-10-30", "everything so far: 7",
		"Still differs from the broker", "holds less of an instrument than its fiefs do", "The broker has 1 PLN less than the books", "Up to 250 PLN",
		"Version 3 of them, which you saw", "At most 8 orders in 1 hour. Before: At most 7 orders in 1 hour",
		"Buy 5 units of PL0000000001", "at a limit of 100 PLN", "settled with 3 units filled", `&#34;buy-1\nMode: manual&#34;`, "Sell 2 units of PL0000000002", "Approve with your passkey")
}

// TestRefusedRequestSaysWhy checks that the page of a request that a rule refused says what
// that means and what to do, and names a rule it has no words for all the same (D-277).
func TestRefusedRequestSaysWhy(t *testing.T) {
	t.Parallel()
	for rule, says := range map[string]string{
		"changed_since": "what you settled by hand", "kept_fill": "that the fief&#39;s books lack", "drawdown_limit": "with a wider limit",
		"too_much_by_hand": "What is left is to revoke the fief", "test.rule": "",
	} {
		r := inState(reapprovalRequest(waitingID), identityv1.ApprovalState_APPROVAL_STATE_REFUSED)
		r.Approval.RefusedByRule = rule
		h := newHarnessWith(t, nil, func(c *Config) { c.ApprovalViews, c.Now = FiefApprovalViews(), approvalsNow })
		h.approvals.served, h.approvals.requests = true, []*identityv1.GetApprovalResponse{r}
		rec := h.serve(t, withSession(request(http.MethodGet, "/inbox/approvals/"+waitingID, ""), ownerSession))
		wantStatus(t, rec, http.StatusOK)
		wantBody(t, rec, rule)
		if body := rec.Body.String(); strings.Contains(body, "<dt>Why</dt>") != (says != "") || !strings.Contains(body, says) {
			t.Errorf("%s: the page doesn't say %q", rule, says)
		}
	}
}

// comparedAt is when the books of the tests' fief were compared.
const comparedAt = "2026-10-31T08:30:00Z"

// standingWords returns when the books were compared and what still differs, in words.
func standingWords(t *testing.T, compared string, standing ...approvals.Difference) [2]string {
	t.Helper()
	facts, err := standingFacts(&approvals.Suspension{Compared: compared, Standing: standing})
	if err != nil || len(facts) != 2 {
		t.Fatalf("%+v in words: %+v, %v", standing, facts, err)
	}
	return [2]string{facts[0].Value, facts[1].Value}
}

// TestStandingDifferencesInWords checks that every kind of difference a fief can have is in
// words of its own, and that a figure is said only where there is one.
func TestStandingDifferencesInWords(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, kind := range approvals.DifferenceKinds() {
		d := approvals.Difference{Kind: kind, Intent: `""`, Order: `""`, Symbol: `""`}
		words := standingWords(t, comparedAt, d)[1]
		d.Short = "2.5"
		says := standingWords(t, comparedAt, d)[1]
		if seen[words] || strings.Contains(words, "units less") || strings.Contains(words, `""`) || says != words+". The broker has 2.5 units less than the books" {
			t.Errorf("%s: %q, and with a figure %q", kind, words, says)
		}
		seen[words] = true
	}
}

// TestComparisonInWords checks that the owner reads when the books were compared, or that
// they never were, and by how much or in which order they differ.
func TestComparisonInWords(t *testing.T) {
	t.Parallel()
	const full = "In full on 2026-10-31 08:30:00 UTC, the last time before you were asked"
	cash := approvals.Difference{Kind: "missing_cash", Intent: `""`, Order: `""`, Symbol: `""`, Currency: "PLN", Short: "-3"}
	order := approvals.Difference{Kind: "other_terms", Intent: `""`, Order: `""`, Symbol: `""`, Units: "5", Limit: &approvals.Amount{Amount: "99", Currency: "PLN"}}
	for name, tt := range map[string]struct{ says, want [2]string }{
		"cash":                 {standingWords(t, comparedAt, cash), [2]string{full, "The account has less cash than its fiefs still have to spend. The broker has 3 PLN more than the books"}},
		"an order":             {standingWords(t, comparedAt, order), [2]string{full, "An order isn't at the broker what was sent. Sent for 5 units. Sent with a limit of 99 PLN"}},
		"nothing":              {standingWords(t, comparedAt), [2]string{full, "Nothing, as of that comparison"}},
		"no comparison at all": {standingWords(t, ""), [2]string{"Never in full", "Not known, since no comparison was ever complete"}},
	} {
		if tt.says != tt.want {
			t.Errorf("%s: %q, want %q", name, tt.says, tt.want)
		}
	}
}

// TestWorthOfNothingHeld checks that a value with no price behind it says so.
func TestWorthOfNothingHeld(t *testing.T) {
	t.Parallel()
	r := signedReapproval()
	r.Worth.Oldest = ""
	if says := worthFact(&r.Worth).Value; !strings.Contains(says, "no price is behind it") || strings.Contains(says, "close of") {
		t.Errorf("a fief that holds nothing: %q", says)
	}
}

// TestAgentThatIsntThereIsSaid checks the words for a request that the fief's agent keeps from
// being taken, for good or for now.
func TestAgentThatIsntThereIsSaid(t *testing.T) {
	t.Parallel()
	for _, rule := range []string{"agent_installed", "agent_replaced"} {
		if says := refusedWords(rule); !strings.Contains(says, "Nothing was done") || !strings.Contains(says, "agent") {
			t.Errorf("refused as %s: %q", rule, says)
		}
	}
	if says := refusedWords("agent_replaced"); !strings.Contains(says, "If the fief is active, kill the agent, clear the kill, and make the fief active again") {
		t.Errorf("an active fief whose agent was replaced: %q, want what to do", says)
	}
	for reason, tt := range map[string]struct{ rule, says string }{
		"unknown": {"agent_installed", "which agents are installed"}, "not_running": {"agent_installed", "no version of it runs now"}, "off": {"agents", "agents are off"}, "not_enforced": {"agents", "agents run only on a core that asks SpiceDB for permissions (--authz=spicedb), and this one doesn't. Start it that way first."},
	} {
		says := notTakenWords(&identityv1.ApprovalNotTaken{Rule: tt.rule, Reason: reason})
		if !strings.Contains(says, tt.says) || !strings.Contains(says, "approve this request again") || strings.Contains(says, "“") {
			t.Errorf("not taken for %s, %s: %q", tt.rule, reason, says)
		}
	}
}
