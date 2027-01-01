package archtest_test

import (
	"os"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"golang.org/x/tools/txtar"

	"github.com/arkadiuss/openfief/tools/archtest"
)

// fixtureDigest is the one digest the fixtures' catalog pins (synthetic).
const fixtureDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000001"

// loadFixture writes a txtar archive as a module example.com/fix in a
// temporary directory and loads it outside the workspace, offline.
func loadFixture(t *testing.T, archive string) *archtest.Repo {
	t.Helper()
	dir := t.TempDir()
	fsys, err := txtar.FS(txtar.Parse([]byte("-- go.mod --\nmodule example.com/fix\n\ngo 1.26.0\n" + archive)))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if cerr := os.CopyFS(dir, fsys); cerr != nil {
		t.Fatalf("write fixture: %v", cerr)
	}
	repo, err := archtest.Load(&archtest.Config{
		Root:     dir,
		Module:   "example.com/fix",
		Patterns: []string{"./..."},
		Walk:     []string{dir},
		Tags:     "demohistory",
		Env:      append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off"),
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return repo
}

func TestRules(t *testing.T) {
	t.Parallel()
	catalogTests := func(r *archtest.Repo) []archtest.Violation { return archtest.CatalogTests(r, []string{fixtureDigest}) }
	tests := []struct {
		name    string
		rule    func(*archtest.Repo) []archtest.Violation
		archive string
		want    []string
	}{
		{"context map: an allowed arrow", archtest.ContextMap, ledgerDomain + `
-- internal/valuation/v.go --
package valuation
import "example.com/fix/internal/ledger"
var _ = ledger.Account{}
`, nil},
		{"context map: an arrow the map doesn't name", archtest.ContextMap, `
-- internal/portfolio/p.go --
package portfolio
type Sleeve struct{}
-- internal/ingest/app/a.go --
package app
import "example.com/fix/internal/portfolio"
var _ = portfolio.Sleeve{}
`, []string{"internal/ingest/app -> internal/portfolio"}},
		{"context map: the kernel imports a context, an unknown context", archtest.ContextMap, ledgerDomain + `
-- internal/kernel/k.go --
package kernel
import "example.com/fix/internal/ledger"
var _ = ledger.Account{}
-- internal/stuff/s.go --
package stuff
`, []string{"internal/kernel -> internal/ledger", "internal/stuff"}},
		{"context map: the demo dataset reads domains and only cmd imports it", archtest.ContextMap, ledgerDomain + ledgerApp + `
-- internal/demo/d.go --
package demo
import (
	"example.com/fix/internal/ledger"
	"example.com/fix/internal/ledger/app"
)
var _, _ = ledger.Account{}, app.Use
-- internal/views/v.go --
package views
import "example.com/fix/internal/demo"
var _ = demo.Use
-- internal/demo/use.go --
package demo
var Use = 1
-- cmd/seed/main.go --
package main
import "example.com/fix/internal/demo"
func main() { _ = demo.Use }
`, []string{"internal/demo -> internal/ledger/app", "internal/views -> internal/demo"}},
		{"layering: domain, app, adapters", archtest.Layering, ledgerDomain + ledgerApp + ledgerPostgres + `
-- internal/ledger/l2.go --
package ledger
import "example.com/fix/internal/ledger/app"
var _ = app.Use
-- internal/ledger/app/a2.go --
package app
import "example.com/fix/internal/ledger/postgres"
var _ = postgres.Store{}
-- internal/valuation/postgres/p.go --
package postgres
import lp "example.com/fix/internal/ledger/postgres"
var _ = lp.Store{}
-- internal/ledger/postgres/pgtest/t.go --
package pgtest
import "example.com/fix/internal/ledger/postgres"
var _ = postgres.Store{}
-- tools/x/main.go --
package main
import "example.com/fix/internal/ledger/postgres"
func main() { _ = postgres.Store{} }
-- cmd/core/main.go --
package main
import "example.com/fix/internal/ledger/postgres"
func main() { _ = postgres.Store{} }
`, []string{
			"internal/ledger -> internal/ledger/app",
			"internal/ledger/app -> internal/ledger/postgres",
			"internal/valuation/postgres -> internal/ledger/postgres",
			"tools/x -> internal/ledger/postgres",
		}},
		{"plugins: only the SDK", archtest.Plugins, kernel + `
-- sdk/go/openfief/s.go --
package openfief
import "example.com/fix/internal/kernel"
var _ = kernel.Money{}
-- plugins/fx/main.go --
package main
import (
	"example.com/fix/internal/kernel"
	"example.com/fix/sdk/go/openfief"
)
func main() { _, _ = kernel.Money{}, openfief.Use }
-- sdk/go/openfief/use.go --
package openfief
var Use = 1
`, []string{"plugins/fx -> internal/kernel", "sdk/go/openfief -> internal/kernel"}},
		{"no network in transactions: a PostgreSQL adapter imports no client", archtest.NoNetworkInTransactions, `
-- internal/ledger/postgres/p.go --
package postgres
import "net/http"
var _ = http.StatusOK
-- internal/valuation/postgres/pgtest/t.go --
package pgtest
import "net/http"
var _ = http.StatusOK
-- internal/ingest/postgres/q.go --
package postgres
import "strings"
var _ = strings.ToLower
-- internal/views/ui/u.go --
package ui
import "net/http"
var _ = http.StatusOK
-- cmd/core/main.go --
package main
import "net/http"
func main() { _ = http.StatusOK }
`, []string{"internal/ledger/postgres -> net/http", "internal/valuation/postgres/pgtest -> net/http"}},
		{"banned packages, test-only ones included", archtest.Banned, `
-- internal/ledger/util/u.go --
package util
-- test/helpers/h_test.go --
package helpers
`, []string{"internal/ledger/util", "test/helpers"}},
		{"schemas: only the context's own", archtest.Schemas, `
-- internal/portfolio/postgres/migrations/0001.sql --
-- Accounts are named as valuation.tax_wrappers names them (a comment).
CREATE TABLE portfolio.sleeves (id text);
CREATE VIEW portfolio.wrapped AS SELECT * FROM valuation.tax_wrappers;
-- internal/ingest/postgres/s.go --
package postgres
const q = "SELECT id FROM ledger.accounts JOIN ingest.bindings USING (id)"
const msg = "ledger.Account not found"
-- internal/valuation/postgres/s.go --
package postgres
const jobs = "SELECT kind FROM river.river_job"
`, []string{"internal/ingest/postgres/s.go names ledger", "internal/portfolio/postgres/migrations/0001.sql names valuation"}},
		{"money: no floats in domain, app and contracts", archtest.Money, `
-- internal/ledger/l.go --
package ledger
func Ratio(a, b int) float64 { return float64(a) / float64(b) }
func Count(a int) int { return a }
-- internal/ledger/app/a.go --
package app
type Point struct{ X float32 }
-- internal/views/ui/chart.go --
package ui
type Point struct{ X float64 }
-- proto/fix/v1/fix.proto --
syntax = "proto3";
message Quote {
  string amount = 1;
  double price = 2;
}
`, []string{"internal/ledger Ratio", "internal/ledger/app Point", "proto/fix/v1/fix.proto price"}},
		{"pure domain: goroutines and package state", archtest.PureDomain, `
-- internal/ledger/l.go --
package ledger
import ("errors"; "regexp")
var ErrBroken = errors.New("broken")
var pattern = regexp.MustCompile("x")
var _ = pattern
func Run(f func()) { go f() }
-- internal/ledger/app/a.go --
package app
var cache = map[string]int{}
func Run(f func()) { go f(); _ = cache }
`, []string{"internal/ledger Run go", "internal/ledger var pattern"}},
		{"privacy: sensitive values and raw errors", archtest.Privacy, kernel + `
-- internal/ledger/postgres/p.go --
package postgres
import (
	"log/slog"
	"example.com/fix/internal/kernel"
)
type Store struct{ log *slog.Logger }
func (s Store) Amount(m kernel.Money) { s.log.Info("booked", "amount", m) }
func (s Store) Text(m kernel.Money) { s.log.Info("booked", slog.String("amount", m.String())) }
func (s Store) Raw(err error) { s.log.Error("failed", "error", err) }
func (s Store) Msg(err error) { slog.Warn("failed", slog.String("error", err.Error())) }
func (s Store) Safe(err error) { s.log.Error("failed", "error", kernel.LogSafe(err)) }
func (s Store) ID(id string) { s.log.Info("booked", "transaction", id) }
`, []string{
			"internal/ledger/postgres Store.Amount logs money",
			"internal/ledger/postgres Store.Msg logs an error",
			"internal/ledger/postgres Store.Raw logs an error",
			"internal/ledger/postgres Store.Text logs money",
		}},
		{"approvals of a fief: none is used before the fief is held", archtest.FiefApprovalsTaken, `
-- internal/identity/app/a.go --
package app
type Approvals struct{}
func (*Approvals) Use(change func()) { change() }
func (*Approvals) Void() {}
-- internal/fiefs/f.go --
package fiefs
type ID string
-- cmd/core/fief.go --
package main
import (
	"example.com/fix/internal/fiefs"
	"example.com/fix/internal/identity/app"
)
func calls(a *app.Approvals, _ fiefs.ID) { a.Use(func() {}) }
func passes(a *app.Approvals) func(func()) { return a.Use }
func voids(a *app.Approvals) { a.Void() }
-- cmd/core/other.go --
package main
import "example.com/fix/internal/identity/app"
func uses(a *app.Approvals) { a.Use(func() {}) }
func main() {}
`, []string{"cmd/core calls", "cmd/core passes"}},
		{"stable tests: no sleeps, no skips", archtest.StableTests, `
-- internal/ledger/l_test.go --
package ledger
import (
	clock "time"
	"testing"
)
func TestWait(t *testing.T) { clock.Sleep(clock.Second) }
func TestSkip(t *testing.T) { t.Run("x", func(tt *testing.T) { tt.Skipf("later") }) }
func helper(tb testing.TB) { tb.SkipNow() }
func TestParser(t *testing.T) { var p parser; p.Skip() }
`, []string{"internal/ledger/l_test.go TestSkip Skip", "internal/ledger/l_test.go TestWait time.Sleep", "internal/ledger/l_test.go helper Skip"}},
		{"catalog tests: pinned sizes, indexes and digests", catalogTests, catalogPkg + `
-- internal/plugins/catalog/c_test.go --
package catalog_test
import "example.com/fix/internal/plugins/catalog"
func TestEmpty(t *testing.T) {
	c, _ := catalog.Load()
	if len(c.Entries) != 0 { t.Error("not empty") }
}
func TestFirst(t *testing.T) {
	c, _ := catalog.Load()
	if c.Entries[0].Name != "nbp-fx" { t.Error("first") }
}
func TestDigest(t *testing.T) {
	want := "ghcr.io/example/x@sha256:0000000000000000000000000000000000000000000000000000000000000001"
	_ = want
}
func TestDerived(t *testing.T) {
	c, _ := catalog.Load()
	for i := range len(c.Entries) { _ = c.Entries[i] }
	if len(c.Entries) != len(c.Entries) { t.Error("never") }
}
`, []string{
			"internal/plugins/catalog/c_test.go TestDigest digest",
			"internal/plugins/catalog/c_test.go TestEmpty compares the number of catalog entries with a literal",
			"internal/plugins/catalog/c_test.go TestFirst picks a catalog entry by a literal index",
		}},
		{"catalog tests: a test of a function that reads the catalog", catalogTests, catalogPkg + `
-- cmd/op/main.go --
package main
import "example.com/fix/internal/plugins/catalog"
func trustPolicy() ([]string, error) { c, err := catalog.Load(); return []string{c.Entries[0].Name}, err }
func verifier() ([]string, error) { return trustPolicy() }
func main() { _, _ = verifier() }
-- cmd/op/main_test.go --
package main
import "example.com/fix/internal/plugins/catalog"
func TestPinned(t *testing.T) {
	got, _ := verifier()
	if len(got) != 1 { t.Error("pinned") }
}
func TestErrorOnly(t *testing.T) {
	if _, err := verifier(); err != nil { t.Error(err) }
}
func TestDerived(t *testing.T) {
	got, _ := trustPolicy()
	if len(got) != len(names(t)) { t.Error("derived") }
}
func names(t *testing.T) []string {
	c, _ := catalog.Load()
	var out []string
	for _, e := range c.Entries { out = append(out, e.Name) }
	return out
}
`, []string{"cmd/op/main_test.go TestPinned calls verifier"}},
		{"context map: a bench imports the demo dataset, another tool does not", archtest.ContextMap, ledgerDomain + `
-- internal/demo/d.go --
package demo
var Use = 1
-- tools/askbench/main.go --
package main
import "example.com/fix/internal/demo"
func main() { _ = demo.Use }
-- tools/other/main.go --
package main
import "example.com/fix/internal/demo"
func main() { _ = demo.Use }
`, []string{"tools/other -> internal/demo"}},
		{"layering: a bench imports an adapter, another tool does not", archtest.Layering, ledgerDomain + ledgerPostgres + `
-- tools/askbench/main.go --
package main
import "example.com/fix/internal/ledger/postgres"
func main() { _ = postgres.Store{} }
-- tools/other/main.go --
package main
import "example.com/fix/internal/ledger/postgres"
func main() { _ = postgres.Store{} }
`, []string{"tools/other -> internal/ledger/postgres"}},
		{"test broker: a test imports it, a program does not", archtest.TestBroker, `
-- internal/execution/brokertest/b.go --
package brokertest
var Use = 1
-- cmd/core/main.go --
package main
func main() {}
-- cmd/core/main_test.go --
package main
import "example.com/fix/internal/execution/brokertest"
import "testing"
func TestX(t *testing.T) { _ = brokertest.Use }
-- cmd/op/main.go --
package main
import "example.com/fix/internal/execution/brokertest"
func main() { _ = brokertest.Use }
`, []string{"cmd/op -> internal/execution/brokertest"}},
		{"trading: only newTrading makes the ledger and the gateway", archtest.Trading, `
-- internal/execution/app/a.go --
package app
type BudgetLedger struct{}
type Gateway struct{}
func New() *BudgetLedger { return nil }
func NewGateway() *Gateway { return nil }
func NewFreshness() int { return 0 }
-- cmd/core/trading.go --
package main
import "example.com/fix/internal/execution/app"
func newTrading() (*app.BudgetLedger, *app.Gateway) { return app.New(), app.NewGateway() }
func fresh() int { return app.NewFreshness() }
func main() {}
-- cmd/core/other.go --
package main
import "example.com/fix/internal/execution/app"
func other() { app.New(); app.New() }
var maker = app.NewGateway
type t struct{}
func (t) newTrading() { app.New() }
func literal() any { return app.Gateway{} }
-- cmd/op/main.go --
package main
import "example.com/fix/internal/execution/app"
func newTrading() *app.Gateway { return app.NewGateway() }
func main() { newTrading() }
`, []string{
			"cmd/core literal makes a Gateway", "cmd/core maker makes a Gateway", "cmd/core other makes a BudgetLedger",
			"cmd/core t.newTrading makes a BudgetLedger", "cmd/op newTrading makes a Gateway",
		}},
		{"public texts: a Connect error is made of one, and none quotes an error", archtest.PublicTexts, `require connectrpc.com/connect v0.0.0
replace connectrpc.com/connect => ./connect
-- connect/go.mod --
module connectrpc.com/connect
go 1.26.0
-- connect/c.go --
package connect
type Code int
type Error struct{ err error }
func NewError(c Code, err error) *Error { return &Error{err} }
-- internal/kernel/k.go --
package kernel
type PublicText string
func (t PublicText) Error() string { return string(t) }
type RefusalError struct{ Text string; Public PublicText }
func (r *RefusalError) Error() string { return r.Text }
func PublicTextOf(err error) PublicText { return "failed" }
const TextFailed PublicText = "failed"
-- internal/ledger/connectapi/s.go --
package connectapi
import (
	"errors"
	"fmt"
	"connectrpc.com/connect"
	"example.com/fix/internal/kernel"
)
var errSentinel = errors.New("sentinel")
var fixed error = &kernel.RefusalError{Text: "fixed", Public: "It is fixed."}
func said(err error) *connect.Error { return connect.NewError(1, kernel.PublicTextOf(err)) }
func generic() *connect.Error { return connect.NewError(1, kernel.TextFailed) }
func counted(n int) *connect.Error { return connect.NewError(1, kernel.PublicText(fmt.Sprintf("%d left.", n))) }
func raw(err error) *connect.Error { return connect.NewError(1, err) }
func wrapped(err error) *connect.Error { return connect.NewError(1, fmt.Errorf("saving: %w", err)) }
func sentinel() *connect.Error { return connect.NewError(1, errSentinel) }
func quoted(err error) *connect.Error { return connect.NewError(1, kernel.PublicText("No: "+err.Error())) }
func formatted(err error) kernel.PublicText { return kernel.PublicText(fmt.Sprintf("No: %v", err)) }
func named(id string) error { return &kernel.RefusalError{Text: "account "+id, Public: "No."} }
var alias = connect.NewError
-- plugins/xtb/s.go --
package main
import "connectrpc.com/connect"
func status(err error) *connect.Error { return connect.NewError(1, err) }
-- plugins/nbp-fx/s.go --
package main
import "connectrpc.com/connect"
func status(err error) *connect.Error { return connect.NewError(1, err) }
`, []string{
			"internal/ledger/connectapi alias passes NewError on", "internal/ledger/connectapi formatted quotes an error",
			"internal/ledger/connectapi named has a sentinel that varies", "internal/ledger/connectapi quoted quotes an error", "internal/ledger/connectapi raw sends an error",
			"internal/ledger/connectapi sentinel sends an error",
			"internal/ledger/connectapi wrapped sends an error",
			"plugins/xtb status sends an error",
		}},
		{"public texts: a reason wrapped after a public text has its own", archtest.PublicTexts, `
-- internal/kernel/k.go --
package kernel
type PublicText string
type RefusalError struct{ Text string; Public PublicText }
func (r *RefusalError) Error() string { return r.Text }
func Refuse(err error, public PublicText) error { return err }
-- internal/ingest/payout.go --
package ingest
import ("errors"; "fmt"; "example.com/fix/internal/kernel")
var ErrPlain = errors.New("plain")
var ErrTold error = &kernel.RefusalError{Text: "told", Public: "It is told."}
func CheckPlain(n int) error { return fmt.Errorf("%w: %d", ErrPlain, n) }
func CheckTold(n int) error { return fmt.Errorf("%w: %d", ErrTold, n) }
func Through(n int) error { if err := CheckPlain(n); err != nil { return fmt.Errorf("checking: %w", err) }; return nil }
-- internal/ingest/app/a.go --
package app
import ("fmt"; "example.com/fix/internal/ingest"; "example.com/fix/internal/kernel")
var ErrCategory error = &kernel.RefusalError{Text: "category", Public: "Check its name."}
func here() error { return fmt.Errorf("%w: %w", ErrCategory, ingest.ErrPlain) }
func returned() error { if err := ingest.CheckPlain(1); err != nil { return fmt.Errorf("%w: %w", ErrCategory, err) }; return nil }
func deeper() error { if err := ingest.Through(1); err != nil { return fmt.Errorf("%w: %w", ErrCategory, err) }; return nil }
func told() error { if err := ingest.CheckTold(1); err != nil { return fmt.Errorf("%w: %w", ErrCategory, err) }; return nil }
func given() error { return fmt.Errorf("%w: %w", kernel.Refuse(ErrCategory, "Its day is wrong."), ingest.ErrPlain) }
func bare() error { return fmt.Errorf("reading: %w", ingest.ErrPlain) }
-- internal/identity/app/a.go --
package app
import ("errors"; "fmt"; "example.com/fix/internal/kernel")
var errWhy = errors.New("why")
var ErrForbidden error = &kernel.RefusalError{Text: "forbidden", Public: "You may not."}
func class() error { return fmt.Errorf("%w: %w", ErrForbidden, errWhy) }
`, []string{
			"internal/ingest/app deeper buries internal/ingest.ErrPlain", "internal/ingest/app here buries internal/ingest.ErrPlain",
			"internal/ingest/app returned buries internal/ingest.ErrPlain",
		}},
		{"bench: only the bench imports goeval's light packages", archtest.Bench, goevalFixture + `
-- tools/askbench/main.go --
package main
import (
	"github.com/datar-psa/goeval/api"
	"github.com/datar-psa/goeval/heuristic"
	"github.com/datar-psa/goeval/openai"
)
func main() { _, _, _ = api.Use, heuristic.Use, openai.Use }
-- internal/ledger/l.go --
package ledger
import "github.com/datar-psa/goeval/api"
var _ = api.Use
-- cmd/core/main.go --
package main
func main() {}
-- cmd/core/main_test.go --
package main
import "testing"
import "github.com/datar-psa/goeval/heuristic"
func TestX(t *testing.T) { _ = heuristic.Use }
`, []string{
			"cmd/core/main_test.go -> github.com/datar-psa/goeval/heuristic",
			"internal/ledger -> github.com/datar-psa/goeval/api",
		}},
		{"bench: the bench imports no heavy package of goeval", archtest.Bench, goevalFixture + `
-- tools/askbench/main.go --
package main
import "github.com/datar-psa/goeval/gemini"
func main() { _ = gemini.Use }
-- tools/askbench/main_test.go --
package main
import "github.com/datar-psa/goeval"
import "testing"
func TestX(t *testing.T) { _ = goeval.Use }
`, []string{
			"tools/askbench -> github.com/datar-psa/goeval/gemini",
			"tools/askbench/main_test.go -> github.com/datar-psa/goeval",
		}},
		{"core without the UI: the core and its tests import none, another binary may", archtest.CoreNoUI, `
-- internal/views/ui/ui.go --
package ui
var Use = 1
-- cmd/core/main.go --
package main
import "example.com/fix/internal/views/ui"
func main() { _ = ui.Use }
-- cmd/core/main_test.go --
package main
import "testing"
import "example.com/fix/internal/views/ui"
func TestX(t *testing.T) { _ = ui.Use }
-- cmd/core/sub/s.go --
package sub
import "example.com/fix/internal/views/ui"
var _ = ui.Use
-- cmd/other/main.go --
package main
import "example.com/fix/internal/views/ui"
func main() { _ = ui.Use }
`, []string{
			"cmd/core -> internal/views/ui",
			"cmd/core/main_test.go -> internal/views/ui",
			"cmd/core/sub -> internal/views/ui",
		}},
		{"plugin otlp: no plugin or view package imports an exporter, or in its code an SDK provider; the SDK's telemetry package, the core and a test's in-memory reader may", archtest.PluginOTLP, otelFixture + `
-- plugins/ui/main.go --
package main
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
func main() { _ = otlpmetrichttp.Use }
-- plugins/ui/main_test.go --
package main
import "testing"
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
func TestX(t *testing.T) { _ = otlpmetrichttp.Use }
-- plugins/ui/reader_test.go --
package main
import "testing"
import "go.opentelemetry.io/otel/sdk/metric"
func TestY(t *testing.T) { _ = metric.Use }
-- plugins/ok/main.go --
package main
import apimetric "go.opentelemetry.io/otel/metric"
import "go.opentelemetry.io/otel"
func main() { _, _ = apimetric.Use, otel.Use }
-- internal/views/ui/u.go --
package ui
import "go.opentelemetry.io/otel/sdk/metric"
var _ = metric.Use
-- internal/views/ghostfolio/g.go --
package ghostfolio
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
var _ = otlpmetrichttp.Use
-- sdk/go/openfief/o.go --
package openfief
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
var _ = otlpmetrichttp.Use
-- sdk/go/telemetry/t.go --
package telemetry
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
import "go.opentelemetry.io/otel/sdk/metric"
var _, _ = otlpmetrichttp.Use, metric.Use
-- cmd/core/main.go --
package main
import "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
func main() { _ = otlpmetrichttp.Use }
`, []string{
			"internal/views/ghostfolio -> go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp",
			"internal/views/ui -> go.opentelemetry.io/otel/sdk/metric",
			"plugins/ui -> go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp",
			"plugins/ui/main_test.go -> go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp",
			"sdk/go/openfief -> go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp",
		}},
		{"root ports: a type that answers no port", archtest.RootPorts, portsFixture + `
-- cmd/core/main.go --
package main
import "example.com/fix/internal/fiefs"
type pool struct{}
func (pool) Read(fiefs.ID) error { return nil }
func main() {}
`, nil},
		{"root ports: a type that answers a context's port, by value, by pointer, promoted or behind a build tag", archtest.RootPorts, portsFixture + `
-- cmd/core/main.go --
package main
import (
	"example.com/fix/internal/fiefs"
	"example.com/fix/internal/fiefs/app"
)
var _ app.Cash
type byValue struct{}
func (byValue) Spare(fiefs.ID) error { return nil }
type byPointer struct{}
func (*byPointer) Spare(fiefs.ID) error { return nil }
type promoted struct{ byValue }
func main() {}
-- cmd/core/played.go --
//go:build demohistory
package main
import "example.com/fix/internal/fiefs"
type played struct{}
func (played) Spare(fiefs.ID) error { return nil }
`, []string{"cmd/core byPointer: fiefs/app.Cash", "cmd/core byValue: fiefs/app.Cash", "cmd/core played: fiefs/app.Cash", "cmd/core promoted: fiefs/app.Cash"}},
		{"root amounts: reading, making and showing one, and the demo's files", archtest.RootAmounts, amountsFixture + `
-- cmd/core/main.go --
package main
import "example.com/fix/internal/kernel"
func read(m *kernel.Money) (int, string) { if m == nil { return 0, "" }; made := kernel.NewMoney(); return made.Amount(), m.String() }
func main() {}
-- cmd/core/demoprices.go --
package main
import "example.com/fix/internal/kernel"
func demoSum(a kernel.Money) kernel.Money { return a.Add(a) }
`, nil},
		{"root amounts: computing and comparing", archtest.RootAmounts, amountsFixture + `
-- cmd/core/main.go --
package main
import "example.com/fix/internal/kernel"
type fees struct{}
func (fees) sum(a kernel.Money) kernel.Money { return a.Add(a).Add(a) }
func compared(a, b kernel.Money) bool { return a.Cmp(b) < 0 || a == b }
func passed() func(kernel.Money, kernel.Money) int { return kernel.Money.Cmp }
func main() {}
`, []string{"cmd/core compared Money ==", "cmd/core compared Money.Cmp", "cmd/core fees.sum Money.Add", "cmd/core passed Money.Cmp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, v := range tt.rule(loadFixture(t, tt.archive)) {
				got = append(got, v.Key)
			}
			slices.Sort(got)
			if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("violations (-want +got):\n%s", diff)
			}
		})
	}
}

// otelFixture is a stand-in for OpenTelemetry: its API, its metric SDK and an
// exporter, reached through a replace directive like goeval, since the
// fixtures load offline.
const otelFixture = `require go.opentelemetry.io/otel v0.0.0
replace go.opentelemetry.io/otel => ./otel
-- otel/go.mod --
module go.opentelemetry.io/otel
go 1.26.0
-- otel/o.go --
package otel
var Use = 1
-- otel/metric/m.go --
package metric
var Use = 1
-- otel/sdk/metric/m.go --
package metric
var Use = 1
-- otel/exporters/otlp/otlpmetric/otlpmetrichttp/e.go --
package otlpmetrichttp
var Use = 1
`

// goevalFixture is a stand-in for goeval, which the fixtures reach through a
// replace directive, since they load offline: its three light packages, its
// Gemini package and its root.
const goevalFixture = `require github.com/datar-psa/goeval v0.0.0
replace github.com/datar-psa/goeval => ./goeval
-- goeval/go.mod --
module github.com/datar-psa/goeval
go 1.26.0
-- goeval/g.go --
package goeval
var Use = 1
-- goeval/api/a.go --
package api
var Use = 1
-- goeval/heuristic/h.go --
package heuristic
var Use = 1
-- goeval/openai/o.go --
package openai
var Use = 1
-- goeval/gemini/g.go --
package gemini
var Use = 1
`

// The fixtures' shared packages: a kernel with Money and LogSafe, a ledger
// domain and app, a ledger adapter, and a catalog.
const (
	kernel = `
-- internal/kernel/k.go --
package kernel
type Money struct{ amount string }
func (m Money) String() string { return m.amount }
func LogSafe(err error, known ...error) string { return "" }
`
	ledgerDomain = `
-- internal/ledger/l.go --
package ledger
type Account struct{}
`
	ledgerApp = `
-- internal/ledger/app/a.go --
package app
var Use = 1
`
	ledgerPostgres = `
-- internal/ledger/postgres/p.go --
package postgres
type Store struct{}
`
	catalogPkg = `
-- internal/plugins/catalog/c.go --
package catalog
type Entry struct{ Name string }
type Catalog struct{ Entries []Entry }
func Load() (Catalog, error) { return Catalog{}, nil }
`
)

func TestPlaceOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path string
		want archtest.Place
	}{
		{"internal/kernel", archtest.Place{Context: "kernel", Layer: archtest.LayerKernel}},
		{"internal/ledger", archtest.Place{Context: "ledger", Layer: archtest.LayerDomain}},
		{"internal/jurisdiction/pl", archtest.Place{Context: "jurisdiction", Layer: archtest.LayerDomain}},
		{"internal/ledger/app", archtest.Place{Context: "ledger", Layer: archtest.LayerApp}},
		{"internal/plugins/cosign/cosigntest", archtest.Place{Context: "plugins", Layer: archtest.LayerAdapter, Adapter: "internal/plugins/cosign"}},
		{"cmd/core", archtest.Place{Layer: archtest.LayerOutside}},
		{"sdk/go/openfief", archtest.Place{Layer: archtest.LayerOutside}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, archtest.PlaceOf(tt.path)); diff != "" {
				t.Errorf("PlaceOf(%q) (-want +got):\n%s", tt.path, diff)
			}
		})
	}
}

func TestParseList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		data    string
		want    []archtest.Entry
		wantErr error
	}{
		{"entries and comments", "# a comment\n\nlayering | a -> b | why\n", []archtest.Entry{{Rule: "layering", Key: "a -> b", Reason: "why", Line: 3}}, nil},
		{"no reason", "layering | a -> b | \n", nil, archtest.ErrList},
		{"unknown rule", "speed | a | why\n", nil, archtest.ErrList},
		{"listed twice", "money | a | why\nmoney | a | again\n", nil, archtest.ErrList},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := archtest.ParseList(tt.data)
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("error (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("entries (-want +got):\n%s", diff)
			}
		})
	}
}

// TestCompare checks that the lists only shrink: a violation no list names
// is fresh, and a line that matches nothing is stale.
func TestCompare(t *testing.T) {
	t.Parallel()
	found := []archtest.Violation{
		{Rule: archtest.RuleLayering, Key: "a -> b", Detail: "listed in the baseline"},
		{Rule: archtest.RuleStableTests, Key: "x_test.go TestX Skip", Detail: "an exception"},
		{Rule: archtest.RuleMoney, Key: "internal/ledger Ratio", Detail: "new"},
	}
	baseline := []archtest.Entry{
		{Rule: archtest.RuleLayering, Key: "a -> b", Reason: "r", Line: 1},
		{Rule: archtest.RulePlugins, Key: "plugins/x -> internal/kernel", Reason: "fixed since", Line: 2},
	}
	exceptions := []archtest.Entry{{Rule: archtest.RuleStableTests, Key: "x_test.go TestX Skip", Reason: "r", Line: 1}}
	fresh, stale := archtest.Compare(found, baseline, exceptions)
	if diff := cmp.Diff(found[2:], fresh); diff != "" {
		t.Errorf("fresh (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(baseline[1:], stale); diff != "" {
		t.Errorf("stale (-want +got):\n%s", diff)
	}
	want := `[money] internal/ledger Ratio: new (docs/dev/code-organization.md#architecture-tests, "Money")`
	if got := found[2].String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
