package operator

import (
	"context"
	"errors"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// errLeftBehind reports an object of an earlier install that is deleted and still there, such
// as for a finalizer. Nothing of the plugin runs until it is gone.
var errLeftBehind = errors.New("an earlier install's object is still being deleted")

// applySurroundings applies everything of p but its Deployment, which it needs first.
func (r *PluginReconciler) applySurroundings(ctx context.Context, p *v1alpha1.Plugin, objs *Objects) error {
	if err := r.removeLeft(ctx, p); err != nil {
		return err
	}
	for _, obj := range []client.Object{objs.ServiceAccount, objs.ConfigMap, objs.NetworkPolicy, objs.Service} {
		if err := r.applyOwned(ctx, p, obj); err != nil {
			return err
		}
	}
	if objs.ServiceAccount.DeletionTimestamp != nil {
		return fmt.Errorf("%w: %s", errLeftBehind, objs.ServiceAccount.Name)
	}
	return nil
}

// removeLeft deletes the Deployment and the ServiceAccount of p's name that aren't p's: an
// earlier install left them, when p was installed before Kubernetes collected them, or when that
// one was deleted without them. Applied over, they would become p's as they are: the earlier
// install's pods would run on as p, and its tokens would pass for p's, since the core and the
// egress proxy know a plugin by its ServiceAccount's name. Deleting a ServiceAccount
// invalidates its tokens.
func (r *PluginReconciler) removeLeft(ctx context.Context, p *v1alpha1.Plugin) error {
	om := metav1.ObjectMeta{Name: plugins.ServiceAccountName(p.Name), Namespace: plugins.Namespace}
	for _, obj := range []client.Object{&appsv1.Deployment{ObjectMeta: om}, &corev1.ServiceAccount{ObjectMeta: om}} {
		if err := r.removeUnlessOf(ctx, p, obj); err != nil {
			return err
		}
	}
	return nil
}

// removeUnlessOf deletes the object of obj's name unless p controls it, and never one that took
// its place meanwhile.
func (r *PluginReconciler) removeUnlessOf(ctx context.Context, p *v1alpha1.Plugin, obj client.Object) error {
	err := r.Client.Get(ctx, client.ObjectKeyFromObject(obj), obj)
	switch {
	case apierrors.IsNotFound(err):
		return nil
	case err != nil:
		return fmt.Errorf("get %s: %w", obj.GetName(), err)
	case metav1.IsControlledBy(obj, p):
		return nil
	}
	uid := obj.GetUID()
	err = r.Client.Delete(ctx, obj, client.Preconditions{UID: &uid}, client.PropagationPolicy(metav1.DeletePropagationBackground))
	if err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete %s of an earlier install: %w", obj.GetName(), err)
	}
	return nil
}
