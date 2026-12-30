package main

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	"github.com/arkadiuss/openfief/internal/ingest/delivery"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/ingest/treasurybonds"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	viewanswer "github.com/arkadiuss/openfief/internal/views/app/answer"
	attentionv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/attention/v1"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	ingestv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/ingest/v1"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// errOutage is what an indexConnector that died answers.
var errOutage = errors.New("synthetic outage")

// indexConnector is bondsConnector whose sync delivers index readings as the
// treasury-bonds plugin's does, a few years of CPI each time (D-104), from
// synthetic sources that have them all, as of coreNow's date.
type indexConnector struct {
	bondsConnector

	// dies, when positive, is after how many syncs every other one fails.
	dies int

	mu    sync.Mutex
	syncs int
}

func (c *indexConnector) Sync(ctx context.Context, req *connect.Request[connectorv1.SyncRequest]) (*connect.Response[connectorv1.SyncResponse], error) {
	c.mu.Lock()
	c.syncs++
	dead := c.dies > 0 && c.syncs > c.dies
	c.mu.Unlock()
	if dead {
		return nil, refused(errOutage)
	}
	today, err := kernel.ParseDate("2026-10-28")
	if err != nil {
		return nil, refused(err)
	}
	indices := treasurybonds.IndexSync{CPI: flatCPI{}, Rates: flatRate{}, Start: treasurybonds.DefaultIndexStart(today)}
	index, err := indices.Readings(ctx, req.Msg.GetWatermark(), today)
	if err != nil {
		return nil, refused(err)
	}
	msgs, err := delivery.IndexReadings(index.Readings)
	if err != nil {
		return nil, refused(err)
	}
	return connect.NewResponse(&connectorv1.SyncResponse{
		Delivery:  &connectorv1.Delivery{BatchId: req.Msg.GetBatchId(), Institution: string(treasurybonds.Institution), IndexReadings: msgs},
		Watermark: index.Watermark, More: index.More,
	}), nil
}

// flatCPI is GUS with a synthetic CPI of 2.5% for every month through
// September 2026.
type flatCPI struct{}

func (flatCPI) CPI(_ context.Context, year int) ([]valuation.IndexReading, error) {
	var out []valuation.IndexReading
	for m := time.January; m <= time.December && (year < 2026 || m <= time.September); m++ {
		out = append(out, valuation.IndexReading{Kind: valuation.CPI, Year: year, Month: m, Value: kernel.NewDecimal(25, -3), Source: "synthetic"})
	}
	return out, nil
}

// flatRate is NBP with one synthetic reference rate since 2010.
type flatRate struct{}

func (flatRate) ReferenceRates(context.Context) ([]pl.RateChange, error) {
	from, err := kernel.ParseDate("2010-01-01")
	if err != nil {
		return nil, fmt.Errorf("flatRate: %w", err)
	}
	return []pl.RateChange{{From: from, Rate: kernel.NewDecimal(4, -2)}}, nil
}

// TestFreshInstallCatchesUp checks what the owner of a fresh install sees
// who holds an EDO0932 lot bought on 2022-09-01, whose second year needs the
// CPI of July 2023, and a newer lot: one due sync of the treasury-bonds
// instance brings the CPI of all its years in several batches, after which
// the account is valued through today. While it catches up, the account's
// status names the reading the older lot waits for, and the Inbox says
// in one item that market data is still loading, which stays acknowledged
// through each batch and clears by itself.
func TestFreshInstallCatchesUp(t *testing.T) {
	t.Parallel()
	conn := &indexConnector{}
	srv, session, scheduler, _ := freshInstall(t, conn)

	inbox := attentionClient(srv, uiCaller)
	var waited []*viewsv1.ValuationStatus
	look := func() {
		waited = append(waited, revalued(t, srv, session))
		if gap := gapItem(t, srv, session); gap.GetState() == viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN {
			if _, err := inbox.AcknowledgeAttentionItem(t.Context(), connect.NewRequest(&attentionv1.AcknowledgeAttentionItemRequest{
				Origin: localUI, SessionToken: session, ItemId: gap.GetId(),
			})); err != nil {
				t.Errorf("AcknowledgeAttentionItem: %v", err)
			}
		}
		checkGap(t, srv, session, "while catching up", "Market data is still loading", "RAISED", "ACKNOWLEDGED")
	}
	scheduler.Pause = func(context.Context, time.Duration) { look() }
	if err := scheduler.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	scheduler.Wait()

	// Fourteen years of CPI, 2013 to 2026, four a sync.
	if conn.syncs != 4 || len(waited) != 3 {
		t.Fatalf("%d syncs with %d pauses, want 4 with 3", conn.syncs, len(waited))
	}
	// Two syncs brought 2013 to 2020.
	checkStatus(t, "while catching up", waited[1], "2023-08-31", "EDO0932 lacks index_reading cpi 2023-07 on 2023-09-01, loading true")
	checkStatus(t, "after one due sync", revalued(t, srv, session), "2026-10-28")
	checkGap(t, srv, session, "after one due sync", "Market data was still loading", "RAISED", "ACKNOWLEDGED", "CLEARED")
}

// freshInstall starts a core whose bond account, bound to conn as bonds-main,
// holds addLots' lots, revalued, and returns its server, the owner's session,
// the scheduler, which the test ticks, and the core.
func freshInstall(t *testing.T, conn *indexConnector) (*httptest.Server, string, *ingestapp.Scheduler, *core) {
	t.Helper()
	dsn := emptyDatabase(t)
	port := serveConnector(t, conn)
	code := enrollCode(t, enrollCmd(t, dsn))
	c, srv, _ := startCoreForUI(t, dsn, func(*serveConfig) {})
	ac := authClient(srv.URL, srv.Client(), uiCaller)
	session := passkeyLogin(t, ac, passkeyEnroll(t, ac, code))
	saveDemoRegistry(t, dsn)
	if _, err := connectorCmd(t, dsn, nil, "bind", "--instance=bonds-main", "--account="+string(demo.BondsAccount)); err != nil {
		t.Fatalf("connector bind: %v", err)
	}
	scheduler := schedulerOver(t, c, fakeCluster(t, port, "bonds-main"))
	addLots(t, srv, session)
	revalued(t, srv, session)
	return srv, session, scheduler, c
}

// TestCatchUpDies checks that the Inbox stops saying that market data is
// still loading soon after it stopped: the connector delivers two batches
// and then fails for good. After the third failure, which revalues nothing
// itself, the next run of the attention checks has the account revalued, and
// the same item, which the owner had acknowledged, opens again and says that
// market data stopped arriving.
func TestCatchUpDies(t *testing.T) {
	t.Parallel()
	srv, session, scheduler, c := freshInstall(t, &indexConnector{dies: 2})
	inbox := attentionClient(srv, uiCaller)
	look := func() { revalued(t, srv, session) }
	scheduler.Pause = func(context.Context, time.Duration) { look() }
	if err := scheduler.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	scheduler.Wait()
	if _, err := inbox.AcknowledgeAttentionItem(t.Context(), connect.NewRequest(&attentionv1.AcknowledgeAttentionItemRequest{
		Origin: localUI, SessionToken: session, ItemId: gapItem(t, srv, session).GetId(),
	})); err != nil {
		t.Fatalf("AcknowledgeAttentionItem: %v", err)
	}
	for failures := 1; failures <= ingest.KeepsFailingAttempts; failures++ {
		c.attention.tick(t.Context(), quiet())
		status := revalued(t, srv, session)
		if failures < ingest.KeepsFailingAttempts {
			checkGap(t, srv, session, fmt.Sprintf("after failure %d", failures), "Market data is still loading", "RAISED", "ACKNOWLEDGED")
			if _, err := scheduler.SyncNow(t.Context(), "bonds-main", 0); err == nil {
				t.Fatal("the dead connector synced")
			}
			continue
		}
		checkStatus(t, "after the last failure", status, "2023-08-31", "EDO0932 lacks index_reading cpi 2023-07 on 2023-09-01, loading false")
		checkGap(t, srv, session, "after the last failure", "Market data stopped arriving", "RAISED", "ACKNOWLEDGED", "CHANGED")
	}
}

// TestDeletedLotsClearTheirGap checks that the item about the CPI doesn't
// outlive the lots it is about: the connector dies while it loads, and the
// owner deletes both lots and keeps the account, which then reads no CPI.
func TestDeletedLotsClearTheirGap(t *testing.T) {
	t.Parallel()
	srv, session, scheduler, _ := freshInstall(t, &indexConnector{dies: 2})
	look := func() { revalued(t, srv, session) }
	scheduler.Pause = func(context.Context, time.Duration) { look() }
	if err := scheduler.Tick(t.Context()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	scheduler.Wait()
	checkGap(t, srv, session, "after the connector died", "Market data is still loading", "RAISED")
	lots := bondLotClient(srv, uiCaller)
	newer := edoRequest(session, string(demo.BondsAccount)).Msg.GetLot()
	for _, lot := range []*ingestv1.BondLot{{Series: "EDO0932", PurchaseDate: "2022-09-01"}, newer} {
		if _, err := lots.DeleteBondLot(t.Context(), connect.NewRequest(&ingestv1.DeleteBondLotRequest{
			Origin: localUI, SessionToken: session, AccountId: string(demo.BondsAccount), Series: lot.GetSeries(), PurchaseDate: lot.GetPurchaseDate(),
		})); err != nil {
			t.Fatalf("DeleteBondLot(%s): %v", lot.GetSeries(), err)
		}
	}
	look()
	checkGap(t, srv, session, "after both lots were deleted", "Market data was still loading", "RAISED", "CLEARED")
}

// checkStatus checks the day s says the account is valued through and what
// its holdings lack after it.
func checkStatus(t *testing.T, when string, s *viewsv1.ValuationStatus, through string, lacks ...string) {
	t.Helper()
	got := make([]string, 0, len(s.GetMissingInputs()))
	for _, m := range s.GetMissingInputs() {
		got = append(got, fmt.Sprintf("%s lacks %s %s %s on %s, loading %t", m.GetInstrument().GetSymbol(), m.GetReason(), m.GetIndex(), m.GetMonth(), m.GetDate(), m.GetLoading()))
	}
	if s.GetValuedThrough() != through || !slices.Equal(got, lacks) {
		t.Errorf("%s: valued through %s, missing %q; want %s, %q", when, s.GetValuedThrough(), got, through, lacks)
	}
}

// schedulerOver returns the core's scheduler over cl, which the test ticks
// itself, and lets the owner's entries reach cl's connectors.
func schedulerOver(t *testing.T, c *core, cl *cluster) *ingestapp.Scheduler {
	t.Helper()
	discovery := ingestkube.NewDiscovery(cl.dynamic, cl.client, cl.namespace, 0)
	if err := discovery.Start(t.Context()); err != nil {
		t.Fatalf("starting discovery: %v", err)
	}
	c.deps.entries.set(connectrpc.NewClient(connectrpc.H2CClient(), discovery.BaseURL, staticTokens{}))
	c.deps.entries.setDiscovery(discovery)
	return newScheduler(c.deps, cl, discovery, &syncConfig{
		Policy:  ingest.SyncPolicy{Interval: 6 * time.Hour, Jitter: time.Minute, RetryFirst: time.Minute, RetryMax: time.Hour},
		Timeout: time.Minute, Workers: 1, ServiceAccount: defaultServiceAccount,
	})
}

// addLots adds ten EDO0932 bonds bought on 2022-09-01 and the newer lot of
// edoRequest to the demo's bond account.
func addLots(t *testing.T, srv *httptest.Server, session string) {
	t.Helper()
	lots := bondLotClient(srv, uiCaller)
	older := edoRequest(session, string(demo.BondsAccount))
	older.Msg.Lot = &ingestv1.BondLot{
		Series: "EDO0932", Quantity: "10", PurchaseDate: "2022-09-01",
		FirstPeriodRatePercent: "5.00", MarginPercent: "1.00", EarlyRedemptionFeePln: "2.00",
	}
	for _, req := range []*connect.Request[ingestv1.AddBondLotRequest]{older, edoRequest(session, string(demo.BondsAccount))} {
		if got, err := lots.AddBondLot(t.Context(), req); err != nil || got.Msg.GetNew() != 2 {
			t.Fatalf("AddBondLot(%s) = %v, %v; want a new deposit and buy", req.Msg.GetLot().GetSeries(), got, err)
		}
	}
}

// revalued waits until the core has revalued every account and returns the
// bond account's status.
func revalued(t *testing.T, srv *httptest.Server, session string) *viewsv1.ValuationStatus {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		var got viewsv1.ListValuationStatusesResponse
		getJSON(t, srv, "/v1/valuation-status", session, &got)
		var bonds *viewsv1.ValuationStatus
		busy := false
		for _, s := range got.GetStatuses() {
			busy = busy || s.GetPending() || s.GetRunning()
			if s.GetAccountId() == string(demo.BondsAccount) {
				bonds = s
			}
		}
		if bonds != nil && !busy {
			return bonds
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the accounts were not revalued in time: %v", &got)
		case <-tick.C:
		}
	}
}

// gapItem returns the Inbox's item about market data that is late, nil
// without one. It fails t when there are two.
func gapItem(t *testing.T, srv *httptest.Server, session string) *viewsv1.AttentionItem {
	t.Helper()
	var got viewsv1.ListAttentionItemsResponse
	getJSON(t, srv, "/v1/attention-items", session, &got)
	var gap *viewsv1.AttentionItem
	for _, i := range got.GetItems() {
		if i.GetKind() != valuationapp.GapKind {
			continue
		}
		if gap != nil {
			t.Errorf("two gap items, about %s and %s", gap.GetSubject(), i.GetSubject())
		}
		gap = i
	}
	return gap
}

// checkGap checks the title and the history of the one gap item.
func checkGap(t *testing.T, srv *httptest.Server, session, when, title string, reasons ...string) {
	t.Helper()
	gap := gapItem(t, srv, session)
	got := make([]string, 0, len(gap.GetHistory()))
	for _, c := range gap.GetHistory() {
		got = append(got, strings.TrimPrefix(c.GetReason().String(), "ATTENTION_ITEM_REASON_"))
	}
	if viewanswer.ItemTitle(gap) != title || !slices.Equal(got, reasons) {
		t.Errorf("%s: the Inbox says %q after %q, want %q after %q", when, viewanswer.ItemTitle(gap), got, title, reasons)
	}
}
