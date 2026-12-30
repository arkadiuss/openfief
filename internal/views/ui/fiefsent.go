package ui

import (
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// sentValue is what the owner sent for a field of a form.
type sentValue struct{ Label, Text string }

// sentBeside returns what sent has otherwise than now, the form of the fief as it is.
func sentBeside(now, sent *fiefForm, f *fiefRow) []sentValue {
	currency := " " + f.GetLease().GetCurrency()
	var out []sentValue
	for _, v := range []struct{ label, now, sent, unit string }{
		{"New lease", now.Lease, sent.Lease, currency},
		{"Mode", labelOf(now.Mode, modeOptions("", true)), labelOf(sent.Mode, modeOptions("", true)), ""},
		{listedLabel, oneLine(now.Instruments), oneLine(sent.Instruments), ""},
		{largestLabel, now.Largest, sent.Largest, currency},
		{bandLabel, now.Band, sent.Band, "%"},
		{rateLabel(ruleWindow(f.GetRules())), now.Rate, sent.Rate, ""},
		{turnoverLabel, now.Turnover, sent.Turnover, currency},
		{"The rules end", now.Until, sent.Until, ""},
		{"It may buy", yesNo(now.MayBuy), yesNo(sent.MayBuy), ""},
		{"It may sell", yesNo(now.MaySell), yesNo(sent.MaySell), ""},
		{"Gains", labelOf(now.Gains, gainsOptions("")), labelOf(sent.Gains, gainsOptions("")), ""},
		{ceilingLabel, now.Ceiling, sent.Ceiling, currency},
		{limitLabel, now.Drawdown, sent.Drawdown, "%"},
	} {
		if v.sent != "" && !sameTyped(v.now, v.sent) {
			out = append(out, sentValue{v.label, v.sent + v.unit})
		}
	}
	return out
}

// sameTyped reports whether two fields say the same, whatever way a number in them is written.
func sameTyped(a, b string) bool {
	x, sureX := typedNumber(a)
	y, sureY := typedNumber(b)
	m, errX := kernel.ParseDecimal(x)
	n, errY := kernel.ParseDecimal(y)
	if sureX && sureY && errX == nil && errY == nil {
		return m.Equal(n)
	}
	return strings.TrimSpace(a) == strings.TrimSpace(b)
}

// oneLine writes the instruments of a form, one to a line there, in one line.
func oneLine(lines string) string {
	return strings.Join(strings.FieldsFunc(lines, func(r rune) bool { return r == '\n' || r == '\r' }), ", ")
}

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// labelOf is the label of the option key, empty for none.
func labelOf(key string, of []fiefOption) string {
	for i := range of {
		if of[i].Key == key {
			return of[i].Label
		}
	}
	return ""
}
