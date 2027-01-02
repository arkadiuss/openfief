package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	identityv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/identity/v1"
)

// contractMethods returns every RPC of the contracts, by its procedure.
func contractMethods() map[string]protoreflect.MethodDescriptor {
	out := map[string]protoreflect.MethodDescriptor{}
	protoregistry.GlobalFiles.RangeFiles(func(f protoreflect.FileDescriptor) bool {
		if !strings.HasPrefix(string(f.Package()), "openfief.") {
			return true
		}
		for i := range f.Services().Len() {
			svc := f.Services().Get(i)
			for j := range svc.Methods().Len() {
				m := svc.Methods().Get(j)
				out["/"+string(svc.FullName())+"/"+string(m.Name())] = m
			}
		}
		return true
	})
	return out
}

// sweptCaller is a caller of the plugins' port: the token it presents as itself, and the session
// it hands in.
type sweptCaller struct{ bearer, session string }

// sweep calls procedure as caller with a request that says the origin, the session and what
// wellFormed gives it, and returns the code it is answered with, empty when it is answered.
func sweep(t *testing.T, srv sweptPort, procedure string, caller sweptCaller) string {
	t.Helper()
	m := contractMethods()[procedure]
	encoded, contentType := sweptRequest(t, procedure, m, caller), "application/json"
	if m.IsStreamingClient() {
		contentType = "application/connect+json"
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.url+procedure, bytes.NewReader(encoded))
	noErr(t, "the request", err)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Connect-Protocol-Version", "1")
	if caller.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+caller.bearer)
	}
	resp, err := srv.client.Do(req)
	noErr(t, "calling "+procedure, err)
	defer func() { noErr(t, "closing", resp.Body.Close()) }()
	answer, err := io.ReadAll(resp.Body)
	noErr(t, "reading the answer", err)
	if m.IsStreamingClient() && resp.StatusCode == http.StatusOK {
		return streamCode(t, answer)
	}
	if resp.StatusCode == http.StatusOK {
		return ""
	}
	var refused sweptError
	if json.Unmarshal(answer, &refused) != nil || refused.Code == "" {
		return resp.Status
	}
	if refused.Code == "invalid_argument" {
		return refused.Code + " " + refused.Message + " "
	}
	return refused.Code
}

// sweptPort is the port the sweep calls.
type sweptPort struct {
	client *http.Client
	url    string
}

// sweptError is how Connect says that a call failed.
type sweptError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// sweptRequest is the body of caller's call of procedure.
func sweptRequest(t *testing.T, procedure string, m protoreflect.MethodDescriptor, caller sweptCaller) []byte {
	t.Helper()
	body := map[string]any{}
	maps.Copy(body, wellFormed()[strings.TrimPrefix(procedure, "/openfief.")])
	if m.Input().Fields().ByName("origin") != nil {
		body["origin"] = localUI
	}
	if m.Input().Fields().ByName("session_token") != nil && caller.session != "" {
		body["sessionToken"] = caller.session
	}
	if !m.IsStreamingClient() {
		encoded, err := json.Marshal(body)
		noErr(t, "the request", err)
		return encoded
	}
	// A stream of one message, which says who sends it, behind a flag byte and its length.
	body["origin"], body["sessionToken"] = localUI, caller.session
	encoded, err := json.Marshal(map[string]any{"header": body})
	noErr(t, "the request", err)
	return append(binary.BigEndian.AppendUint32([]byte{0}, uint32(len(encoded))), encoded...) //nolint:gosec // a few bytes
}

// streamCode returns the code a stream's answer ends with.
func streamCode(t *testing.T, answer []byte) string {
	t.Helper()
	const prefix, endOfStream = 5, 2
	if len(answer) < prefix || answer[0] != endOfStream {
		return ""
	}
	var end struct {
		Error sweptError `json:"error"`
	}
	noErr(t, "the end of the stream", json.Unmarshal(answer[prefix:], &end))
	return end.Error.Code
}

// TestOnlyTheOwnerMayCall calls every RPC that is the owner's alone as everyone else: a viewer, a
// script token as the session and as the caller, a view plugin without a session, an agent and
// nobody. An RPC of the contracts that neither list below names fails it, as does a name that is
// no RPC.
func TestOnlyTheOwnerMayCall(t *testing.T) {
	t.Parallel()
	ownerOnly := ownerOnlyProcedures()
	everyRPCIsListed(t, ownerOnly, othersMayCall())
	if t.Failed() {
		return
	}
	s := startsASweep(t)
	for _, p := range ownerOnly {
		for name, caller := range s.callers {
			if got := sweep(t, s.port, p, caller); got != "unauthenticated" && got != "permission_denied" {
				t.Errorf("%s by %s is answered %q, want it refused", p, name, got)
			}
		}
	}
	s.refusesTheVisitorFiefChanges(t, ownerOnly)
	// The callers are still who they were: nobody was refused for a session or token that had ended.
	for procedure, name := range map[string]string{
		"/openfief.identity.v1.AuthService/WhoAmI":   "a viewer",
		"/openfief.views.v1.ReadService/ListSleeves": "a script token",
	} {
		if got := sweep(t, s.port, procedure, s.callers[name]); got != "" {
			t.Fatalf("%s by %s is answered %q after the sweep, so its refusals say nothing", procedure, name, got)
		}
	}
	// The same call by the owner gets further: what refused the others is who they are.
	for _, p := range ownerOnly {
		switch got := sweep(t, s.port, p, sweptCaller{uiCaller, s.owner()}); got {
		case "unauthenticated", "permission_denied", "unimplemented", "404 Not Found":
			t.Errorf("%s by the owner is answered %q, so the sweep says nothing of it", p, got)
		}
	}
}

// everyRPCIsListed fails for an RPC in neither list or in both, and for a name that is no RPC.
func everyRPCIsListed(t *testing.T, ownerOnly []string, others map[string]string) {
	t.Helper()
	all := contractMethods()
	for p := range all {
		if slices.Contains(ownerOnly, p) == (others[p] != "") {
			t.Errorf("%s has to be in exactly one of ownerOnlyProcedures and othersMayCall", p)
		}
	}
	for _, p := range ownerOnly {
		if all[p] == nil {
			t.Errorf("%s is listed as the owner's and is no RPC of the contracts", p)
		}
	}
	for p := range others {
		if all[p] == nil {
			t.Errorf("%s is listed as others' too and is no RPC of the contracts", p)
		}
	}
}

// sweptCore is a core with every owner service, the callers of the sweep, and a new session of the
// owner's for each call of theirs.
type sweptCore struct {
	port    sweptPort
	callers map[string]sweptCaller
	owner   func() string
	// visitor is a demo's, who reads some of what is the owner's alone and so is swept over
	// the fiefs' changes only.
	visitor sweptCaller
}

// refusesTheVisitorFiefChanges fails for an RPC of FiefChangeService that a demo's visitor
// gets past.
func (s *sweptCore) refusesTheVisitorFiefChanges(t *testing.T, ownerOnly []string) {
	t.Helper()
	for _, p := range ownerOnly {
		if !strings.HasPrefix(p, "/openfief.views.v1.FiefChangeService/") {
			continue
		}
		if got := sweep(t, s.port, p, s.visitor); got != "unauthenticated" && got != "permission_denied" {
			t.Errorf("%s by a demo's visitor is answered %q, want it refused", p, got)
		}
	}
}

// startsASweep serves the demo with trading on, with a viewer, a script token and an agent.
func startsASweep(t *testing.T) *sweptCore {
	t.Helper()
	const agentAccount = "system:serviceaccount:openfief:plugin-agent-1"
	agentBearer := issuedTo(agentAccount, time.Now())
	cl := viewCluster(t)
	_, err := cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace).Create(t.Context(),
		pluginOf("agent-1", "uid-one", time.Now().Add(-time.Hour), "agent"), metav1.CreateOptions{})
	noErr(t, "installing the agent", err)
	client, ok := cl.client.(*fake.Clientset)
	if !ok {
		t.Fatal("the cluster is no fake")
	}
	client.PrependReactor("create", "tokenreviews", reviewTokens(map[string]string{
		uiCaller: "system:serviceaccount:openfief:plugin-ui", agentBearer: agentAccount,
	}))

	dsn := emptyDatabase(t)
	code := enrollCode(t, enrollCmd(t, dsn))
	_, ports, pool := startCorePorts(t, dsn, cl, func(cfg *serveConfig) {
		// With trading and its approvals every owner service is mounted.
		cfg.Auth.DemoSessions = true
		cfg.Trading.Mode = tradingSimulated
		cfg.offerApprovals()
		noErr(t, "the trading's pools", cfg.Trading.open(t.Context(), dsn))
		t.Cleanup(cfg.Trading.Pools.Close)
	})
	waitForGrantCutover(t, pool)
	loadDemo(t, pool)
	// A demo's marker, without which nobody visits.
	for _, statement := range []string{
		`CREATE SCHEMA demo`, `CREATE TABLE demo.marker (demo boolean PRIMARY KEY CHECK (demo), seed text NOT NULL, loaded_on date NOT NULL)`,
		`INSERT INTO demo.marker VALUES (true, '1', '2026-10-28')`,
	} {
		_, marked := pool.Exec(t.Context(), statement)
		noErr(t, "marking the demo", marked)
	}
	auth := authClient(ports.plugin.URL, ports.plugin.Client(), uiCaller)
	key := passkeyEnroll(t, auth, code)
	owner := passkeyLogin(t, auth, key)
	_, viewer := viewerEnroll(t, auth, inviteAlice(t, auth, key, owner))
	visitor, err := auth.CreateDemoSession(t.Context(), connect.NewRequest(&identityv1.CreateDemoSessionRequest{Origin: localUI}))
	noErr(t, "a demo's visitor", err)
	issued, err := auth.CreateScriptToken(t.Context(), connect.NewRequest(&identityv1.CreateScriptTokenRequest{Origin: localUI, SessionToken: owner, Name: "nightly"}))
	noErr(t, "issuing a script token", err)
	script := issued.Msg.GetSecret()

	return &sweptCore{
		visitor: sweptCaller{uiCaller, visitor.Msg.GetSessionToken()},
		port:    sweptPort{ports.plugin.Client(), ports.plugin.URL},
		owner:   func() string { return passkeyLogin(t, auth, key) },
		callers: map[string]sweptCaller{
			"a viewer":                    {uiCaller, viewer.GetSessionToken()},
			"a script token as a session": {uiCaller, script},
			"a script token":              {script, ""},
			"a view plugin":               {uiCaller, ""},
			"an agent":                    {agentBearer, ""},
			"nobody":                      {},
		},
	}
}

// proceduresOf returns the procedures of the methods named for each service, without "openfief.".
func proceduresOf(services map[string]string) []string {
	var out []string
	for service, methods := range services {
		for m := range strings.FieldsSeq(methods) {
			out = append(out, "/openfief."+service+"/"+m)
		}
	}
	slices.Sort(out)
	return out
}

// ownerOnlyProcedures are the RPCs that the owner alone may call.
func ownerOnlyProcedures() []string {
	return proceduresOf(map[string]string{
		"attention.v1.AttentionService": "AcknowledgeAttentionItem ResolveAttentionItem",
		"identity.v1.ApprovalService":   "ListApprovals GetApproval BeginApproval FinishApproval DenyApproval WithdrawApproval",
		"identity.v1.AuthService": "ListPasskeys RemovePasskey CreateScriptToken ListScriptTokens RevokeScriptToken " +
			"CreateEnrollmentLink BeginPasskeyCheck FinishPasskeyCheck SignOutEverywhere " +
			"ListAuditEntries CreateGrant RevokeGrant ListGrants UpdateGrants ListViewPlugins " +
			"InviteViewer ListInvites CancelInvite ListPeople RevokePerson BeginPasskeyEnrollment " +
			"SignPasskeyEnrollment FinishPasskeyEnrollment BeginEnrollmentLink FinishEnrollmentLink " +
			"ListEnrollmentLinks CancelEnrollmentLink",
		"ingest.v1.AccountService": "CreateAccount UpdateAccount BindAccount ListBrokerAccounts DeleteAccount " +
			"RemapBrokerAccount",
		"ingest.v1.BondLotService":        "AddBondLot ReadBondLots AddBondLots DeleteBondLot",
		"ingest.v1.StatementService":      "UploadStatement ListStatementAccounts",
		"ingest.v1.SyncService":           "RetrySync",
		"ingest.v1.TickerService":         "ListPendingTickers ConfirmTicker ListConfirmedTickers CorrectTicker",
		"ledger.v1.CashCheckpointService": "RecordCashCheckpoint BookCashDifference",
		"ledger.v1.InstrumentService":     "RenameInstrument",
		"ledger.v1.TransferService":       "ConfirmTransfer RejectTransfer",
		"models.v1.ModelSettingsService": "GetModelSettings ListModelProviders SetAgentsEnabled SetFeatureEnabled SetOpinionsEnabled " +
			"SetRoute SetTierModels",
		"portfolio.v1.MaintainerService":     "GetMaintainer AskMaintainer GetProposal ApplyProposal DismissProposal",
		"portfolio.v1.ModelPortfolioService": "GetModelPortfolio SaveModelPortfolio",
		"portfolio.v1.SleeveService":         "AddSleeveKind RenameSleeveKind AddSleeve UpdateSleeve DeleteSleeve DeleteSleeveKind",
		"thesis.v1.ThesisService":            "SaveThesis EditThesis GetThesis ListTheses",
		"valuation.v1.MarketDataService":     "ListSourceRankings SetSourceRanking ListSeriesSources SetSeriesSource SetGapThreshold",
		"valuation.v1.PriceCheckService":     "SetPriceCheckThreshold AcknowledgePriceCheck",
		"valuation.v1.SettingsService": "GetOwnerSettings SetNumberFormat SetMarginalRate SetExemptionClass SetEarlyRedemptionFee " +
			"SetChartStart SetClientEvents",
		"views.v1.FiefChangeService": "GetFiefChoices ProposeFief AskFiefApproval RejectFief TakeBackFiefApproval ChangeFiefLease " +
			"ChangeFiefMode ChangeFiefRules ChangeFiefSettings AskFiefReapproval BeginFiefRevocation " +
			"RevokeFief CloseFief GetFiefWakeSettings SetFiefWakeSettings",
		"views.v1.FiefService": "GetFiefWaiting",
		"views.v1.KillService": "ListKills PreviewKill BeginKill Kill AskKillClear",
		"views.v1.SaleService": "PreviewSale BeginSale Sell CancelSale",
	})
}

// othersMayCall are the RPCs that someone besides the owner calls, each with who and why.
func othersMayCall() map[string]string {
	out := map[string]string{}
	for why, services := range map[string]map[string]string{
		"the core calls it, and serves it to nobody": {
			"agent.v1.AgentService":          "Wake Stop",
			"connector.v1.ConnectorService":  "Sync ImportFile ImportBondLots LookupInstruments LookupQuote",
			"models.v1.ModelProviderService": "Describe ListModels Generate",
		},
		"an agent calls it": {
			"agent.v1.AgentToolsService": "GetWake GetFief GetThesis ListPrices SubmitIntent GetIntent ListIntents WithdrawIntent WriteReview",
		},
		"every reader reads what it is granted": {
			"views.v1.FiefService": "HasFiefs ListFiefs GetFief ListFiefOrders ListFiefHistory ListFiefWakes GetFiefWake",
			"views.v1.ReadService": "ListSleeves ListSleeveKinds GetSettings ListYearlyTaxes ListAccounts ListConnectorBindings " +
				"GetAccount ListTransactions ListHoldings ListLots ListCash ListAssertionChecks " +
				"ListAccountValuations GetValuationStatus ListValuationTotals ListValuationStatuses " +
				"ListPriceChecks GetAllocation GetPerformance GetPeriodChange ListTransfers " +
				"GetModelPortfolio ListPlugins ListAttentionItems ListActivity ListSyncStatuses " +
				"ListSyncAttempts GetInstrument ListInstrumentPrices GetMarketQuote ListInstrumentHoldings " +
				"ListInstrumentTransactions",
		},
		"anyone signs in with it": {
			"identity.v1.AuthService": "GetLoginMethods BeginRegistration FinishRegistration BeginLogin FinishLogin " +
				"CreateDemoSession",
		},
		"any person's session asks about itself or ends itself": {
			"identity.v1.AuthService": "WhoAmI Logout",
		},
		"the sign-in page reads it before any person has signed in": {
			"valuation.v1.SettingsService": "GetClientEvents",
		},
		"a viewer asks the Ask box too, of what they may read": {
			"models.v1.AskModelService": "GetAskModel AskQuestion",
		},
	} {
		for _, p := range proceduresOf(services) {
			out[p] = why
		}
	}
	return out
}

// wellFormed are, for the RPCs that read their request before they ask who sent it, fields that
// get it past that reading. They name nothing there is.
func wellFormed() map[string]map[string]any {
	type fields = map[string]any
	settings := fields{"gains": "FIEF_GAINS_SWEEP", "drawdownLimitPercent": "10"}
	var (
		money      = fields{"amount": "100", "currency": "PLN"}
		instrument = fields{"isin": "PLDEMO000001", "symbol": "DEMO"}
		grant      = fields{"holderKind": "GRANT_HOLDER_KIND_PERSON", "holderId": "someone", "targetKind": "GRANT_TARGET_KIND_SLEEVE", "targetId": "a-sleeve"}
		rules      = fields{"instruments": []fields{instrument}, "mayBuy": true, "largestBuy": money, "bandPercent": "2", "minTurnover": money}
		conditions = fields{"accountId": "an-account", "mode": "FIEF_MODE_AUTOTRADE", "rules": rules, "settings": settings}
		ticker     = fields{"instance": "a-broker", "symbol": "DEMO", "isin": "PLDEMO000001", "currency": "PLN"}
		checkpoint = fields{"accountId": "an-account", "date": "2026-03-02", "currency": "PLN"}
		series     = fields{"accountId": "an-account", "series": "EDO0336", "purchaseDate": "2026-03-02"}
		signed     = fields{"ceremonyId": "a-ceremony", "credentialJson": "{}"}
		prices     = fields{"kind": "MARKET_DATA_KIND_PRICES"}
	)
	with := func(base, more fields) fields {
		out := maps.Clone(base)
		maps.Copy(out, more)
		return out
	}
	return map[string]fields{
		"identity.v1.AuthService/CreateGrant":                   grant,
		"identity.v1.AuthService/RevokeGrant":                   grant,
		"identity.v1.AuthService/UpdateGrants":                  {"holderKind": "GRANT_HOLDER_KIND_PERSON", "holderId": "someone", "add": []fields{{"kind": "GRANT_TARGET_KIND_SLEEVE", "id": "a-sleeve"}}},
		"ingest.v1.BondLotService/AddBondLot":                   {"accountId": "an-account", "lot": fields{"series": "EDO0336", "quantity": "1", "purchaseDate": "2026-03-02"}},
		"ingest.v1.BondLotService/DeleteBondLot":                series,
		"ingest.v1.TickerService/ConfirmTicker":                 ticker,
		"ingest.v1.TickerService/CorrectTicker":                 ticker,
		"ledger.v1.CashCheckpointService/BookCashDifference":    checkpoint,
		"ledger.v1.CashCheckpointService/RecordCashCheckpoint":  with(checkpoint, fields{"amount": "1"}),
		"ledger.v1.InstrumentService/RenameInstrument":          {"isin": "PLDEMO000001", "name": "Demo"},
		"valuation.v1.MarketDataService/SetGapThreshold":        with(prices, fields{"days": 5}),
		"valuation.v1.MarketDataService/SetSeriesSource":        with(prices, fields{"key": "PLDEMO000001", "source": "stooq"}),
		"valuation.v1.MarketDataService/SetSourceRanking":       with(prices, fields{"sources": []string{"stooq"}}),
		"valuation.v1.PriceCheckService/AcknowledgePriceCheck":  {"isin": "PLDEMO000001", "symbol": "DEMO", "date": "2026-03-02", "source": "stooq"},
		"valuation.v1.PriceCheckService/SetPriceCheckThreshold": {"isin": "PLDEMO000001", "symbol": "DEMO", "threshold": "5"},
		"valuation.v1.SettingsService/SetMarginalRate":          {"rate": "19"},
		"valuation.v1.SettingsService/SetNumberFormat":          {"key": "space-comma"},
		"views.v1.FiefChangeService/AskFiefApproval":            {"fiefId": "a-fief", "conditions": conditions},
		"views.v1.FiefChangeService/AskFiefReapproval":          {"fiefId": "a-fief", "mode": "FIEF_MODE_MANUAL", "drawdownLimitPercent": "10"},
		"views.v1.FiefChangeService/ChangeFiefLease":            {"fiefId": "a-fief", "lease": money},
		"views.v1.FiefChangeService/ChangeFiefMode":             {"fiefId": "a-fief", "mode": "FIEF_MODE_MANUAL"},
		"views.v1.FiefChangeService/ChangeFiefRules":            {"fiefId": "a-fief", "rules": rules},
		"views.v1.FiefChangeService/ChangeFiefSettings":         {"fiefId": "a-fief", "settings": settings, "seen": settings},
		"views.v1.FiefChangeService/ProposeFief":                {"fiefId": "a-fief", "agentId": "an-agent", "sleeveId": "a-sleeve", "thesisId": "a-thesis", "lease": money, "conditions": conditions},
		"views.v1.FiefChangeService/RevokeFief":                 signed,
		"views.v1.FiefChangeService/SetFiefWakeSettings":        {"fiefId": "a-fief", "eventWakesADay": 1},
		"views.v1.SaleService/Sell":                             signed,
		"views.v1.SaleService/BeginSale":                        {"belowPercent": "2", "holdings": []fields{{"fiefId": "a-fief", "instrument": instrument, "quantity": "1", "pricing": "SALE_PRICING_PERCENT"}}},
	}
}
