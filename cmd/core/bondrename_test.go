package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"connectrpc.com/connect"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/ingest"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/ingest/connectrpc"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerpg "github.com/arkadiuss/openfief/internal/ledger/postgres"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// earlierInstitution is the treasury bond registry's ID up to
// 2026.11.0-alpha.3, which a connector of that release names.
const earlierInstitution = "treasury-bonds"

// earlierBondsConnector is the couponConnector as released before the
// institution was renamed: every delivery names the earlier ID.
type earlierBondsConnector struct{ couponConnector }

func (c *earlierBondsConnector) Sync(ctx context.Context, req *connect.Request[connectorv1.SyncRequest]) (*connect.Response[connectorv1.SyncResponse], error) {
	resp, err := c.couponConnector.Sync(ctx, req)
	if err == nil {
		resp.Msg.Delivery.Institution = earlierInstitution
	}
	return resp, err
}

func (c *earlierBondsConnector) ImportBondLots(ctx context.Context, req *connect.Request[connectorv1.ImportBondLotsRequest]) (*connect.Response[connectorv1.ImportBondLotsResponse], error) {
	resp, err := c.couponConnector.ImportBondLots(ctx, req)
	if err == nil {
		resp.Msg.Delivery.Institution = earlierInstitution
	}
	return resp, err
}

// earlierPlugin makes cl's Plugin instance one whose signed manifest and
// grant name the earlier ID, and returns it.
func earlierPlugin(t *testing.T, cl *cluster, instance string) *unstructured.Unstructured {
	t.Helper()
	res := cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace)
	u, err := res.Get(t.Context(), instance, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting the plugin: %v", err)
	}
	for _, path := range [][]string{{"status", "effective", "institutions"}, {"status", "deployed", "manifest", "institutions"}} {
		if err := unstructured.SetNestedStringSlice(u.Object, []string{earlierInstitution}, path...); err != nil {
			t.Fatalf("setting the institutions: %v", err)
		}
	}
	if _, err := res.Update(t.Context(), u, metav1.UpdateOptions{}); err != nil {
		t.Fatalf("updating the plugin: %v", err)
	}
	return u
}

// pluginDiscovery is a discovery of the one running plugin u, which reads
// its declarations as the core's discovery does.
type pluginDiscovery struct{ u *unstructured.Unstructured }

func (d pluginDiscovery) ConnectorInstances(context.Context) ([]string, error) {
	return []string{d.u.GetName()}, nil
}

func (d pluginDiscovery) Declarations(context.Context, string) (ingest.Declarations, error) {
	return ingestkube.DeployedDeclarations(d.u), nil
}

// TestEarlierBondConnectorBooksOnce checks the upgrade that renames the
// bond registry's institution, through the real core and Postgres: on a
// migrated account, the connector of the earlier release still delivers
// coupons and takes the owner's lots, and the upgraded connector then
// delivers the same ones, which changes nothing, since the transaction keys
// are the same (D-18, D-161).
func TestEarlierBondConnectorBooksOnce(t *testing.T) {
	t.Parallel()
	dsn := emptyDatabase(t)
	earlierPort := serveConnector(t, &earlierBondsConnector{})
	earlier := fakeCluster(t, earlierPort, "bonds-main")
	plugin := earlierPlugin(t, earlier, "bonds-main")
	saveDemoRegistry(t, dsn)
	seedBondLot(t, dsn)
	migrateEarlierAccount(t, dsn)
	if _, err := connectorCmd(t, dsn, earlier, "bind", "--instance=bonds-main", "--account="+string(demo.BondsAccount)); err != nil {
		t.Fatalf("connector bind: %v", err)
	}
	out, err := connectorCmd(t, dsn, earlier, "sync", "--instance=bonds-main")
	if err != nil || !strings.Contains(out, "(transactions): 2 transactions, 2 new") {
		t.Fatalf("sync of the earlier connector = %q, %v", out, err)
	}
	checkLotEntered(t, dsn, earlierPort, pluginDiscovery{plugin}, &ingest.ImportSummary{New: 2})

	port := serveConnector(t, &couponConnector{})
	upgraded := fakeCluster(t, port, "bonds-main")
	out, err = connectorCmd(t, dsn, upgraded, "sync", "--instance=bonds-main")
	if err != nil || !strings.Contains(out, " 0 new, 0 new versions,") {
		t.Fatalf("sync of the upgraded connector = %q, %v", out, err)
	}
	checkLotEntered(t, dsn, port, bondsDiscovery{}, &ingest.ImportSummary{Unchanged: 2})
}

// migrateEarlierAccount puts the demo's bond account back at the earlier ID
// and runs the ledger's rename migration over it, as an upgrade does.
func migrateEarlierAccount(t *testing.T, dsn string) {
	t.Helper()
	err := withConnectorDeps(t.Context(), dsn, quiet(), func(d *connectorDeps) error {
		for _, q := range []string{
			`UPDATE ledger.account_records SET institution = '` + earlierInstitution + `' WHERE id = '` + string(demo.BondsAccount) + `'`,
			`DELETE FROM ledger.schema_migrations WHERE version = 15`,
		} {
			if _, err := d.pool.Exec(t.Context(), q); err != nil {
				return fmt.Errorf("setup: %w", err)
			}
		}
		if err := ledgerpg.Migrate(t.Context(), d.pool); err != nil {
			return fmt.Errorf("setup: %w", err)
		}
		var institution string
		if err := d.pool.QueryRow(t.Context(), `SELECT institution FROM ledger.accounts WHERE id = $1`, demo.BondsAccount).Scan(&institution); err != nil {
			return fmt.Errorf("check: %w", err)
		}
		if institution != string(ingest.TreasuryBonds) {
			t.Errorf("the migrated account is at %q, want %q", institution, ingest.TreasuryBonds)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("migrating the account: %v", err)
	}
}

// checkLotEntered enters a lot of EDO0536 on the demo's bond account
// through the connector on port, which discovery describes, and checks what
// the ledger imported.
func checkLotEntered(t *testing.T, dsn string, port int32, discovery connectorDiscovery, want *ingest.ImportSummary) {
	t.Helper()
	err := withConnectorDeps(t.Context(), dsn, quiet(), func(d *connectorDeps) error {
		d.entries = &entryCaller{}
		d.entries.set(connectrpc.NewClient(connectrpc.H2CClient(), func(string) (string, error) {
			return fmt.Sprintf("http://127.0.0.1:%d", port), nil
		}, staticTokens{}))
		d.entries.setDiscovery(discovery)
		purchased, err := kernel.ParseDate("2026-05-04")
		if err != nil {
			return fmt.Errorf("add: %w", err)
		}
		lot := edoLot(t, purchased)
		got, err := newBondLots(d, everyAccountOwner{}).Add(t.Context(), localUI, "session", demo.BondsAccount, &lot, ingestapp.Confirmed{})
		if err != nil {
			return fmt.Errorf("add: %w", err)
		}
		if got.Institution != ingest.TreasuryBonds || got.Imported.New != want.New || got.Imported.Unchanged != want.Unchanged {
			t.Errorf("adding the lot imported %+v at %q; want %+v at %q", got.Imported, got.Institution, want, ingest.TreasuryBonds)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("adding a lot: %v", err)
	}
}

// edoLot is a synthetic lot of 40 EDO0536 bonds bought on purchased, at
// 6.80% then a 2.00% margin, with a 2.00 PLN fee.
func edoLot(t *testing.T, purchased kernel.Date) ingest.BondLot {
	t.Helper()
	terms := coiTerms(t)
	series, err := pl.ParseSeries("EDO0536")
	if err != nil {
		t.Fatalf("ParseSeries: %v", err)
	}
	terms.Series, terms.FirstPeriodRate, terms.Margin = series, kernel.NewDecimal(68, -3), kernel.NewDecimal(2, -2)
	return ingest.BondLot{Terms: terms, Quantity: kernel.NewQuantity(kernel.NewDecimal(40, 0)), Purchased: purchased}
}
