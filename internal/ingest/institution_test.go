package ingest_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest"
)

func TestCurrentInstitution(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in, want ingest.InstitutionID
	}{
		{name: "the treasury bond registry's earlier ID", in: "treasury-bonds", want: "pl-treasury-bonds"},
		{name: "its ID today", in: "pl-treasury-bonds", want: ingest.TreasuryBonds},
		{name: "another institution", in: "xtb", want: "xtb"},
		{name: "one that only starts like it", in: "treasury-bonds-2", want: "treasury-bonds-2"},
		{name: "none", in: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ingest.CurrentInstitution(tt.in); got != tt.want {
				t.Errorf("CurrentInstitution(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
