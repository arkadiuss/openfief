package operator_test

import (
	"context"
	"errors"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

var errAPIDown = errors.New("the API server answers nothing")

// failingClient is a client whose writes fail: those of the allow-list if noList is set, and those
// of a status once statuses went through.
type failingClient struct {
	client.Client

	noList   bool
	statuses int
}

// Apply fails for the allow-list.
func (c *failingClient) Apply(ctx context.Context, obj runtime.ApplyConfiguration, opts ...client.ApplyOption) error {
	if named, ok := obj.(interface{ GetName() string }); c.noList && ok && named.GetName() == plugins.EgressAllowListConfigMap {
		return errAPIDown
	}
	return c.Client.Apply(ctx, obj, opts...) //nolint:wrapcheck // the client's own error
}

// Status counts what is written through it.
//
//nolint:ireturn // the client.Client interface has it so
func (c *failingClient) Status() client.SubResourceWriter {
	return &failingStatus{SubResourceWriter: c.Client.Status(), of: c}
}

// failingStatus writes statuses for its client while it may.
type failingStatus struct {
	client.SubResourceWriter

	of *failingClient
}

// Update writes obj's status, or fails.
func (s *failingStatus) Update(ctx context.Context, obj client.Object, opts ...client.SubResourceUpdateOption) error {
	if s.of.statuses == 0 {
		return errAPIDown
	}
	s.of.statuses--
	return s.SubResourceWriter.Update(ctx, obj, opts...) //nolint:wrapcheck // the client's own error
}

// testImageChanges gives a plugin that runs another image while the API server takes fewer and
// fewer writes. Whatever fails, the status names no image but the one the Deployment has, or none,
// and not the new one before a pod of it was made. A change that keeps the image, or none at all,
// clears nothing.
func testImageChanges(t *testing.T, tc *testCluster, r *operator.PluginReconciler) {
	t.Helper()
	ctx, name := t.Context(), "replaced"
	key := client.ObjectKey{Namespace: "openfief", Name: name}
	req := ctrl.Request{NamespacedName: key}
	create(ctx, t, tc.client, sampleGrant(name))
	create(ctx, t, tc.client, samplePlugin(name, imageA))
	tc.reconcile(ctx, t, r, name)
	tc.lastRan(ctx, t, key, imageA, "")
	asks := func(change func(*v1alpha1.PluginSpec)) {
		t.Helper()
		var p v1alpha1.Plugin
		get(ctx, t, tc, name, &p)
		change(&p.Spec)
		if err := tc.client.Update(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}
	fails := func(c *failingClient) {
		t.Helper()
		down := *r
		c.Client = tc.client
		down.Client = c
		if _, err := down.Reconcile(ctx, req); !errors.Is(err, errAPIDown) {
			t.Fatalf("reconciling: %v, want it to fail", err)
		}
	}
	once := func() {
		t.Helper()
		if _, err := r.Reconcile(ctx, req); err != nil {
			t.Fatal(err)
		}
	}
	runs := func(when, want string) {
		t.Helper()
		if got := tc.objectState(ctx, t, name).Image; got != want {
			t.Errorf("%s the Deployment has %q, want %q", when, got, want)
		}
	}

	asks(func(s *v1alpha1.PluginSpec) { s.Config = &runtime.RawExtension{Raw: []byte(`{"interval":"12h"}`)} })
	once()
	tc.lastRan(ctx, t, key, imageA, "")
	tc.starts(ctx, t, name)

	asks(func(s *v1alpha1.PluginSpec) { s.Image = imageB })
	fails(&failingClient{})
	runs("while the status can't be cleared", imageA)
	tc.lastRan(ctx, t, key, imageA, "")
	for range 2 {
		fails(&failingClient{noList: true, statuses: 1})
		runs("while the allow-list can't be published", imageB)
		tc.lastRan(ctx, t, key, "", imageA)
	}
	once()
	tc.lastRan(ctx, t, key, "", imageA)
	var p v1alpha1.Plugin
	get(ctx, t, tc, name, &p)
	if p.Status.Effective == nil || len(p.Status.Effective.Secrets) != 1 {
		t.Errorf("while it starts it may use %+v, want its Secret", p.Status.Effective)
	}
	tc.starts(ctx, t, name)
	fails(&failingClient{})
	tc.lastRan(ctx, t, key, "", imageA)
	for range 2 {
		once()
		tc.lastRan(ctx, t, key, imageB, "")
	}
}
