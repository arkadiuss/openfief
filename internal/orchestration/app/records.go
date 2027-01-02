package app

import (
	"context"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// Why a figure of a review's records isn't known, besides the words of fiefs.ValueUnknownError.
const (
	// RecordFailed: reading it failed.
	RecordFailed = "failed"
	// RecordNotOpen: the fief had no open lease.
	RecordNotOpen = "not_open"
)

// Instrument is an instrument as a review's records and a fief's list name it.
type Instrument struct{ ISIN, Symbol string }

// Unknown is why a figure isn't known; the zero Unknown is of a figure that is. Where a price of an
// instrument is what lacks, it names the instrument and the day the figure was for, which had no price to
// be had of it.
type Unknown struct {
	Why        string
	Instrument Instrument
	Day        kernel.Date
}

// ReviewRecords are the core's own figures of a fief as they stood when its agent's review was written
// (D-320). They are stored with the review and never worked out again: a price or a fill that is corrected
// later would change them unseen. A figure the core couldn't tell then is not known, with why, never zero.
type ReviewRecords struct {
	// Value is what the fief was worth, nil when ValueUnknown says why that wasn't known.
	Value        *RecordedValue
	ValueUnknown Unknown
	// Fall is how far the value was below the peak, in percent of the peak, nil when FallUnknown says why.
	Fall        *kernel.Decimal
	FallUnknown Unknown
	// DrawdownLimit is the fief's then, in percent of its peak, zero for none, which LimitUnknown being set
	// doesn't say.
	DrawdownLimit kernel.Decimal
	LimitUnknown  Unknown
	// Holdings are what the fief held, unless HoldingsUnknown says why that isn't known.
	Holdings        []RecordedHolding
	HoldingsUnknown Unknown
}

// Limit returns the drawdown limit, nil when the fief had none or it isn't known.
func (r *ReviewRecords) Limit() *kernel.Decimal {
	if r.DrawdownLimit.IsZero() {
		return nil
	}
	return &r.DrawdownLimit
}

// RecordedValue is a fief's value as its drawdown limit is checked by it, by the latest prices there were.
type RecordedValue struct {
	Value, Peak kernel.Money
	// PricedOn is the day of the oldest price behind it, zero for a fief that held only cash. ByOldPrices says
	// that one was too old for the value to raise the peak.
	PricedOn    kernel.Date
	ByOldPrices bool
}

// RecordedHolding is what the fief held of an instrument, and what it had cost.
type RecordedHolding struct {
	Instrument Instrument
	Units      kernel.Quantity
	Cost       kernel.Money
}

// Figures tells what a fief's records say now, as its page does. It reads in the transaction ctx carries.
// With an error it returns what it could read.
type Figures interface {
	Figures(ctx context.Context, fief fiefs.ID) (ReviewRecords, error)
}

// recordsOf returns the records of the fief to store with its review, in the transaction ctx carries. An
// agent's review never fails for them: they are read apart, so that a read that fails takes nothing else
// with it, and what couldn't be read is not known. Figures logs why.
func (s *Wakes) recordsOf(ctx context.Context, fief fiefs.ID) (*ReviewRecords, error) {
	var out ReviewRecords
	failed := s.Store.InTx(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.Figures.Figures(ctx, fief)
		return err //nolint:wrapcheck // it only rolls the reading back
	})
	today, dayErr := kernel.NewDate(s.Now().In(s.Location).Date())
	if dayErr != nil {
		return nil, dayErr //nolint:wrapcheck // the kernel says what it did
	}
	out.settle(failed == nil, today)
	return &out, nil
}

// settle gives each figure that is not known its reason, and a missing price its day, today. read says
// that the reading didn't fail.
func (r *ReviewRecords) settle(read bool, today kernel.Date) {
	why := Unknown{Why: RecordFailed}
	if read {
		why.Why = RecordNotOpen
	}
	if !read && r.nothingRead() {
		r.HoldingsUnknown, r.LimitUnknown = why, why
	}
	r.settleValue(why, today)
	r.settleFall()
}

// nothingRead says that a reading that failed got nothing at all, so the holdings and the limit are unread.
func (r *ReviewRecords) nothingRead() bool {
	return len(r.Holdings) == 0 && r.Value == nil && r.ValueUnknown == (Unknown{})
}

func (r *ReviewRecords) settleValue(why Unknown, today kernel.Date) {
	if r.Value == nil && r.ValueUnknown.Why == "" {
		r.ValueUnknown = why
	}
	if r.ValueUnknown.Instrument != (Instrument{}) && r.ValueUnknown.Day.IsZero() {
		r.ValueUnknown.Day = today
	}
}

// settleFall gives a fall that isn't known the value's reason, which is what hides it.
func (r *ReviewRecords) settleFall() {
	if r.Fall != nil || r.FallUnknown.Why != "" {
		return
	}
	r.FallUnknown = r.ValueUnknown
	if r.FallUnknown.Why == "" {
		r.FallUnknown.Why = RecordFailed
	}
}
