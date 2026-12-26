//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/arkadiuss/openfief/internal/plugins"
)

const (
	// replacedPlugin is the instance TestReplacedPluginsTokensAreRefused installs twice.
	replacedPlugin = "nbp-replaced"
	// replacedHold is the finalizer that keeps the first install's pod shutting down.
	replacedHold = "openfief.io/e2e-hold"
	// replacedEvery is how often the second install is tried while the first is still there.
	replacedEvery = 100 * time.Millisecond
	// replacedRemembered is longer than the ten seconds an API server remembers that a token
	// was good.
	replacedRemembered = 20 * time.Second
)

// TestReplacedPluginsTokensAreRefused uninstalls a plugin and installs another of its name at
// once, while the first one's pod is still shutting down, as an owner who replaces it does. The
// core and the egress proxy know a plugin by the name the review of its token returns, so once
// the second runs, no token of the first passes one: neither one bound to its pod, as the
// kubelet gives it, nor one of its ServiceAccount alone. Whether Kubernetes collected the
// first's ServiceAccount by itself or the operator had to delete it depends on which came first
// (SCEN-operator-installed-again).
func TestReplacedPluginsTokensAreRefused(t *testing.T) {
	t.Parallel()
	k := mustConnect(t)
	diagnoseOnFailure(t, k)
	reg, err := registryFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	img, err := reg.image(t.Context(), fxImage)
	if err != nil {
		t.Fatal(err)
	}
	installFX(t, k, replacedPlugin, img.cluster)
	first := waitPluginReady(t, k, replacedPlugin)
	pod, err := k.runningPluginPod(t.Context(), replacedPlugin)
	if err != nil {
		t.Fatal(err)
	}
	k.holdPod(t, pod.Name)
	old := map[string]string{
		"bound to the first install's pod": k.podToken(t, pod),
		"of its ServiceAccount":            k.token(t, plugins.ServiceAccountName(replacedPlugin), plugins.CoreAudience),
	}
	for name, token := range old {
		if user, err := k.review(t.Context(), token); err != nil || user == "" {
			t.Fatalf("a token %s, before it is replaced: user %q, %v; want its ServiceAccount", name, user, err)
		}
	}
	k.replaceFX(t, img.cluster)
	k.checkOldTokens(t, first.UID, old)
}

// holdPod keeps the pod shutting down, once it is deleted, until the test ends.
func (k *kube) holdPod(t *testing.T, name string) {
	t.Helper()
	pods := k.clients.CoreV1().Pods(namespace)
	patch := func(ctx context.Context, body string) error {
		_, err := pods.Patch(ctx, name, types.MergePatchType, []byte(body), metav1.PatchOptions{})
		return err //nolint:wrapcheck // the caller says what failed
	}
	if err := patch(t.Context(), `{"metadata":{"finalizers":["`+replacedHold+`"]}}`); err != nil {
		t.Fatalf("holding pod %s: %v", name, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), callTimeout)
		defer cancel()
		if err := patch(ctx, `{"metadata":{"finalizers":null}}`); err != nil && !apierrors.IsNotFound(err) {
			t.Errorf("letting go of pod %s: %v", name, err)
		}
	})
}

// podToken requests a token for the core that is bound to the pod, as the kubelet projects it.
func (k *kube) podToken(t *testing.T, pod *corev1.Pod) string {
	t.Helper()
	seconds := int64(tokenSeconds)
	resp, err := k.clients.CoreV1().ServiceAccounts(namespace).CreateToken(t.Context(), pod.Spec.ServiceAccountName, &authenticationv1.TokenRequest{
		Spec: authenticationv1.TokenRequestSpec{
			Audiences: []string{plugins.CoreAudience}, ExpirationSeconds: &seconds,
			BoundObjectRef: &authenticationv1.BoundObjectReference{Kind: "Pod", APIVersion: "v1", Name: pod.Name, UID: pod.UID},
		},
	}, metav1.CreateOptions{})
	if err != nil {
		t.Fatalf("requesting a token bound to pod %s: %v", pod.Name, err)
	}
	return resp.Status.Token
}

// review asks the API server who token is of, as the core does, and returns "" for one it
// refuses.
func (k *kube) review(ctx context.Context, token string) (string, error) {
	got, err := k.clients.AuthenticationV1().TokenReviews().Create(ctx, &authenticationv1.TokenReview{
		Spec: authenticationv1.TokenReviewSpec{Token: token, Audiences: []string{plugins.CoreAudience}},
	}, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("reviewing a token: %w", err)
	}
	if !got.Status.Authenticated || !slices.Contains(got.Status.Audiences, plugins.CoreAudience) {
		return "", nil
	}
	return got.Status.User.Username, nil
}

// replaceFX deletes the plugin and installs another of its name as soon as the API server
// takes one.
func (k *kube) replaceFX(t *testing.T, image plugins.ImageRef) {
	t.Helper()
	of := k.dynamic.Resource(pluginResource()).Namespace(namespace)
	if err := of.Delete(t.Context(), replacedPlugin, metav1.DeleteOptions{}); err != nil {
		t.Fatalf("deleting plugin %s: %v", replacedPlugin, err)
	}
	next := fxPluginObject(t, replacedPlugin, image.String())
	gone, cancel := context.WithTimeout(t.Context(), uninstallTimeout)
	defer cancel()
	tick := time.NewTicker(replacedEvery)
	defer tick.Stop()
	_, err := of.Create(gone, next, metav1.CreateOptions{})
	for apierrors.IsAlreadyExists(err) {
		<-tick.C
		_, err = of.Create(gone, next, metav1.CreateOptions{})
	}
	if err != nil {
		t.Fatalf("installing plugin %s again: %v", replacedPlugin, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), callTimeout)
		defer cancel()
		err := of.Delete(ctx, replacedPlugin, metav1.DeleteOptions{})
		grantErr := k.dynamic.Resource(grantResource()).Namespace(namespace).Delete(ctx, replacedPlugin, metav1.DeleteOptions{})
		if failed := errors.Join(err, grantErr); failed != nil {
			t.Errorf("uninstalling plugin %s: %v", replacedPlugin, failed)
		}
	})
}

// checkOldTokens waits until the second install is ready and checks that no old token passes a
// review any more, but for the seconds the API server remembers what it answered.
func (k *kube) checkOldTokens(t *testing.T, first types.UID, old map[string]string) {
	t.Helper()
	if second := waitPluginReady(t, k, replacedPlugin); second.UID == first {
		t.Fatalf("plugin %s wasn't installed again", replacedPlugin)
	}
	for name, token := range old {
		err := waitFor(t.Context(), replacedRemembered, func(ctx context.Context) (string, bool, error) {
			user, err := k.review(ctx, token)
			if err != nil {
				return "", false, fmt.Errorf("%w: %w", errRetry, err)
			}
			return "it passes as " + user, user == "", nil
		})
		if err != nil {
			t.Errorf("a token %s, with the second install ready: %v", name, err)
		}
	}
}
