package demo_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"testing"

	"github.com/arkadiuss/openfief/internal/demo"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// address matches a pointer as fmt writes it.
var address = regexp.MustCompile("0x[0-9a-f]{6}")

// TestTheVersionNamesTheDataset fails when the dataset or the owner's steps change: a demo that runs
// keeps its data until demo.Version is raised. If the change is meant, raise the version and put the
// new digest beside it here, and in cmd/core's TestTheVersionNamesTheAgentsYear when that fails too.
func TestTheVersionNamesTheDataset(t *testing.T) {
	t.Parallel()
	const version, want = "1", "bb771c97f1b772e4fb4b17f13b50cb45c3e581aad0c0db1b6867663b1dfb0fbf"
	sum := sha256.New()
	for _, on := range []string{"2026-12-30", "2028-02-29"} {
		sum.Write([]byte(datasetOf(t, on)))
	}
	idea, err := demo.HistoryThesis()
	if err != nil {
		t.Fatalf("HistoryThesis: %v", err)
	}
	direct, err := demo.HistoryDirectTrade()
	if err != nil {
		t.Fatalf("HistoryDirectTrade: %v", err)
	}
	unlisted, price, err := demo.HistoryUnlisted()
	if err != nil {
		t.Fatalf("HistoryUnlisted: %v", err)
	}
	sum.Write(fmt.Appendf(nil, "%+v\n%+v\n%+v %+v\n", idea, direct, unlisted, price))
	if got := hex.EncodeToString(sum.Sum(nil)); demo.Version != version || got != want {
		t.Errorf("version %s has the dataset %s, want version %s with %s: raise demo.Version and correct both here", demo.Version, got, version, want)
	}
}

// datasetOf writes out the dataset made on the day on, with the fief's terms.
func datasetOf(t *testing.T, on string) string {
	t.Helper()
	today, err := kernel.ParseDate(on)
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	ds, err := demo.Generate(20261028, today)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	terms, err := demo.HistoryTerms(today)
	if err != nil {
		t.Fatalf("HistoryTerms: %v", err)
	}
	written := fmt.Sprintf("%+v\n%v %v %+v\n", ds, terms.Lease.Amount(), terms.DrawdownLimit, terms.Rules.Spec())
	if address.MatchString(written) {
		t.Fatal("the dataset is written with an address, which differs from run to run")
	}
	return written
}
