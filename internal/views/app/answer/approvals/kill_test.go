package approvals

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func killClear() KillClear {
	return KillClear{Scope: KillOfAgent, ID: Quote("agent-1"), Kill: 12, Since: "2026-12-01T08:30:00.000120Z"}
}

const killText = `{"scope":"agent","idQuoted":"\"agent-1\"","kill":12,"since":"2026-12-01T08:30:00.000120Z"}`

// TestKillClearStays checks the exact text of the clearing of a kill, and that a kill of
// everything and one of a name that no fief can have are written too: neither may be left
// that can't be cleared (D-275).
func TestKillClearStays(t *testing.T) {
	t.Parallel()
	checkText(t, killClear(), killText)
	everything, odd := killClear(), killClear()
	everything.Scope, everything.ID = KillOfEverything, Quote("")
	checkText(t, everything, strings.NewReplacer(`"agent"`, `"global"`, "agent-1", "").Replace(killText))
	odd.Scope, odd.ID = KillOfSleeve, Quote("a\nb\u202e")
	checkText(t, odd, strings.NewReplacer(`"agent"`, `"sleeve"`, "agent-1", `a\\nb\\u202e`).Replace(killText))
}

// TestKillClearNamesOneKill checks that nothing is written or read that doesn't say which kill
// it is and what that reaches.
func TestKillClearNamesOneKill(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ old, with string }{
		"another scope":         {`"scope":"agent"`, `"scope":"thesis"`},
		"no scope":              {`"scope":"agent"`, `"scope":""`},
		"no agent":              {"agent-1", ""},
		"everything of someone": {`"scope":"agent"`, `"scope":"global"`},
		"a bare name":           {`\"agent-1\"`, `agent-1`},
		"no number":             {`"kill":12`, `"kill":0`},
		"no time":               {"2026-12-01T08:30:00.000120Z", ""},
		"the first moment":      {"2026-12-01T08:30:00.000120Z", "0001-01-01T00:00:00.000000Z"},
		"a time to the second":  {"00.000120Z", "00Z"},
		"another zone":          {"000120Z", "000120+01:00"},
	} {
		text := strings.Replace(killText, tt.old, tt.with, 1)
		if text == killText {
			t.Fatalf("%s: the text is unchanged", name)
		}
		if _, err := Decode[KillClear]([]byte(text)); !errors.Is(err, ErrContent) {
			t.Errorf("with %s: %v, want ErrContent", name, err)
		}
	}
	if at, err := ReadMoment(WriteMoment(time.Date(2026, 12, 1, 9, 30, 0, 120000, time.FixedZone("", 3600)))); err != nil || WriteMoment(at) != killClear().Since {
		t.Errorf("a time read again is %s, %v", at, err)
	}
}
