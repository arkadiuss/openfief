package openfief_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"

	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1/agentv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// readableWake is a core that lets every wake be read and nothing else.
type readableWake struct {
	agentv1connect.UnimplementedAgentToolsServiceHandler
}

func (readableWake) GetWake(_ context.Context, req *connect.Request[agentv1.GetWakeRequest]) (*connect.Response[agentv1.GetWakeResponse], error) {
	return connect.NewResponse(&agentv1.GetWakeResponse{Wake: &agentv1.Wake{Id: req.Msg.GetWakeId()}}), nil
}

// readTimeout is how long a request may take to arrive at an agentServer.
const readTimeout = 100 * time.Millisecond

// TestAWakeOutlivesTheReadTimeout runs a wake for many times as long as a request
// may take to arrive: that limit, which every plugin's server has, ends with the
// request and cuts no wake, whichever protocol the core speaks.
func TestAWakeOutlivesTheReadTimeout(t *testing.T) {
	t.Parallel()
	for _, http2 := range []bool{false, true} {
		client := agentServer(t, http2, func(ctx context.Context, _ *openfief.Wake) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * readTimeout):
				return nil
			}
		})
		if err := wakeError(t, client, "w-1"); err != nil {
			t.Errorf("HTTP/2 %v: the wake was cut: %v", http2, err)
		}
	}
}

func muxOf(path string, h http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle(path, h)
	return mux
}
