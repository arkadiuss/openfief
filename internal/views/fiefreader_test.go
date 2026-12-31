package views_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/views"
)

// wholeFief has every field that a reader isn't given, and every other whose value is easy to set.
func wholeFief(t *testing.T) views.Fief {
	t.Helper()
	var f views.Fief
	v := reflect.ValueOf(&f).Elem()
	for _, field := range v.Fields() {
		switch field.Kind() { //nolint:exhaustive // the other kinds are filled below or by hand
		case reflect.String:
			field.SetString("text")
		case reflect.Bool:
			field.SetBool(true)
		case reflect.Int:
			field.SetInt(1)
		case reflect.Pointer:
			field.Set(reflect.New(field.Type().Elem()))
		case reflect.Slice:
			field.Set(reflect.MakeSlice(field.Type(), 1, 1))
		default:
		}
	}
	f.Lease, f.Since, f.AgentImageSince, f.HandedOverAt = money(t, "1", "EUR"), time.Unix(1, 0), time.Unix(1, 0), time.Unix(1, 0)
	f.Usage.Cost = f.Lease
	f.Thesis.ID = "thesis"
	return f
}

// TestEachFieldOfAFiefIsAReadersOrTheOwners names what a reader isn't given. A field that is new fails
// here until it is given in ForReader or named here as the owner's.
func TestEachFieldOfAFiefIsAReadersOrTheOwners(t *testing.T) {
	t.Parallel()
	owners := []string{"Disputed", "ExitLacks", "OpenOrders", "Thesis"}
	f := wholeFief(t)
	given := f.ForReader()
	from, to := reflect.ValueOf(f), reflect.ValueOf(given)
	for i := range from.NumField() {
		name := from.Type().Field(i).Name
		if from.Field(i).IsZero() {
			t.Errorf("wholeFief leaves %s empty", name)
		}
		if to.Field(i).IsZero() != slices.Contains(owners, name) {
			t.Errorf("%s: given %v", name, !to.Field(i).IsZero())
		}
	}
	if !given.ThesisWithheld || given.Voided != views.FiefVoidedWithheld {
		t.Errorf("withheld %v, voided %q", given.ThesisWithheld, given.Voided)
	}
}

func TestAReaderIsntToldWhatAKillHasLeftToDo(t *testing.T) {
	t.Parallel()
	at := time.Unix(1, 0)
	f := views.Fief{Kills: []views.FiefKill{{At: at, Unfinished: true}, {Agent: "a", At: at, Uncertain: true}, {Sleeve: "s", At: at}}}
	given := f.ForReader()
	if diff := cmp.Diff([]views.FiefKill{{At: at}, {Sleeve: "s", At: at}}, given.Kills); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
	if given.Voided != "" {
		t.Errorf("an approval that wasn't voided reads as %q", given.Voided)
	}
}

func TestAnOrdersAliasHasNothingOfItsID(t *testing.T) {
	t.Parallel()
	const id = "buy-before-margins-rise.mark"
	alias := views.FiefOrderAlias(id)
	if alias != views.FiefOrderAlias(id) || alias == views.FiefOrderAlias("other") || strings.Contains(alias, "margins") {
		t.Errorf("the alias is %q", alias)
	}
	f := views.Fief{Reservations: []views.FiefReservation{{ID: id, Owners: true}}}
	o := views.FiefOrder{ID: id, Unaccounted: "forgotten", ThesisVersion: 2, Fills: []views.FiefFill{{ID: id + "-fill"}}}
	if got := f.ForReader().Reservations[0]; got.ID != alias || !got.Owners {
		t.Errorf("the reservation is %+v", got)
	}
	if diff := cmp.Diff(views.FiefOrder{ID: alias, Unaccounted: "forgotten", ThesisVersion: 2, Fills: []views.FiefFill{{}}}, o.ForReader(), cmp.AllowUnexported(kernel.Decimal{}, kernel.Quantity{}, kernel.Money{})); diff != "" {
		t.Errorf("the order (-want +got):\n%s", diff)
	}
	if f.Reservations[0].ID != id || o.Fills[0].ID != id+"-fill" {
		t.Error("the fief or the order itself changed")
	}
}

func TestAnEntryForAReaderKeepsWhyToTheOwner(t *testing.T) {
	t.Parallel()
	voided := views.FiefHistoryEntry{Transition: &views.FiefTransition{From: "approved", To: "proposed", Voided: "taken_back"}}
	if got := voided.ForReader().Transition; got.Voided != views.FiefVoidedWithheld || got.To != "proposed" || voided.Transition.Voided != "taken_back" {
		t.Errorf("voided: %+v, and the entry itself %+v", got, voided.Transition)
	}
	suspended := views.FiefHistoryEntry{Transition: &views.FiefTransition{To: "suspended", Suspension: "kill"}}
	if diff := cmp.Diff(suspended, suspended.ForReader()); diff != "" {
		t.Errorf("suspended (-want +got):\n%s", diff)
	}
	breach := views.FiefHistoryEntry{Breach: &views.FiefBreach{Kind: "past_lease", Fill: "buy-before-margins-rise.mark-fill"}}
	if diff := cmp.Diff(views.FiefHistoryEntry{Breach: &views.FiefBreach{Kind: "past_lease"}}, breach.ForReader()); diff != "" {
		t.Errorf("breach (-want +got):\n%s", diff)
	}
}

func TestAThesisAtAVersion(t *testing.T) {
	t.Parallel()
	all := views.NewFiefThesis("t", []views.FiefThesisVersion{{Version: 1, Statement: "one"}, {Version: 2, Statement: "two"}}, 1)
	got, ok := all.At(1)
	if !ok || got.Text.Statement != "one" || got.Latest != 1 || len(got.Versions) != 1 || got.Approved != 1 {
		t.Errorf("at 1: %+v, %v", got, ok)
	}
	if got, ok := all.At(3); ok || got.ID != "" {
		t.Errorf("at 3: %+v, %v", got, ok)
	}
}
