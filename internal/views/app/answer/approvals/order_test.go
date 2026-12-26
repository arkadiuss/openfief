package approvals

import (
	"errors"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

func order() Order {
	return Order{
		Fief: "fief-1", Agent: "agent-1", Sleeve: "sleeve-1", Thesis: "thesis-1", Account: "account-1", Intent: Quote("buy-1"), ThesisVersion: 2,
		Side: SideBuy, ISIN: "XX0000000001", Symbol: Quote("AAA"), Units: "3", Limit: Amount{"101.5", "PLN"}, Fee: Amount{"5", "PLN"}, ExpiresAt: "2026-12-01T08:30:00.000120Z",
	}
}

const orderText = `{"fief":"fief-1","agent":"agent-1","sleeve":"sleeve-1","thesis":"thesis-1","account":"account-1","intentQuoted":"\"buy-1\"","thesisVersion":2,` +
	`"side":"buy","isin":"XX0000000001","symbolQuoted":"\"AAA\"","units":"3","limitPrice":{"amount":"101.5","currency":"PLN"},"feeReserved":{"amount":"5","currency":"PLN"},"expiresAt":"2026-12-01T08:30:00.000120Z"}`

// TestOrderStays checks the exact text of an order, also of one with no expiry whose agent
// gave it a name that hides something.
func TestOrderStays(t *testing.T) {
	t.Parallel()
	checkText(t, order(), orderText)
	odd := order()
	odd.Intent, odd.ExpiresAt, odd.Side = Quote("a\nb\u202e"), "", SideSell
	checkText(t, odd, strings.NewReplacer("buy-1", `a\\nb\\u202e`, "2026-12-01T08:30:00.000120Z", "", `"buy"`, `"sell"`).Replace(orderText))
}

// TestOrderSaysWhatItTrades checks that nothing is written or read that leaves a part of the
// order open.
func TestOrderSaysWhatItTrades(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ old, with string }{
		"no fief":              {`"fief":"fief-1"`, `"fief":""`},
		"no account":           {"account-1", ""},
		"an agent of two rows": {"agent-1", `agent\n1`},
		"no name":              {"buy-1", ""},
		"a bare name":          {`\"buy-1\"`, "buy-1"},
		"another side":         {`"side":"buy"`, `"side":"short"`},
		"no ISIN":              {"XX0000000001", ""},
		"no symbol":            {`\"AAA\"`, `\"\"`},
		"a bare symbol":        {`\"AAA\"`, "AAA"},
		"a symbol that hides":  {`\"AAA\"`, `\"A\\u202eA\"`},
		"no fee":               {`"amount":"5"`, `"amount":""`},
		"a fee below none":     {`"amount":"5"`, `"amount":"-5"`},
		"another fee currency": {`"5","currency":"PLN"`, `"5","currency":"EUR"`},
		"no units":             {`"units":"3"`, `"units":""`},
		"units said otherwise": {`"units":"3"`, `"units":"3.0"`},
		"no currency":          {"PLN", ""},
		"another time":         {"00.000120Z", "00Z"},
	} {
		text := strings.Replace(orderText, tt.old, tt.with, 1)
		if text == orderText {
			t.Fatalf("%s: the text is unchanged", name)
		}
		if _, err := Decode[Order]([]byte(text)); !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
		}
	}
	long := order()
	long.Intent = Quote(strings.Repeat("x", MaxContent))
	if _, err := Encode(long); !errors.Is(err, ErrTooLong) {
		t.Errorf("with a name of %d letters: %v, want ErrTooLong", MaxContent, err)
	}
}

// TestOrderSubjectNamesAnyIntent checks that every intent has a subject of its own that a
// request can name.
func TestOrderSubjectNamesAnyIntent(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, id := range []string{"buy-1", "buy-2", "a\nb", strings.Repeat("x", MaxContent)} {
		subject := OrderSubject(id)
		if !kernel.IsRecordID(subject) || seen[subject] || subject != OrderSubject(id) {
			t.Errorf("the subject of %.10q is %q", id, subject)
		}
		seen[subject] = true
	}
}
