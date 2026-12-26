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

// errNameTaken reports an object of a plugin's name that the operator didn't make. It is never
// deleted or applied over, and nothing of the plugin runs beside it.
var errNameTaken = errors.New("an object that OpenFief didn't make has the plugin's name: rename or delete it")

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

// removeLeft deletes the Deployment and the ServiceAccount of p's name that the operator made for
// an earlier install: p was installed before Kubernetes collected them, or that one was deleted
// without them. Applied over, they would become p's as they are: the earlier install's pods
// would run on as p, and its tokens would pass for p's, since the core and the egress proxy know
// a plugin by its ServiceAccount's name. Deleting a ServiceAccount invalidates its tokens. For
// one that the operator didn't make it fails with errNameTaken.
func (r *PluginReconciler) removeLeft(ctx context.Context, p *v1alpha1.Plugin) error {
	om := metav1.ObjectMeta{Name: plugins.ServiceAccountName(p.Name), Namespace: plugins.Namespace}
	for _, obj := range []client.Object{&appsv1.Deployment{ObjectMeta: om}, &corev1.ServiceAccount{ObjectMeta: om}} {
		whose, err := r.whose(ctx, p, obj)
		if err != nil {
			return err
		}
		switch whose {
		case ownerNone, ownerPlugin:
		case ownerEarlier:
			if err := r.remove(ctx, obj); err != nil {
				return err
			}
		case ownerOther:
			return fmt.Errorf("%w: %s %s/%s", errNameTaken, r.kindOf(obj), obj.GetNamespace(), obj.GetName())
		}
	}
	return nil
}

// owner says whose an object of a plugin's name is.
type owner int

const (
	// ownerNone is of an object that isn't there.
	ownerNone owner = iota
	// ownerPlugin is the Plugin itself, which controls the object.
	ownerPlugin
	// ownerEarlier is an earlier install: the operator made the object for a plugin of that name.
	ownerEarlier
	// ownerOther is anyone else.
	ownerOther
)

// whose reads the object of obj's name into obj and says whose it is. The labels tell what the
// operator made and not the owner reference, which a delete that orphans the object removes.
func (r *PluginReconciler) whose(ctx context.Context, p *v1alpha1.Plugin, obj client.Object) (owner, error) {
	err := r.Client.Get(ctx, client.ObjectKeyFromObject(obj), obj)
	switch {
	case apierrors.IsNotFound(err):
		return ownerNone, nil
	case err != nil:
		return ownerNone, fmt.Errorf("get %s: %w", obj.GetName(), err)
	case metav1.IsControlledBy(obj, p):
		return ownerPlugin, nil
	}
	if l := obj.GetLabels(); l[labelManagedBy] == managerName && l[LabelPlugin] == p.Name {
		return ownerEarlier, nil
	}
	return ownerOther, nil
}

// remove deletes obj as it was read, and never one that took its place meanwhile.
func (r *PluginReconciler) remove(ctx context.Context, obj client.Object) error {
	uid := obj.GetUID()
	err := r.Client.Delete(ctx, obj, client.Preconditions{UID: &uid}, client.PropagationPolicy(metav1.DeletePropagationBackground))
	if err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete %s: %w", obj.GetName(), err)
	}
	return nil
}

// kindOf names obj's kind for the owner to look it up.
func (r *PluginReconciler) kindOf(obj client.Object) string {
	kind, err := r.Client.GroupVersionKindFor(obj)
	if err != nil {
		return "object"
	}
	return kind.Kind
}
