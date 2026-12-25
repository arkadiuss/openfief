package attention_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/attention"
	attentionapp "github.com/arkadiuss/openfief/internal/attention/app"
	"github.com/arkadiuss/openfief/internal/ingest"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
)

func TestGroupOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		kind attention.Kind
		want attention.Group
	}{
		{attention.KindTickerUnconfirmed, attention.GroupDataComingIn},
		{attention.KindBrokerAccountUnmapped, attention.GroupDataComingIn},
		{attention.KindSyncFailing, attention.GroupDataComingIn},
		{attention.KindPricesMissing, attention.GroupDataComingIn},
		{attention.KindImportProblems, attention.GroupDataComingIn},
		{ingest.KindUndeclaredDeliveries, attention.GroupDataComingIn},
		{ingest.KindUndeclaredCrossCheckPrices, attention.GroupDataComingIn},
		{valuationapp.GapKind, attention.GroupDataComingIn},
		{attention.KindAuditLogBehind, attention.GroupDataComingIn},
		{attention.KindAssertionFlagged, attention.GroupNumbersToCheck},
		{attention.KindCashCheckpointMismatch, attention.GroupNumbersToCheck},
		{attention.KindPriceCheckFlagged, attention.GroupNumbersToCheck},
		{attention.KindTransferBroken, attention.GroupDecisions},
		{attention.KindPasskeyAdded, attention.GroupDecisions},
		{attention.KindTransferSuggested, attention.GroupDecisions},
		{attention.KindSettingMissing, attention.GroupDecisions},
		{attention.KindInstrumentUnclassified, attention.GroupDecisions},
		{attention.KindBondFeeAssumed, attention.GroupDecisions},
		{"model-route-broken", attention.GroupDecisions},
		{"model-target-proposal", attention.GroupDecisions},
		{"maintainer-failing", attention.GroupDecisions},
		{attention.KindViewPluginUngranted, attention.GroupDecisions},
		{"some-later-check", attention.GroupDecisions},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			t.Parallel()
			if got := attention.GroupOf(tt.kind); got != tt.want {
				t.Errorf("GroupOf = %v, want %v", got, tt.want)
			}
		})
	}
	names := map[attention.Group]string{
		attention.GroupDataComingIn: "data-coming-in", attention.GroupNumbersToCheck: "numbers-to-check",
		attention.GroupDecisions: "decisions", 0: "Group(0)",
	}
	for g, name := range names {
		if got := g.String(); got != name {
			t.Errorf("%d.String() = %q, want %q", int(g), got, name)
		}
	}
}

func TestScopeOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		kind    attention.Kind
		subject string
		detail  string
		want    attention.Scope
	}{
		{
			name: "a holding's balance assertion", kind: attention.KindAssertionFlagged, subject: "acc-1/2026-03-02/XX0000000001/SYNT",
			want: attention.Scope{Account: "acc-1", Instrument: "XX0000000001"},
		},
		{
			name: "a cash balance assertion", kind: attention.KindAssertionFlagged, subject: "acc-1/2026-03-02/cash:PLN",
			want: attention.Scope{Account: "acc-1"},
		},
		{
			name: "a mismatched cash checkpoint", kind: attention.KindCashCheckpointMismatch, subject: "acc-1/2026-03-31/PLN",
			want: attention.Scope{Account: "acc-1"},
		},
		{
			name: "a price check", kind: attention.KindPriceCheckFlagged, subject: "XX0000000001/SYNT",
			want: attention.Scope{Instrument: "XX0000000001"},
		},
		{
			name: "an instrument to classify", kind: attention.KindInstrumentUnclassified, subject: "XX0000000001",
			want: attention.Scope{Instrument: "XX0000000001"},
		},
		{
			name: "an assumed bond fee", kind: attention.KindBondFeeAssumed, subject: "PLEDO1137006",
			want: attention.Scope{Instrument: "PLEDO1137006"},
		},
		{
			name: "a price series gap", kind: valuationapp.GapKind, subject: "acc-2/prices/XX0000000001/SYNT",
			want: attention.Scope{Account: "acc-2", Instrument: "XX0000000001"},
		},
		{
			name: "an FX series gap", kind: valuationapp.GapKind, subject: "acc-2/fx_rates/USD",
			want: attention.Scope{Account: "acc-2"},
		},
		{
			name: "an unmapped broker account names its instance only", kind: attention.KindBrokerAccountUnmapped, subject: "ibkr-main/U0000001",
			want: attention.Scope{Instance: "ibkr-main"},
		},
		{
			name: "missing prices are their instance's", kind: attention.KindPricesMissing, subject: "eodhd/quota-used-up",
			want: attention.Scope{Instance: "eodhd"},
		},
		{
			name: "a broken model route is tied to no account", kind: "model-route-broken", subject: "ask/llm/vendor/synthetic-8b",
			want: attention.Scope{},
		},
		{name: "an ungranted view plugin is tied to no account or connector", kind: attention.KindViewPluginUngranted, subject: "ghostfolio"},
		{name: "an audit log that is behind is about the whole core", kind: attention.KindAuditLogBehind, subject: "audit-log"},
		{name: "a new passkey is tied to no account or connector", kind: attention.KindPasskeyAdded, subject: "00112233445566aa"},
		{name: "a maintainer's proposal is about the whole portfolio", kind: "model-target-proposal", subject: "00112233445566aa"},
		{name: "a failing maintainer is about the whole portfolio", kind: "maintainer-failing", subject: "maintainer"},
		{
			name: "a ticker", kind: attention.KindTickerUnconfirmed, subject: "xtb-main/CDR.PL",
			want: attention.Scope{Instance: "xtb-main"},
		},
		{
			name: "a failing sync", kind: attention.KindSyncFailing, subject: "xtb-main",
			want: attention.Scope{Instance: "xtb-main"},
		},
		{
			name: "undeclared deliveries", kind: ingest.KindUndeclaredDeliveries, subject: "bonds-main",
			want: attention.Scope{Instance: "bonds-main"},
		},
		{
			name: "undeclared cross-check prices", kind: ingest.KindUndeclaredCrossCheckPrices, subject: "flex-main",
			want: attention.Scope{Instance: "flex-main"},
		},
		{
			name: "import problems name the instance in the detail", kind: attention.KindImportProblems, subject: "b-1",
			detail: "xtb-main: 2 rows left out", want: attention.Scope{Instance: "xtb-main"},
		},
		{name: "import problems without an instance", kind: attention.KindImportProblems, subject: "b-1", detail: "2 rows"},
		{name: "a setting", kind: attention.KindSettingMissing, subject: "marginal-rate"},
		{
			name: "an IKE's missing earlier payments", kind: attention.KindSettingMissing, subject: attentionapp.EarlierPaymentsSetting + "/ike-1",
			want: attention.Scope{Account: "ike-1"},
		},
		{name: "a broken transfer", kind: attention.KindTransferBroken, subject: "test/w -> test/d"},
		{name: "a suggested transfer", kind: attention.KindTransferSuggested, subject: "test/w -> test/d"},
		{name: "a later check", kind: "some-later-check", subject: "acc-1/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			it := attention.Item{Kind: tt.kind, Subject: tt.subject, Changes: []attention.Change{{Seq: 1, State: attention.StateOpen, Detail: tt.detail}}}
			if diff := cmp.Diff(tt.want, attention.ScopeOf(&it)); diff != "" {
				t.Errorf("ScopeOf (-want +got):\n%s", diff)
			}
		})
	}
}
