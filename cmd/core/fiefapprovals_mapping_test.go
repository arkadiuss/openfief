package main

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/thesis"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// theLeased, wholeNewFief, wholeLeaseChange and wholeModeChange have something in every
// field, and no two fields the same.
func theLeased() fiefsapp.Leased {
	return fiefsapp.Leased{Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: "00000000000000a1", Version: thesisText(), Account: "account-1"}
}

func theInstall() fiefsapp.AgentInstall {
	return fiefsapp.AgentInstall{UID: "uid-1", Image: "registry.example/agent:1", At: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)}
}

func wholeNewFief(t *testing.T) *fiefsapp.NewFief {
	t.Helper()
	return &fiefsapp.NewFief{
		Leased: theLeased(), Install: theInstall(), Lease: zloty(t, "5000.5"), Mode: fiefs.ModeApproveEach,
		Gains: fiefs.GainsCompound, Ceiling: zloty(t, "9000"), DrawdownLimit: kernel.NewDecimal(125, -1), Rules: rulesOf(t, 3),
	}
}

func wholeLeaseChange(t *testing.T) *fiefsapp.LeaseChange {
	t.Helper()
	return &fiefsapp.LeaseChange{Leased: theLeased(), From: zloty(t, "5000"), To: zloty(t, "6000"), Mode: fiefs.ModeApproveEach, Gains: fiefs.GainsCompound, Ceiling: zloty(t, "9000")}
}

// wholeModeChange has a lease and a ceiling, which no fief's has: the mapping keeps both.
func wholeModeChange(t *testing.T) *fiefsapp.ModeChange {
	t.Helper()
	return &fiefsapp.ModeChange{
		Leased: theLeased(), From: fiefs.ModeApproveEach, To: fiefs.ModeAutotrade, Gains: fiefs.GainsCompound, Lease: zloty(t, "5000"), Ceiling: zloty(t, "9000"),
	}
}

// rulesOf is a rule set of two instruments that takes n orders a minute.
func rulesOf(t *testing.T, n int) fiefs.RuleSet {
	t.Helper()
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	r, err := fiefs.NewRuleSet(&fiefs.RuleSpec{
		Instruments: ins, Sides: []fiefs.Side{fiefs.SideSell}, MaxNotional: zloty(t, "1500.25"), Expires: time.Date(2027, time.March, 1, 9, 30, 1, 0, time.UTC),
		BandPercent: kernel.NewDecimal(25, -1), MaxIntents: n, Window: 61 * time.Second, MinTurnover: zloty(t, "0"),
	}, zloty(t, "1").Currency())
	noErr(t, "the rule set", err)
	return r
}

func wholeRuleChange(t *testing.T) *fiefsapp.RuleChange {
	t.Helper()
	return &fiefsapp.RuleChange{Leased: theLeased(), Mode: fiefs.ModeAutotrade, Was: rulesOf(t, 3), Change: fiefs.RuleChange{Seen: 2, To: rulesOf(t, 4)}}
}

// wholeSettingsChange has a lease and a ceiling beside it, which no fief's has: the mapping keeps both.
func wholeSettingsChange(t *testing.T) *fiefsapp.SettingsChange {
	t.Helper()
	return &fiefsapp.SettingsChange{
		Leased: theLeased(), Mode: fiefs.ModeAutotrade, Lease: zloty(t, "5000"),
		Was: fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "9000"), DrawdownLimit: kernel.NewDecimal(20, 0)},
		To:  fiefs.Settings{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "8000"), DrawdownLimit: kernel.NewDecimal(30, 0)},
	}
}

// wholeReapproval has one order and one fill settled by hand.
func wholeReapproval(t *testing.T) *fiefsapp.Reapproval {
	t.Helper()
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	priced, err := kernel.NewDate(2026, time.November, 30)
	noErr(t, "the day of the oldest price", err)
	return &fiefsapp.Reapproval{
		Leased: theLeased(), Install: theInstall(), Lease: zloty(t, "5000"),
		Suspension: fiefsapp.SuspensionSeen{Cause: fiefs.SuspensionLeaseBreach, Change: 14, Breaches: 2, Differences: 3, Kills: 4, Compared: time.Date(2026, 12, 1, 8, 30, 0, 0, time.UTC), Standing: []fiefsapp.StandingDifference{{
			Kind: string(execution.DiffOverbooked), Intent: "buy 3\n", Order: "order \u202e", Instrument: ins[1], Currency: zloty(t, "1").Currency(), Short: kernel.NewDecimal(15, -1),
			Units: quantity(7), Limit: zloty(t, "99"),
		}}},
		Was:   fiefsapp.Autonomy{Mode: fiefs.ModeAutotrade, Gains: fiefs.GainsCompound, Ceiling: zloty(t, "9000"), DrawdownLimit: kernel.NewDecimal(20, 0)},
		To:    fiefsapp.Autonomy{Mode: fiefs.ModeApproveEach, Gains: fiefs.GainsCompound, Ceiling: zloty(t, "8000"), DrawdownLimit: kernel.NewDecimal(30, 0)},
		TopUp: zloty(t, "250"), Restore: true, Rules: rulesOf(t, 3), RuleChange: &fiefs.RuleChange{Seen: 2, To: rulesOf(t, 4)},
		Worth: fiefsapp.WorthSeen{
			Valued: fiefsapp.Valued{Valuation: fiefs.Valuation{Peak: zloty(t, "5600"), Value: zloty(t, "4900")}, Oldest: priced},
			Fall:   kernel.NewDecimal(125, -1),
		},
		Orders: []fiefsapp.SettledOrder{{Intent: "buy 1\n", Instrument: ins[0], Sale: true, Units: quantity(5), Filled: quantity(3), Limit: zloty(t, "100")}},
		Fills: []fiefsapp.AnsweredFill{{
			ID: "exec 1", Order: "order \u202e", Account: "account-2", Side: "buy", Instrument: ins[1], Units: quantity(2), Price: zloty(t, "101"),
		}},
	}
}

// checkMapping checks that whole goes to its format and back unchanged, and that a
// change of any one part of either side changes the other.
func checkMapping[F any, C approvals.Content](t *testing.T, whole *F, f fiefFormat[F, C], same func(a, b *F) bool) {
	t.Helper()
	signed := f.to(whole)
	back, err := f.from(&signed)
	if err != nil || !same(back, whole) || !same(whole, back) {
		t.Errorf("%s: back from its format it is %+v, %v; want %+v", f.kind, back, err, whole)
	}
	for _, v := range variants(t, *whole) {
		if again := f.to(&v.value); reflect.DeepEqual(again, signed) {
			t.Errorf("%s: another %s is signed as the same", f.kind, v.path)
		}
		if same(&v.value, whole) {
			t.Errorf("%s: another %s counts as the same", f.kind, v.path)
		}
	}
	for _, v := range variants(t, signed) {
		if got, readErr := f.from(&v.value); readErr == nil && same(got, whole) {
			t.Errorf("%s: another signed %s is read as the same", f.kind, v.path)
		}
	}
}

// TestApprovalFormatsLoseNothing checks for each kind of approval of a fief that what the
// fiefs hold and what the owner signs say the same, field by field, whichever is changed.
func TestApprovalFormatsLoseNothing(t *testing.T) {
	t.Parallel()
	checkMapping(t, wholeNewFief(t), newFiefFormat(), (*fiefsapp.NewFief).Same)
	checkMapping(t, wholeLeaseChange(t), leaseChangeFormat(), (*fiefsapp.LeaseChange).Same)
	checkMapping(t, wholeModeChange(t), modeChangeFormat(), (*fiefsapp.ModeChange).Same)
	checkMapping(t, wholeRuleChange(t), ruleChangeFormat(), (*fiefsapp.RuleChange).Same)
	checkMapping(t, wholeSettingsChange(t), settingsChangeFormat(), (*fiefsapp.SettingsChange).Same)
	// What it was worth and when it was compared count for no change, but nothing of them is lost.
	checkMapping(t, wholeReapproval(t), reapprovalFormat(), func(a, b *fiefsapp.Reapproval) bool {
		return a.Same(b) && a.Worth.Oldest == b.Worth.Oldest && a.Worth.Fall.Equal(b.Worth.Fall) && a.Worth.Peak.Equal(b.Worth.Peak) && a.Worth.Value.Equal(b.Worth.Value) &&
			a.Suspension.Compared.Equal(b.Suspension.Compared)
	})

	sweeps := wholeNewFief(t)
	sweeps.Gains, sweeps.Ceiling = fiefs.GainsSweep, kernel.Money{}
	signed := signedNewFief(sweeps)
	if back, err := newFiefOf(&signed); err != nil || signed.Ceiling != nil || !back.Same(sweeps) {
		t.Errorf("a fief without a ceiling comes back as %+v, %v", back, err)
	}
}

// variant is a value with the one part of it at path changed.
type variant[T any] struct {
	path  string
	value T
}

// variants returns whole once for each part of it, with that part changed. It fails the
// test when whole leaves a part empty, since such a part could be lost unseen.
func variants[T any](t *testing.T, whole T) []variant[T] {
	t.Helper()
	paths := leaves(reflect.ValueOf(whole), nil)
	out := make([]variant[T], 0, 2*len(paths))
	for _, path := range paths {
		v := reflect.New(reflect.TypeFor[T]())
		v.Elem().Set(reflect.ValueOf(whole))
		names := make([]string, 0, len(path))
		at := v.Elem()
		for _, i := range path {
			if at.Kind() == reflect.Pointer {
				alone := reflect.New(at.Type().Elem())
				alone.Elem().Set(at.Elem())
				at.Set(alone)
				at = alone.Elem()
			}
			if at.Kind() == reflect.Slice {
				alone := reflect.MakeSlice(at.Type(), at.Len(), at.Len())
				reflect.Copy(alone, at)
				at.Set(alone)
				at = alone.Index(0)
			}
			names = append(names, at.Type().Field(i).Name)
			at = at.Field(i)
		}
		name := strings.Join(names, ".")
		if at.IsZero() {
			t.Fatalf("%s is empty: the test wouldn't notice it lost", name)
		}
		for n, other := range others(t, at) {
			at.Set(other)
			out = append(out, variant[T]{name + " " + strconv.Itoa(n), v.Elem().Interface().(T)}) //nolint:forcetypeassert,errcheck // it was made as a T
		}
	}
	return out
}

// leaves returns the paths of the parts of v, by field.
func leaves(v reflect.Value, path []int) [][]int {
	switch v.Interface().(type) {
	case kernel.Money, kernel.Decimal, kernel.Quantity, ledger.ISIN, kernel.Date, kernel.Currency, fiefs.RuleSet, time.Time:
		return [][]int{path}
	}
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice {
		// Its first is as good as any.
		v = v.Index(0)
	}
	if v.Kind() != reflect.Struct {
		return [][]int{path}
	}
	var out [][]int
	for i := range v.NumField() {
		out = append(out, leaves(v.Field(i), append(slices.Clone(path), i))...)
	}
	return out
}

// others returns values that v, a part, could have instead.
func others(t *testing.T, v reflect.Value) []reflect.Value {
	t.Helper()
	switch was := v.Interface().(type) {
	case kernel.Money:
		usd, err := kernel.ParseCurrency("USD")
		noErr(t, "the currency", err)
		return []reflect.Value{reflect.ValueOf(kernel.NewMoney(was.Amount(), usd)), reflect.ValueOf(kernel.NewMoney(was.Amount().Add(kernel.NewDecimal(1, -2)), was.Currency()))}
	case kernel.Decimal:
		return []reflect.Value{reflect.ValueOf(was.Add(kernel.NewDecimal(1, -2)))}
	}
	if other, ok := otherTraded(t, v); ok {
		return []reflect.Value{other}
	}
	other := reflect.New(v.Type()).Elem()
	switch v.Kind() { //nolint:exhaustive // the kinds that the formats have
	case reflect.String:
		other.SetString(v.String() + "9")
	case reflect.Bool:
		other.SetBool(!v.Bool())
	case reflect.Int, reflect.Int64:
		other.SetInt(v.Int() + 1)
	default:
		t.Fatalf("a part of kind %s: the test knows no other value of it", v.Kind())
	}
	return []reflect.Value{other}
}

// otherTraded returns another ISIN, quantity, day, time or currency than v, and says whether it is one.
func otherTraded(t *testing.T, v reflect.Value) (reflect.Value, bool) {
	t.Helper()
	switch was := v.Interface().(type) {
	case ledger.ISIN:
		// wholeReapproval has the first two.
		ins, err := brokertest.Instruments(3)
		noErr(t, "the instruments", err)
		return reflect.ValueOf(ins[2].ISIN), true
	case fiefs.RuleSet:
		return reflect.ValueOf(rulesOf(t, was.Spec().MaxIntents+2)), true
	case kernel.Quantity:
		return reflect.ValueOf(was.Add(quantity(1))), true
	case kernel.Date:
		return reflect.ValueOf(was.AddDays(1)), true
	case time.Time:
		return reflect.ValueOf(was.Add(time.Second)), true
	case kernel.Currency:
		usd, err := kernel.ParseCurrency("USD")
		noErr(t, "the currency", err)
		return reflect.ValueOf(usd), true
	}
	return reflect.Value{}, false
}

// TestThesisHashIsTheSameOnBothSides checks that the page works out the hash of a thesis's
// text as the core does: it shows no text otherwise, and nobody could approve a fief.
func TestThesisHashIsTheSameOnBothSides(t *testing.T) {
	t.Parallel()
	whole := thesis.Draft{
		Statement: "Demand for chips lasts, żółć.", Instruments: []string{"AAA", "BBB"}, Horizon: thesis.HorizonShortTerm,
		Invalidation: []string{"Orders fall."}, Sources: []string{"A report.", "Another."},
	}
	if n := reflect.TypeFor[thesis.Draft]().NumField(); n != reflect.TypeFor[approvals.ThesisText]().NumField() || n != 5 {
		t.Errorf("a draft has %d fields: put the new one in approvals.ThesisText and here", n)
	}
	for _, d := range []thesis.Draft{whole, {}, {Horizon: thesis.HorizonLongTerm}, {Instruments: whole.Instruments}, {Sources: whole.Instruments}} {
		shown := approvals.ThesisText{Statement: d.Statement, Instruments: d.Instruments, Horizon: string(d.Horizon), Invalidation: d.Invalidation, Sources: d.Sources}
		if shown.SHA256() != d.SHA256() {
			t.Errorf("the page hashes %+v as %s, the core as %s", d, shown.SHA256(), d.SHA256())
		}
	}
}
