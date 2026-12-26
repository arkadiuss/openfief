package approvals

import (
	"errors"
	"strings"
	"testing"
)

// TestReapprovalRefusesWhatIsNotWhole puts something wrong into each part of a reapproval
// that isn't a plain ID or word: neither side takes it.
func TestReapprovalRefusesWhatIsNotWhole(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*Reapproval){
		"no change of the fief":        func(r *Reapproval) { r.Suspension.Change = 0 },
		"breaches below zero":          func(r *Reapproval) { r.Suspension.Breaches = -1 },
		"differences below zero":       func(r *Reapproval) { r.Suspension.Differences = -1 },
		"no cause":                     func(r *Reapproval) { r.Suspension.Cause = "" },
		"a mode with a line break":     func(r *Reapproval) { r.To.Mode = "manual\nx" },
		"no gains setting before":      func(r *Reapproval) { r.Was.Gains = "" },
		"no limit":                     func(r *Reapproval) { r.To.DrawdownLimit = "" },
		"no limit before":              func(r *Reapproval) { r.Was.DrawdownLimit = "" },
		"no fall":                      func(r *Reapproval) { r.Worth.Fall = "a ninth" },
		"no value":                     func(r *Reapproval) { r.Worth.Value = Amount{} },
		"no peak":                      func(r *Reapproval) { r.Worth.Peak = Amount{} },
		"no day":                       func(r *Reapproval) { r.Worth.Oldest = "today" },
		"kills below zero":             func(r *Reapproval) { r.Suspension.Kills = -1 },
		"differences left out":         func(r *Reapproval) { r.Suspension.Standing = nil },
		"an unknown difference":        func(r *Reapproval) { r.Suspension.Standing[0].Kind = "other_units" },
		"a difference of zero units":   func(r *Reapproval) { r.Suspension.Standing[0].Short = "0" },
		"a difference of a word":       func(r *Reapproval) { r.Suspension.Standing[0].Short = "some" },
		"an order sent for nothing":    func(r *Reapproval) { r.Suspension.Standing[1].Units = "0" },
		"an order sent at no price":    func(r *Reapproval) { r.Suspension.Standing[1].Limit = nil },
		"an order sent for no units":   func(r *Reapproval) { r.Suspension.Standing[1].Units = "" },
		"an order sent in no currency": func(r *Reapproval) { r.Suspension.Standing[1].Limit = &Amount{Amount: "1"} },
		"a comparison at no time":      func(r *Reapproval) { r.Suspension.Compared = "today" },
		"a comparison in another zone": func(r *Reapproval) { r.Suspension.Compared = "2026-12-01T09:30:00+01:00" },
		"differences nobody compared":  func(r *Reapproval) { r.Suspension.Compared = "" },
		"a difference in no currency":  func(r *Reapproval) { r.Suspension.Standing[0].Currency = "money" },
		"a difference of an odd ISIN":  func(r *Reapproval) { r.Suspension.Standing[0].ISIN = "a b" },
		"a difference's bare intent":   func(r *Reapproval) { r.Suspension.Standing[0].Intent = "buy-1" },
		"a difference's bare order":    func(r *Reapproval) { r.Suspension.Standing[0].Order = "" },
		"a difference's bare symbol":   func(r *Reapproval) { r.Suspension.Standing[0].Symbol = "AAA" },
		"a top-up in no currency":      func(r *Reapproval) { r.TopUp = &Amount{Amount: "1"} },
		"orders left out":              func(r *Reapproval) { r.SettledOrders = nil },
		"fills left out":               func(r *Reapproval) { r.AnsweredFills = nil },
		"an unquoted intent":           func(r *Reapproval) { r.SettledOrders[0].Intent = "buy-1" },
		"an intent that breaks a line": func(r *Reapproval) { r.SettledOrders[0].Intent = "\"a\nb\"" },
		"an intent that hides letters": func(r *Reapproval) { r.SettledOrders[0].Intent = "\"a\u202eb\"" },
		"an intent quoted otherwise":   func(r *Reapproval) { r.SettledOrders[0].Intent = "`a`" },
		"an unquoted symbol":           func(r *Reapproval) { r.SettledOrders[0].Symbol = "AAA" },
		"an order without a side":      func(r *Reapproval) { r.SettledOrders[0].Side = "" },
		"an order of another side":     func(r *Reapproval) { r.SettledOrders[0].Side = "short" },
		"an order of no instrument":    func(r *Reapproval) { r.SettledOrders[0].ISIN = "" },
		"an order of no units":         func(r *Reapproval) { r.SettledOrders[0].Units = "" },
		"nothing said to be filled":    func(r *Reapproval) { r.SettledOrders[0].Filled = "" },
		"an order without a limit":     func(r *Reapproval) { r.SettledOrders[0].Limit = Amount{} },
		"an unquoted fill":             func(r *Reapproval) { r.AnsweredFills[0].Fill = "x" },
		"an unquoted broker's order":   func(r *Reapproval) { r.AnsweredFills[0].Order = "x" },
		"an unquoted account":          func(r *Reapproval) { r.AnsweredFills[0].Account = "x" },
		"an unquoted symbol of a fill": func(r *Reapproval) { r.AnsweredFills[0].Symbol = "" },
		"a fill of another side":       func(r *Reapproval) { r.AnsweredFills[0].Side = "x" },
		"a fill of an odd ISIN":        func(r *Reapproval) { r.AnsweredFills[0].ISIN = "a b" },
		"a fill of no units":           func(r *Reapproval) { r.AnsweredFills[0].Units = "" },
		"a fill at no price":           func(r *Reapproval) { r.AnsweredFills[0].Price = Amount{} },
	} {
		r := reapproval()
		edit(&r)
		if _, err := Encode(r); !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
		}
	}
}

// TestReapprovalHasRoomForWhatWasSettled checks that a reapproval may name far more than
// the other contents have room for, and has a limit of its own.
func TestReapprovalHasRoomForWhatWasSettled(t *testing.T) {
	t.Parallel()
	r := reapproval()
	r.SettledOrders[0].Intent = Quote(strings.Repeat("a", 2*MaxContent))
	b, err := Encode(r)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if _, err = Decode[Reapproval](b); err != nil {
		t.Errorf("Decode: %v", err)
	}
	r.SettledOrders[0].Intent = Quote(strings.Repeat("a", MaxListing))
	if _, err := Encode(r); !errors.Is(err, ErrContent) {
		t.Errorf("a longer one: %v, want ErrContent", err)
	}
	if _, err := Encode(r); !errors.Is(err, ErrTooLong) {
		t.Errorf("a longer one: %v, want ErrTooLong", err)
	}
}

// TestQuoteHidesNothing checks that a text comes back from its quoted form, which is
// printable ASCII whatever is in the text.
func TestQuoteHidesNothing(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"", "buy-1", `a "b" \ c`, "a\nMode: manual", "a\u202eb\u200b", "żółć", "\x00\x7f", "\xff"} {
		q := Quote(s)
		if strings.ContainsFunc(q, func(r rune) bool { return r < ' ' || r > '~' }) {
			t.Errorf("%q is quoted as %q", s, q)
		}
		if back, err := Unquote(q); err != nil || back != s {
			t.Errorf("%q comes back as %q, %v", s, back, err)
		}
	}
}
