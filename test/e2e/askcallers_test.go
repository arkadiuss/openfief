//go:build e2e

package e2e

import (
	"net/http"
	"testing"

	connectrpc "connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/plugins"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// checkOnlyTheUIAsks checks D-231's last clause on a real cluster
// (SCEN-core-ask-only-the-built-in-ui): the Ghostfolio view plugin, which the
// core admits to the services it serves view plugins, is refused at the Ask
// box's door with PERMISSION_DENIED before any session is read, and the
// built-in UI's token gets past it to the session check.
func checkOnlyTheUIAsks(t *testing.T, k *kube) {
	t.Helper()
	pod, err := k.runningPod(t.Context(), namespace, coreDeployment)
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + k.forwardPod(t, namespace, podPort{pod: pod, port: corePluginPort})
	ask := func(plugin string) connectrpc.Code {
		bearer := connectrpc.WithInterceptors(withBearer(k.token(t, plugins.ServiceAccountName(plugin), plugins.CoreAudience)))
		c := modelsv1connect.NewAskModelServiceClient(http.DefaultClient, base, bearer)
		_, err := c.AskQuestion(t.Context(), connectrpc.NewRequest(&modelsv1.AskQuestionRequest{
			Origin: "http://" + enrollHost, SessionToken: unissued, Question: "how much is it worth?",
		}))
		return connectrpc.CodeOf(err)
	}
	if got := ask(gfInstance); got != connectrpc.CodePermissionDenied {
		t.Errorf("the Ghostfolio view plugin's AskQuestion: code %v, want permission_denied", got)
	}
	if got := ask(uiPlugin); got != connectrpc.CodeUnauthenticated {
		t.Errorf("the built-in UI's AskQuestion with no session: code %v, want unauthenticated, past the plugin check", got)
	}
}
