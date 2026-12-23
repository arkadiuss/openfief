package identity_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/identity"
)

// chainAt is when the first entry of the synthetic chains was made.
func chainAt() time.Time { return time.Date(2026, time.March, 2, 10, 0, 0, 123_456_000, time.UTC) }

// chained returns a chain of n synthetic entries with the IDs 1 to n, a
// minute apart, every other one through the outbox.
func chained(t *testing.T, n int) []identity.ChainedAuditEntry {
	t.Helper()
	var (
		head identity.AuditHead
		out  = make([]identity.ChainedAuditEntry, 0, n)
	)
	for i := range n {
		e := identity.AuditEntry{
			At:    chainAt().Add(time.Duration(i) * time.Minute),
			Actor: identity.Actor{Kind: identity.ActorOwner, ID: "0123456789abcdef"}, Action: identity.ActionGrantCreated, Outcome: identity.OutcomeOK,
			Refs: []identity.Ref{{Kind: identity.RefViewPlugin, ID: "ui"}, {Kind: identity.RefHousehold, ID: "home"}},
		}
		var job *int64
		if i%2 == 1 {
			id := int64(40 + i)
			job = &id
		}
		c, err := head.Chain(&e, int64(i+1), job)
		if err != nil {
			t.Fatalf("Chain: %v", err)
		}
		head = identity.AuditHead{ID: c.Seq, Hash: c.Hash}
		out = append(out, c)
	}
	return out
}

// rehash gives e the hash of its fields, as someone who changed them and knows
// the encoding would.
func rehash(t *testing.T, e *identity.ChainedAuditEntry) {
	t.Helper()
	h, err := e.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash: %v", err)
	}
	e.Hash = h
}

// TestAuditHashVersion1IsFixed pins the encoding of version 1 to hashes
// computed outside this package: stored entries depend on it for ever, so a
// change that fails here needs a new version instead.
func TestAuditHashVersion1IsFixed(t *testing.T) {
	t.Parallel()
	entry := func(job *int64, upgraded bool, refs ...identity.Ref) identity.ChainedAuditEntry {
		return identity.ChainedAuditEntry{
			AuditEntry: identity.AuditEntry{
				Seq: 7, At: chainAt(), Actor: identity.Actor{Kind: identity.ActorSystem, ID: "core"}, Action: identity.ActionSignIn, Outcome: identity.OutcomeOK, Refs: refs,
			},
			Version: 1, OutboxJob: job, ChainedByUpgrade: upgraded, Previous: identity.AuditHash{31: 0xff},
		}
	}
	job := int64(41)
	for _, tc := range []struct {
		name  string
		entry identity.ChainedAuditEntry
		want  string
	}{
		{name: "no references", entry: entry(nil, false), want: "d40a9171539f1a8bc4f8e4d2fee19452ed106ed029431497f6de4d4944d53135"},
		{
			name: "an outbox job and two references", want: "6ff7bc547b2bee4098f681435586d5ba32037a3d590f39b49a958f9f525318be",
			entry: entry(&job, false, identity.Ref{Kind: identity.RefSession, ID: "0123456789abcdef"}, identity.Ref{Kind: identity.RefPerson, ID: "fedcba9876543210"}),
		},
		{name: "chained by the upgrade", entry: entry(nil, true), want: "b63ee638ae311a19c3c1c614debce18f3987c69a5fbc6d4670ed0b88fb575c2f"},
	} {
		got, err := tc.entry.ComputeHash()
		if err != nil || got.String() != tc.want {
			t.Errorf("%s: ComputeHash = %s, %v; want %s", tc.name, got, err, tc.want)
		}
	}
}

// TestAuditHashCoversEveryField checks that changing any one field of an
// entry changes its hash, and that text can't move between fields.
func TestAuditHashCoversEveryField(t *testing.T) {
	t.Parallel()
	otherJob := int64(99)
	for name, change := range map[string]func(e *identity.ChainedAuditEntry){
		"ID":                   func(e *identity.ChainedAuditEntry) { e.Seq++ },
		"time, by 1 µs":        func(e *identity.ChainedAuditEntry) { e.At = e.At.Add(time.Microsecond) },
		"actor kind":           func(e *identity.ChainedAuditEntry) { e.Actor.Kind = identity.ActorViewer },
		"actor ID":             func(e *identity.ChainedAuditEntry) { e.Actor.ID = "fedcba9876543210" },
		"action":               func(e *identity.ChainedAuditEntry) { e.Action = identity.ActionGrantRevoked },
		"outcome":              func(e *identity.ChainedAuditEntry) { e.Outcome = identity.OutcomeFailed },
		"no outbox job":        func(e *identity.ChainedAuditEntry) { e.OutboxJob = nil },
		"outbox job":           func(e *identity.ChainedAuditEntry) { e.OutboxJob = &otherJob },
		"outbox job zero":      func(e *identity.ChainedAuditEntry) { e.OutboxJob = new(int64) },
		"chained by upgrade":   func(e *identity.ChainedAuditEntry) { e.ChainedByUpgrade = true },
		"previous hash":        func(e *identity.ChainedAuditEntry) { e.Previous[0] ^= 1 },
		"a reference's kind":   func(e *identity.ChainedAuditEntry) { e.Refs[0].Kind = identity.RefPlugin },
		"a reference's ID":     func(e *identity.ChainedAuditEntry) { e.Refs[0].ID = "ghostfolio" },
		"a reference removed":  func(e *identity.ChainedAuditEntry) { e.Refs = e.Refs[:1] },
		"no references":        func(e *identity.ChainedAuditEntry) { e.Refs = nil },
		"references reordered": func(e *identity.ChainedAuditEntry) { slices.Reverse(e.Refs) },
		"text moved between fields": func(e *identity.ChainedAuditEntry) {
			e.Actor.Kind, e.Actor.ID = e.Actor.Kind+"0", e.Actor.ID[1:]
		},
	} {
		e := chained(t, 2)[1]
		change(&e)
		got, err := e.ComputeHash()
		if err != nil {
			t.Fatalf("%s: ComputeHash: %v", name, err)
		}
		if got == e.Hash {
			t.Errorf("%s: the hash is the same", name)
		}
	}
}

// check runs a whole check over entries, and returns its report and error.
func check(entries []identity.ChainedAuditEntry, kept *identity.AuditHead) (identity.AuditChainReport, error) {
	c := identity.NewAuditChainCheck(kept)
	for i := range entries {
		if err := c.Add(&entries[i]); err != nil {
			return c.Report(), err
		}
	}
	return c.Report(), c.Finish()
}

// TestAuditChainCheckFindsTheFirstDamage checks each kind of tampering with a
// chain of five entries: the check stops at the first damaged entry, names it
// and the damage, and reports the last good one before it.
func TestAuditChainCheckFindsTheFirstDamage(t *testing.T) {
	t.Parallel()
	type chain = []identity.ChainedAuditEntry
	for _, tc := range []struct {
		name   string
		tamper func(t *testing.T, c chain) chain
		entry  int64
		damage identity.AuditDamage
		good   int64
	}{
		{name: "a field changed", entry: 3, damage: identity.DamageChanged, good: 2, tamper: func(_ *testing.T, c chain) chain {
			c[2].Outcome = identity.OutcomeRefused
			return c
		}},
		{name: "a field and its hash changed", entry: 4, damage: identity.DamageBroken, good: 3, tamper: func(t *testing.T, c chain) chain {
			t.Helper()
			c[2].Outcome = identity.OutcomeRefused
			rehash(t, &c[2])
			return c
		}},
		{name: "a hash changed", entry: 3, damage: identity.DamageChanged, good: 2, tamper: func(_ *testing.T, c chain) chain {
			c[2].Hash[0] ^= 1
			return c
		}},
		{name: "two changed, the first is reported", entry: 2, damage: identity.DamageChanged, good: 1, tamper: func(_ *testing.T, c chain) chain {
			c[1].Actor.ID, c[3].Actor.ID = "fedcba9876543210", "fedcba9876543210"
			return c
		}},
		{name: "an entry removed", entry: 4, damage: identity.DamageBroken, good: 2, tamper: func(_ *testing.T, c chain) chain {
			return slices.Delete(c, 2, 3)
		}},
		{name: "the oldest removed", entry: 2, damage: identity.DamageStart, tamper: func(_ *testing.T, c chain) chain { return c[1:] }},
		{name: "an entry inserted", entry: 3, damage: identity.DamageBroken, good: 6, tamper: func(t *testing.T, c chain) chain {
			t.Helper()
			forged := c[1]
			forged.Seq, forged.Previous = 6, c[1].Hash
			rehash(t, &forged)
			return slices.Insert(c, 2, forged)
		}},
		{name: "two entries in each other's place", entry: 2, damage: identity.DamageChanged, good: 1, tamper: func(_ *testing.T, c chain) chain {
			c[1], c[2] = c[2], c[1]
			c[1].Seq, c[2].Seq = c[2].Seq, c[1].Seq
			return c
		}},
		{name: "two entries read in the other order", entry: 3, damage: identity.DamageBroken, good: 1, tamper: func(_ *testing.T, c chain) chain {
			c[1], c[2] = c[2], c[1]
			return c
		}},
		{name: "an unknown version", entry: 3, damage: identity.DamageVersion, good: 2, tamper: func(_ *testing.T, c chain) chain {
			c[2].Version = 2
			return c
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			report, err := check(tc.tamper(t, chained(t, 5)), nil)
			broken, ok := errors.AsType[*identity.AuditChainError](err)
			if !ok {
				t.Fatalf("the check's error = %v, want an AuditChainError", err)
			}
			if diff := cmp.Diff(&identity.AuditChainError{Entry: tc.entry, Damage: tc.damage}, broken); diff != "" {
				t.Errorf("the damage (-want +got):\n%s", diff)
			}
			if report.Head.ID != tc.good {
				t.Errorf("the last good entry = %d, want %d", report.Head.ID, tc.good)
			}
			if !strings.Contains(err.Error(), string(tc.damage)) {
				t.Errorf("the message %q does not name the damage %q", err, tc.damage)
			}
		})
	}
}

// TestAuditChainCheckOfAKeptHead checks what only a head kept elsewhere shows:
// a log cut off at the end, and one rewritten with every hash made again,
// both of which are valid chains by themselves.
func TestAuditChainCheckOfAKeptHead(t *testing.T) {
	t.Parallel()
	whole := chained(t, 5)
	headOf := func(e *identity.ChainedAuditEntry) *identity.AuditHead {
		return &identity.AuditHead{ID: e.Seq, Hash: e.Hash}
	}
	rewritten := slices.Clone(whole)
	rewritten[1].Outcome = identity.OutcomeFailed
	for i := 1; i < len(rewritten); i++ {
		rewritten[i].Previous = rewritten[i-1].Hash
		rehash(t, &rewritten[i])
	}
	for _, tc := range []struct {
		name    string
		entries []identity.ChainedAuditEntry
		kept    *identity.AuditHead
		want    *identity.AuditChainError
	}{
		{name: "an empty log"},
		{name: "a whole log", entries: whole},
		{name: "the head is still the newest", entries: whole, kept: headOf(&whole[4])},
		{name: "entries were added since", entries: whole, kept: headOf(&whole[2])},
		{name: "cut off, no head kept", entries: whole[:3]},
		{name: "cut off", entries: whole[:3], kept: headOf(&whole[4]), want: &identity.AuditChainError{Entry: 5, Damage: identity.DamageHeadMissing}},
		{name: "emptied", kept: headOf(&whole[4]), want: &identity.AuditChainError{Entry: 5, Damage: identity.DamageHeadMissing}},
		{name: "rewritten, no head kept", entries: rewritten},
		{name: "rewritten", entries: rewritten, kept: headOf(&whole[4]), want: &identity.AuditChainError{Entry: 5, Damage: identity.DamageHeadDiffers}},
		{name: "rewritten after the kept head", entries: rewritten, kept: headOf(&whole[0])},
	} {
		_, err := check(tc.entries, tc.kept)
		var got *identity.AuditChainError
		if err != nil {
			got, _ = errors.AsType[*identity.AuditChainError](err)
		}
		if diff := cmp.Diff(tc.want, got); diff != "" {
			t.Errorf("%s: the damage (-want +got):\n%s", tc.name, diff)
		}
	}
}

// TestAuditChainReport checks what a check counts, with the entries the
// upgrade chained told apart.
func TestAuditChainReport(t *testing.T) {
	t.Parallel()
	entries := chained(t, 5)
	for i := range entries {
		entries[i].ChainedByUpgrade = i < 2
		if i > 0 {
			entries[i].Previous = entries[i-1].Hash
		}
		rehash(t, &entries[i])
	}
	got, err := check(entries, nil)
	want := identity.AuditChainReport{Head: identity.AuditHead{ID: 5, Hash: entries[4].Hash}, Entries: 5, ByUpgrade: 2, UpgradedThrough: 2}
	if err != nil || got != want {
		t.Errorf("the report = %+v, %v; want %+v", got, err, want)
	}
}

func TestParseAuditHead(t *testing.T) {
	t.Parallel()
	digits := strings.Repeat("0a", 32)
	for _, tc := range []struct {
		name, in string
		ok       bool
	}{
		{name: "a head", in: "12:" + digits, ok: true},
		{name: "empty"},
		{name: "no hash", in: "12"},
		{name: "no ID", in: ":" + digits},
		{name: "ID zero", in: "0:" + digits},
		{name: "negative ID", in: "-1:" + digits},
		{name: "a plus sign", in: "+12:" + digits},
		{name: "upper case", in: "12:" + strings.ToUpper(digits)},
		{name: "a short hash", in: "12:" + digits[2:]},
		{name: "a long hash", in: "12:" + digits + "00"},
		{name: "not hex", in: "12:" + strings.Repeat("zz", 32)},
		{name: "something after", in: "12:" + digits + ":1"},
	} {
		h, err := identity.ParseAuditHead(tc.in)
		if tc.ok && (err != nil || h.String() != tc.in) {
			t.Errorf("%s: ParseAuditHead = %s, %v; want it back", tc.name, h, err)
		}
		if !tc.ok && !errors.Is(err, identity.ErrInvalidAuditHead) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, identity.ErrInvalidAuditHead)
		}
	}
}
