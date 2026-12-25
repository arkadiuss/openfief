package connectrpc

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest/app"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// TestPriceVolume checks that a price keeps the volume it came with, that one without,
// as an older connector sends it, has none rather than zero, and that a volume that is
// no plain number of units is refused (D-273).
func TestPriceVolume(t *testing.T) {
	t.Parallel()
	of := func(volume string) *string { return &volume }
	for name, tt := range map[string]struct {
		volume *string
		want   string
		bad    bool
	}{
		"none":             {want: "none"},
		"zero":             {volume: of("0"), want: "0"},
		"a whole number":   {volume: of("12345"), want: "12345"},
		"parts of units":   {volume: of("0.25"), want: "0.25"},
		"negative":         {volume: of("-1"), bad: true},
		"empty":            {volume: of(""), bad: true},
		"with an exponent": {volume: of("1E9"), bad: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := priceFrom("p", &connectorv1.Price{
				Instrument: &connectorv1.Instrument{Isin: testISIN, Symbol: "TST"}, Date: "2026-03-02",
				Close: &connectorv1.Money{Amount: "12.34", Currency: "PLN"}, Volume: tt.volume,
			})
			if tt.bad {
				if !errors.Is(err, app.ErrInvalidDelivery) {
					t.Errorf("priceFrom: err = %v, want ErrInvalidDelivery", err)
				}
				return
			}
			volume := "none"
			if got.Volume != nil {
				volume = got.Volume.String()
			}
			if err != nil || volume != tt.want {
				t.Errorf("the volume = %s, %v; want %s", volume, err, tt.want)
			}
		})
	}
}
