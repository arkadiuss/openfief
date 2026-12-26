package connectrpc

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1/connectorv1connect"
)

// missing returns an entry of missing prices as a connector sends it.
func missing(kind connectorv1.MissingPricesKind, count uint32) *connectorv1.MissingPrices {
	return &connectorv1.MissingPrices{Kind: kind, Count: count}
}

// TestMissingPricesFrom checks that every kind of the contract has its own in
// the domain, that one this core doesn't know counts as another reason, and
// that the number of entries and each count are capped.
func TestMissingPricesFrom(t *testing.T) {
	t.Parallel()
	seen := map[ingest.MissingPricesKind]bool{}
	for number, name := range connectorv1.MissingPricesKind_name {
		kind := connectorv1.MissingPricesKind(number)
		got := missingPricesFrom([]*connectorv1.MissingPrices{missing(kind, 2)})
		if len(got) != 1 || got[0].Count != 2 {
			t.Fatalf("%s became %+v, want one entry of 2", name, got)
		}
		if number != 0 && seen[got[0].Kind] {
			t.Errorf("%s became %v, as another kind does", name, got[0].Kind)
		}
		seen[got[0].Kind] = number != 0 || seen[got[0].Kind]
	}
	const quota = connectorv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP
	for _, tt := range []struct {
		name string
		in   []*connectorv1.MissingPrices
		want []ingest.MissingPrices
	}{
		{name: "none"},
		{name: "a newer contract's kind", in: []*connectorv1.MissingPrices{missing(99, 3)}, want: []ingest.MissingPrices{{Kind: ingest.MissingOther, Count: 3}}},
		{
			name: "the largest count", in: []*connectorv1.MissingPrices{missing(quota, math.MaxUint32)},
			want: []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: ingest.MaxMissingPricesCount}},
		},
		{
			name: "too many entries", in: slices.Repeat([]*connectorv1.MissingPrices{missing(quota, 1)}, 10_000),
			want: []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: ingest.MaxMissingPricesEntries}},
		},
		{
			name: "secondary ones", in: []*connectorv1.MissingPrices{{Kind: quota, Count: 5, Secondary: 2}},
			want: []ingest.MissingPrices{{Kind: ingest.MissingQuotaUsedUp, Count: 5, Secondary: 2}},
		},
	} {
		if diff := cmp.Diff(tt.want, missingPricesFrom(tt.in)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", tt.name, diff)
		}
	}
}

// answering is a connector whose every sync answers delivery.
type answering struct {
	connectorv1connect.UnimplementedConnectorServiceHandler

	delivery *connectorv1.Delivery
}

func (a *answering) Sync(context.Context, *connect.Request[connectorv1.SyncRequest]) (*connect.Response[connectorv1.SyncResponse], error) {
	return connect.NewResponse(&connectorv1.SyncResponse{Delivery: a.delivery, Watermark: "w-2"}), nil
}

// noTokens gives a caller no token.
type noTokens struct{}

func (noTokens) TokenFor(context.Context, string) (string, error) { return "none", nil }

// serve serves a connector that answers delivery and returns its address.
func serve(t *testing.T, delivery *connectorv1.Delivery) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(connectorv1connect.NewConnectorServiceHandler(&answering{delivery: delivery}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestOlderConnectorStillSyncs syncs a connector from before missing_prices,
// which tells of a used-up quota as a problem, with this core: its prices and
// its problem arrive, and nothing is said of missing prices.
func TestOlderConnectorStillSyncs(t *testing.T) {
	t.Parallel()
	d := testDelivery()
	d.Problems = []*connectorv1.Problem{{Kind: connectorv1.ProblemKind_PROBLEM_KIND_UNSUPPORTED, Ref: "EODHD", Reason: "the request limit is used up"}}
	url := serve(t, d)
	c := NewClient(http.DefaultClient, func(string) (string, error) { return url, nil }, noTokens{})
	got, err := c.Sync(t.Context(), "eodhd", &app.SyncCall{ID: "b-1", Mode: ingest.ModeTransactions})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if len(got.Prices) != 1 || len(got.Mapping.Problems) != 1 || got.MissingPrices != nil || got.Watermark != "w-2" {
		t.Errorf("Sync = %d prices, problems %v, missing prices %v, watermark %q; want one price, its problem, none and w-2",
			len(got.Prices), got.Mapping.Problems, got.MissingPrices, got.Watermark)
	}
}

// olderResponse returns an empty SyncResponse of the contract as it was
// before missing_prices.
func olderResponse(t *testing.T) *dynamicpb.Message {
	t.Helper()
	file := protodesc.ToFileDescriptorProto(connectorv1.File_openfief_connector_v1_connector_proto)
	file.MessageType = slices.DeleteFunc(file.GetMessageType(), func(m *descriptorpb.DescriptorProto) bool { return m.GetName() == "MissingPrices" })
	file.EnumType = slices.DeleteFunc(file.GetEnumType(), func(e *descriptorpb.EnumDescriptorProto) bool { return e.GetName() == "MissingPricesKind" })
	for _, m := range file.GetMessageType() {
		if m.GetName() == "Delivery" {
			m.Field = slices.DeleteFunc(m.GetField(), func(f *descriptorpb.FieldDescriptorProto) bool { return f.GetName() == "missing_prices" })
		}
	}
	older, err := protodesc.NewFile(file, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("the older contract: %v", err)
	}
	return dynamicpb.NewMessage(older.Messages().ByName("SyncResponse"))
}

// TestOlderCoreStillSyncs has a core from before missing_prices sync a
// connector that sends them: it decodes the answer, with everything else of
// the delivery as it was sent.
func TestOlderCoreStillSyncs(t *testing.T) {
	t.Parallel()
	d := testDelivery()
	d.MissingPrices = []*connectorv1.MissingPrices{missing(connectorv1.MissingPricesKind_MISSING_PRICES_KIND_QUOTA_USED_UP, 5)}
	older := olderResponse(t)
	if older.Descriptor().Fields().ByName("delivery").Message().Fields().ByName("missing_prices") != nil {
		t.Fatal("the older contract has missing_prices")
	}
	c := connect.NewClient[connectorv1.SyncRequest, dynamicpb.Message](http.DefaultClient, serve(t, d)+connectorv1connect.ConnectorServiceSyncProcedure,
		connect.WithCodec(boundedCodec{}), connect.WithResponseInitializer(func(_ connect.Spec, message any) error {
			if m, ok := message.(*dynamicpb.Message); ok {
				*m = *dynamicpb.NewMessage(older.Descriptor())
			}
			return nil
		}))
	resp, err := c.CallUnary(t.Context(), connect.NewRequest(&connectorv1.SyncRequest{BatchId: "b-1"}))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	// What the older core reads: the known fields alone, as the core has them.
	var got connectorv1.SyncResponse
	b, err := proto.Marshal(withoutUnknown(resp.Msg))
	if err == nil {
		err = proto.Unmarshal(b, &got)
	}
	if err != nil {
		t.Fatalf("reading what the older core decoded: %v", err)
	}
	d.MissingPrices = nil
	if want := (&connectorv1.SyncResponse{Delivery: d, Watermark: "w-2"}); !proto.Equal(want, &got) {
		t.Errorf("the older core read %v, want %v", &got, want)
	}
}

// withoutUnknown drops the unknown fields of m's delivery and returns m.
func withoutUnknown(m *dynamicpb.Message) *dynamicpb.Message {
	m.Range(func(_ protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if sub, ok := v.Interface().(protoreflect.Message); ok {
			sub.SetUnknown(nil)
		}
		return true
	})
	return m
}
