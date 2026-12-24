package thesis_test

import (
	"reflect"
	"testing"

	"github.com/arkadiuss/openfief/internal/thesis"
)

// hashed is a draft with something in every field.
func hashed() *thesis.Draft {
	return &thesis.Draft{
		Statement: "Demand for chips lasts.", Instruments: []string{"AAA", "BBB"}, Horizon: thesis.HorizonLongTerm,
		Invalidation: []string{"Orders fall."}, Sources: []string{"A report."},
	}
}

// TestHashOfADraftStays checks that the hash of a stored draft is the one an owner may
// have signed before: a change of how it is written down would undo every approval.
func TestHashOfADraftStays(t *testing.T) {
	t.Parallel()
	const want = "8515cf2ef8fef89dee82f2ecaf7cb8214a8fad2f71a4aa0af332211cff84650c"
	if got := hashed().SHA256(); got != want {
		t.Errorf("SHA256() = %s, want %s", got, want)
	}
}

// TestHashCoversTheWholeDraft checks that no two drafts that differ have the same hash,
// whichever field differs and also when the same text moves from one place to the next.
func TestHashCoversTheWholeDraft(t *testing.T) {
	t.Parallel()
	seen := map[string]string{hashed().SHA256(): "the draft itself"}
	check := func(name string, d *thesis.Draft) {
		if other, twice := seen[d.SHA256()]; twice {
			t.Errorf("%s hashes as %s", name, other)
		}
		seen[d.SHA256()] = name
	}
	for i := range reflect.TypeFor[thesis.Draft]().NumField() {
		d := hashed()
		f := reflect.ValueOf(d).Elem().Field(i)
		name := reflect.TypeFor[thesis.Draft]().Field(i).Name
		if f.Kind() == reflect.String {
			f.SetString(f.String() + "x")
			check("another "+name, d)
			continue
		}
		f.Set(reflect.Append(f, reflect.ValueOf("x")))
		check("one more of "+name, d)
	}
	for name, edit := range map[string]func(*thesis.Draft){
		"the instruments as one":        func(d *thesis.Draft) { d.Instruments = []string{"AAABBB"} },
		"the instruments split anew":    func(d *thesis.Draft) { d.Instruments = []string{"AAAB", "BB"} },
		"the instruments turned around": func(d *thesis.Draft) { d.Instruments = []string{"BBB", "AAA"} },
		"a source as a condition": func(d *thesis.Draft) {
			d.Invalidation, d.Sources = append(d.Invalidation, d.Sources...), nil
		},
	} {
		d := hashed()
		edit(d)
		check(name, d)
	}
}
