package kube

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/util/csaupgrade"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/structured-merge-diff/v6/fieldpath"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/app"
	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// The field managers a handover tells apart (D-308). Kubernetes names the
// manager of a write that names none after the client's binary, so a CLI of
// an earlier release may be "openfief-<version>-<os>-<arch>".
const (
	cliManager      = "openfief"
	operatorManager = "openfief-operator"
	kubectlManager  = "kubectl"
	// specKey is the field of a resource that a handover looks at.
	specKey = "spec"
)

var _ app.HandoverStore = (*Instances)(nil)

// holder says who a managedFields entry is.
type holder int

const (
	// heldByOther is kubectl, or anything else that writes without
	// server-side apply: what it holds stays, and it isn't Git.
	heldByOther holder = iota
	// heldByCLI is the openfief CLI.
	heldByCLI
	// heldByGit is a controller that applies with server-side apply.
	heldByGit
)

func holderOf(e *metav1.ManagedFieldsEntry) holder {
	m := e.Manager
	applied := e.Operation == metav1.ManagedFieldsOperationApply
	switch {
	case strings.HasPrefix(m, operatorManager):
		return heldByOther
	case m == cliManager, !applied && (strings.HasPrefix(m, cliManager+"-") || m == cliManager+".exe"):
		return heldByCLI
	case applied && !strings.HasPrefix(m, cliManager) && !strings.HasPrefix(m, kubectlManager):
		return heldByGit
	}
	return heldByOther
}

// specSets is what each kind of holder holds of one object's spec.
type specSets struct {
	cli, git, other, notCLI *fieldpath.Set
	gitNames                []string
	entries                 []metav1.ManagedFieldsEntry
}

func readSets(obj *unstructured.Unstructured) (specSets, error) {
	out := specSets{
		cli: &fieldpath.Set{}, git: &fieldpath.Set{}, other: &fieldpath.Set{}, notCLI: &fieldpath.Set{},
		entries: obj.GetManagedFields(),
	}
	for i := range out.entries {
		e := &out.entries[i]
		if e.Subresource != "" || e.FieldsV1 == nil {
			continue
		}
		set := &fieldpath.Set{}
		if err := set.FromJSON(e.FieldsV1.GetRawReader()); err != nil {
			return specSets{}, fmt.Errorf("managed fields of %s %q: %w", obj.GetKind(), obj.GetName(), err)
		}
		switch holderOf(e) {
		case heldByCLI:
			out.cli = out.cli.Union(set)
			continue
		case heldByGit:
			out.git = out.git.Union(set)
			if holdsSpec(set) {
				out.gitNames = append(out.gitNames, e.Manager)
			}
		case heldByOther:
			out.other = out.other.Union(set)
		}
		out.notCLI = out.notCLI.Union(set)
	}
	slices.Sort(out.gitNames)
	out.gitNames = slices.Compact(out.gitNames)
	return out, nil
}

// holdsSpec reports whether set holds anything within the spec.
func holdsSpec(set *fieldpath.Set) bool {
	holds := false
	set.Iterate(func(p fieldpath.Path) { holds = holds || (len(p) > 1 && namesOf(p)[0] == specKey) })
	return holds
}

// ownership is who holds what in an instance's Plugin and PluginGrant.
func ownership(plugin, grant *unstructured.Unstructured) (app.Ownership, error) {
	var out app.Ownership
	for _, obj := range []*unstructured.Unstructured{grant, plugin} {
		s, err := readSets(obj)
		if err != nil {
			return app.Ownership{}, err
		}
		kind := obj.GetKind()
		if kind == app.ResourcePlugin {
			out.PluginGit = s.gitNames
			out.Required = requiredLost(obj, s.cli, s.notCLI)
		} else {
			out.GrantGit = s.gitNames
		}
		out.CLI = out.CLI || !s.cli.Empty()
		out.Removes = append(out.Removes, fieldsOf(obj, s.cli.Leaves().Difference(s.notCLI), nil)...)
		out.Stays = append(out.Stays, fieldsOf(obj, s.other.Leaves().Difference(s.git), s.entries)...)
	}
	return out, nil
}

// requiredLost names the fields the CRD requires that only the CLI holds,
// while what they belong to stays.
func requiredLost(plugin *unstructured.Unstructured, cli, notCLI *fieldpath.Set) []string {
	var out []string
	cli.Leaves().Difference(notCLI).Iterate(func(p fieldpath.Path) {
		if field := requiredAt(p, notCLI); field != "" {
			out = append(out, field)
		}
	})
	if _, found, err := unstructured.NestedString(plugin.Object, specKey, "image"); !found || err != nil {
		out = append(out, "spec.image")
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// requiredAt names the required field that removing p would take away from
// what kept holds, or nothing.
func requiredAt(p fieldpath.Path, kept *fieldpath.Set) string {
	// A list's item has no field name, so it stays "" in the dotted path.
	path := strings.Join(namesOf(p), ".")
	last := path[strings.LastIndex(path, ".")+1:]
	// keeps reports whether kept holds anything within p's first n elements.
	keeps := func(n int) bool {
		s, found := p[:n].String(), false
		kept.Iterate(func(k fieldpath.Path) { found = found || strings.HasPrefix(k.String(), s) })
		return found
	}
	const manifest, mounts, service = "spec.manifest.capabilities.", "spec.manifest.secrets..", "spec.clusterService."
	switch {
	case path == "spec.image":
		return path
	// The list goes whole only when nothing else holds an item of it.
	case strings.HasPrefix(path, manifest) && !keeps(strings.Count(manifest, ".")):
		return strings.TrimSuffix(manifest, ".")
	case strings.HasPrefix(path, mounts) && keeps(len(p)-1):
		return "spec.manifest.secrets." + last
	case strings.HasPrefix(path, service) && keeps(len(p)-1):
		return service + last
	}
	return ""
}

// namesOf is the field names of p; a list's item gives none.
func namesOf(p fieldpath.Path) []string {
	out := make([]string, len(p))
	for i, e := range p {
		if e.FieldName != nil {
			out[i] = *e.FieldName
		}
	}
	return out
}

// fieldsOf describes the spec's entries of set, each once. With entries, it
// names the managers that hold each.
func fieldsOf(obj *unstructured.Unstructured, set *fieldpath.Set, entries []metav1.ManagedFieldsEntry) []app.Field {
	var out []app.Field
	seen := map[string]bool{}
	set.Iterate(func(p fieldpath.Path) {
		if len(p) < 2 || namesOf(p)[0] != specKey {
			return
		}
		f := fieldOf(obj, p)
		if emptyAt(obj, f.Path) {
			return
		}
		key := strings.Join(f.Path, "\x00") + "\x00" + f.Value
		if seen[key] {
			return
		}
		seen[key] = true
		f.Managers = managersOf(entries, p)
		out = append(out, f)
	})
	slices.SortFunc(out, func(a, b app.Field) int {
		return strings.Compare(strings.Join(a.Path, ".")+" "+a.Value, strings.Join(b.Path, ".")+" "+b.Value)
	})
	return out
}

// fieldOf is the entry p of obj's spec: the names up to a list's item, which
// is named by its value or its role. A config value is never read, and the
// schema is one entry.
func fieldOf(obj *unstructured.Unstructured, p fieldpath.Path) app.Field {
	f := app.Field{Resource: obj.GetKind()}
	for _, e := range p[1:] {
		if e.FieldName == nil {
			f.Value = itemName(e)
			return f
		}
		f.Path = append(f.Path, *e.FieldName)
		if *e.FieldName == "configSchema" {
			return f
		}
	}
	if f.Path[0] != "config" {
		f.Value = valueAt(obj, f.Path)
	}
	return f
}

// itemName names a list's item: a set's by its value, a map's by its key.
func itemName(e fieldpath.PathElement) string {
	name := ""
	if e.Value != nil {
		name = fmt.Sprint((*e.Value).Unstructured())
	}
	if e.Key != nil {
		for _, k := range *e.Key {
			name = fmt.Sprint(k.Value.Unstructured())
		}
	}
	return name
}

// valueAt is the value at path of obj's spec: a scalar, or the services of a
// grant's clusterServices, which is one list; nothing for any other.
func valueAt(obj *unstructured.Unstructured, path []string) string {
	v, found, err := unstructured.NestedFieldNoCopy(obj.Object, append([]string{specKey}, path...)...)
	if !found || err != nil || v == nil {
		return ""
	}
	if k := reflect.ValueOf(v).Kind(); k != reflect.Map && k != reflect.Slice {
		return fmt.Sprint(v)
	}
	if path[len(path)-1] == "clusterServices" {
		return serviceNames(v)
	}
	return ""
}

// emptyAt reports whether path of obj's spec is an empty list or object,
// which asks for and permits nothing: a grant's institutions is written
// as [] when it approves none.
func emptyAt(obj *unstructured.Unstructured, path []string) bool {
	v, found, err := unstructured.NestedFieldNoCopy(obj.Object, append([]string{specKey}, path...)...)
	switch v := v.(type) {
	case []any:
		return found && err == nil && len(v) == 0
	case map[string]any:
		return found && err == nil && len(v) == 0
	}
	return false
}

// serviceNames is a grant's clusterServices as namespace/service:port.
func serviceNames(v any) string {
	items, ok := v.([]any)
	if !ok {
		return ""
	}
	out := make([]string, 0, len(items))
	for _, i := range items {
		if m, ok := i.(map[string]any); ok {
			out = append(out, fmt.Sprintf("%v/%v:%v", m["namespace"], m["service"], m["port"]))
		}
	}
	return strings.Join(out, ", ")
}

// managersOf names the managers other than the CLI that hold p.
func managersOf(entries []metav1.ManagedFieldsEntry, p fieldpath.Path) []string {
	var out []string
	for i := range entries {
		e := &entries[i]
		if e.FieldsV1 == nil || holderOf(e) != heldByOther {
			continue
		}
		set := &fieldpath.Set{}
		if set.FromJSON(e.FieldsV1.GetRawReader()) == nil && set.Has(p) {
			out = append(out, e.Manager)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// object reads the named instance's resource of kind, with its managed
// fields.
func (s *Instances) object(ctx context.Context, kind, name string) (*unstructured.Unstructured, error) {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(v1alpha1.GroupVersion().WithKind(kind))
	err := s.Client.Get(ctx, client.ObjectKey{Namespace: plugins.Namespace, Name: name}, u)
	switch {
	case apierrors.IsNotFound(err):
		return nil, fmt.Errorf("%w: %q", app.ErrNotInstalled, name)
	case err != nil:
		return nil, fmt.Errorf("look up %s %q: %w", kind, name, err)
	}
	return u, nil
}

// Ownership reads who holds what in the named instance's resources.
func (s *Instances) Ownership(ctx context.Context, name string) (app.Ownership, error) {
	plugin, err := s.object(ctx, app.ResourcePlugin, name)
	if err != nil {
		return app.Ownership{}, err
	}
	grant, err := s.object(ctx, app.ResourceGrant, name)
	if err != nil {
		return app.Ownership{}, err
	}
	return ownership(plugin, grant)
}

// Release gives up the CLI's ownership of the instance's resources, so that
// what only it holds goes (D-308). Nothing is written to a spec: applying an
// empty configuration as a manager removes what that manager alone applied,
// so neither resource can gain an entry. The grant goes first.
func (s *Instances) Release(ctx context.Context, name string, shown *app.Ownership) error {
	now, err := s.Ownership(ctx, name)
	if err != nil {
		return err
	}
	if refused := app.CheckHandover(&now); refused != nil {
		return fmt.Errorf("handover: %w", refused)
	}
	if !reflect.DeepEqual(now.Removes, shown.Removes) {
		return app.ErrOwnershipChanged
	}
	old, hadAccess, err := s.clusterServiceOfPlugin(ctx, name)
	if err != nil {
		return err
	}
	for _, kind := range []string{app.ResourceGrant, app.ResourcePlugin} {
		if err := retry.RetryOnConflict(retry.DefaultRetry, func() error { return s.release(ctx, kind, name) }); err != nil {
			return fmt.Errorf("hand over %s %q; run the command again: %w", kind, name, err)
		}
	}
	if !hadAccess {
		return nil
	}
	if _, still, err := s.clusterServiceOfPlugin(ctx, name); err != nil || still {
		return err
	}
	return errors.Join(s.deleteServiceAccess(ctx, name, old)...)
}

// release gives up the CLI's ownership of one resource. The CLI writes with
// updates, which an apply doesn't take back, so its entries are first turned
// into those of an apply, as kubectl does when it moves to server-side apply.
func (s *Instances) release(ctx context.Context, kind, name string) error {
	obj, err := s.object(ctx, kind, name)
	if err != nil {
		return err
	}
	managers := sets.New[string]()
	entries := obj.GetManagedFields()
	for i := range entries {
		if holderOf(&entries[i]) == heldByCLI {
			managers.Insert(entries[i].Manager)
		}
	}
	if managers.Len() == 0 {
		return nil
	}
	patch, err := csaupgrade.UpgradeManagedFieldsPatch(obj, managers, cliManager)
	if err != nil {
		return fmt.Errorf("managed fields: %w", err)
	}
	if len(patch) > 0 {
		if err := s.Client.Patch(ctx, obj, client.RawPatch(types.JSONPatchType, patch)); err != nil {
			return fmt.Errorf("patch managed fields: %w", err)
		}
	}
	empty := &unstructured.Unstructured{}
	empty.SetGroupVersionKind(obj.GroupVersionKind())
	empty.SetNamespace(obj.GetNamespace())
	empty.SetName(obj.GetName())
	// The UID keeps the apply from creating a resource deleted meanwhile.
	empty.SetUID(obj.GetUID())
	if err := s.Client.Apply(ctx, client.ApplyConfigurationFromUnstructured(empty), client.FieldOwner(cliManager)); err != nil {
		return fmt.Errorf("apply: %w", err)
	}
	return nil
}
