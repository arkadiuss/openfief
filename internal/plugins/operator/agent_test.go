package operator_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/operator"
)

// TestBuildObjectsAgentReachesOnlyTheCore checks what the cluster enforces for
// an agent (D-240): a NetworkPolicy whose one way out is the core's plugin port,
// and a pod with no Secret, no proxy and no Kubernetes API token.
func TestBuildObjectsAgentReachesOnlyTheCore(t *testing.T) {
	t.Parallel()
	agent := []plugins.Capability{plugins.CapabilityAgent}
	p := &plugins.Plugin{Name: "sample", Image: sampleImage, Manifest: plugins.Manifest{Capabilities: agent}}
	g := &plugins.Grant{Plugin: "sample", Permissions: plugins.Permissions{
		Capabilities: agent,
		Egress:       []plugins.EgressHost{{Host: "api.example.com", Port: 443}},
		Secrets:      []string{"sample--token"},
	}}
	e, err := plugins.Effective(p, g)
	if err != nil {
		t.Fatalf("Effective: %v", err)
	}
	c := cluster()
	w, err := plugins.Compile(e, &c.Topology)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	objs, err := operator.BuildObjects(&w, &c)
	if err != nil {
		t.Fatalf("BuildObjects: %v", err)
	}
	want := networkPolicy(networkingv1.NetworkPolicyEgressRule{To: peer(coreSelector()), Ports: tcp(8080)})
	if diff := cmp.Diff(want, objs.NetworkPolicy); diff != "" {
		t.Errorf("NetworkPolicy (-want +got):\n%s", diff)
	}
	pod := objs.Deployment.Spec.Template.Spec
	if pod.AutomountServiceAccountToken == nil || *pod.AutomountServiceAccountToken {
		t.Error("the pod mounts a Kubernetes API token")
	}
	checkNoSecrets(t, &pod)
}

// checkNoSecrets checks that a pod takes nothing from a Secret, has no token but
// the core's and isn't told of the egress proxy.
func checkNoSecrets(t *testing.T, pod *corev1.PodSpec) {
	t.Helper()
	for i := range pod.Volumes {
		v := &pod.Volumes[i]
		if v.Secret != nil || v.Projected != nil && slices.ContainsFunc(v.Projected.Sources, foreign) {
			t.Errorf("volume %s holds a Secret or a token that isn't for the core", v.Name)
		}
	}
	for i := range pod.Containers {
		ct := &pod.Containers[i]
		if len(ct.EnvFrom) > 0 || slices.ContainsFunc(ct.Env, fromSecretOrProxy) {
			t.Errorf("container %s takes a Secret or the egress proxy from its environment", ct.Name)
		}
	}
}

// foreign reports whether a projected source is a Secret or a token for anyone but
// the core.
func foreign(src corev1.VolumeProjection) bool {
	return src.Secret != nil || src.ServiceAccountToken != nil && src.ServiceAccountToken.Audience != plugins.CoreAudience
}

func fromSecretOrProxy(env corev1.EnvVar) bool {
	return env.Name == plugins.EnvHTTPSProxy || env.ValueFrom != nil && env.ValueFrom.SecretKeyRef != nil
}
