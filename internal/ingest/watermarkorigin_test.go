package ingest_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest"
)

// TestWatermarkOriginNext checks which plugin gets the watermark an instance kept: the one
// it came from, also after an update, for as long as the grant approves as much.
func TestWatermarkOriginNext(t *testing.T) {
	t.Parallel()
	told := ingest.WatermarkOrigin{Repository: "registry.invalid/prices", Signer: "OpenFiefCI/ci", MarketData: true, FiefInstruments: true}
	with := func(change func(*ingest.WatermarkOrigin)) ingest.WatermarkOrigin {
		o := told
		change(&o)
		return o
	}
	noFiefs := with(func(o *ingest.WatermarkOrigin) { o.FiefInstruments = false })
	noSigner := with(func(o *ingest.WatermarkOrigin) { o.Signer = "" })
	other := with(func(o *ingest.WatermarkOrigin) { o.Repository = "registry.invalid/other" })
	otherSigner := with(func(o *ingest.WatermarkOrigin) { o.Signer = "Owner/someone" })
	for _, tt := range []struct {
		name            string
		kept, now, then ingest.WatermarkOrigin
		keeps           bool
	}{
		{name: "the same plugin, updated or not", kept: told, now: told, then: told, keeps: true},
		{name: "the first sync after the upgrade", now: told, then: told, keeps: true},
		{name: "a broker's connector", keeps: true},
		{name: "a broker's connector that asks for market data now", now: noFiefs, then: noFiefs, keeps: true},
		{name: "fiefs approved since", kept: noFiefs, now: told, then: told, keeps: true},
		{name: "fiefs no longer approved", kept: told, now: noFiefs, then: noFiefs},
		{name: "market data no longer approved", kept: told},
		{name: "another repository", kept: told, now: other, then: other},
		{name: "another signer", kept: told, now: otherSigner, then: otherSigner},
		{name: "the signer isn't known now", kept: told, now: noSigner, then: told, keeps: true},
		{name: "the signer wasn't known", kept: noSigner, now: told, then: told, keeps: true},
		{name: "another repository, its signer unknown", kept: told, now: with(func(o *ingest.WatermarkOrigin) { o.Repository, o.Signer = "", "" }), then: with(func(o *ingest.WatermarkOrigin) { o.Repository, o.Signer = "", "" })},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if then, keeps := tt.kept.Next(tt.now); then != tt.then || keeps != tt.keeps {
				t.Errorf("Next = %+v, %t, want %+v, %t", then, keeps, tt.then, tt.keeps)
			}
		})
	}
}
