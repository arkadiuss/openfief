package plugins_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/plugins"
)

// agentPlugin is a valid agent plugin.
func agentPlugin() plugins.Plugin {
	return plugins.Plugin{
		Name:  "sample",
		Image: imageA,
		Manifest: plugins.Manifest{
			Capabilities: []plugins.Capability{plugins.CapabilityAgent},
			DataTiers:    []plugins.DataTier{"T1", "TF"},
			ConfigSchema: []byte(`{"type":"object"}`),
		},
		Config: []byte(`{"script":"plain"}`),
	}
}

// TestAgentManifest checks that a manifest can't ask, for an agent, for
// anything but the way to the core.
func TestAgentManifest(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(m *plugins.Manifest)
		want   []fieldError
	}{
		{name: "valid", change: func(*plugins.Manifest) {}},
		{
			name: "also a connector",
			change: func(m *plugins.Manifest) {
				m.Capabilities = append(m.Capabilities, plugins.CapabilityConnector)
			},
			want: []fieldError{{"capabilities", plugins.ErrAgentStandsAlone}},
		},
		{
			name: "also a view",
			change: func(m *plugins.Manifest) {
				m.Capabilities = []plugins.Capability{plugins.CapabilityView, plugins.CapabilityAgent}
			},
			want: []fieldError{{"capabilities", plugins.ErrAgentStandsAlone}},
		},
		{
			name: "also a model provider",
			change: func(m *plugins.Manifest) {
				m.Capabilities = append(m.Capabilities, plugins.CapabilityModelProvider)
			},
			want: []fieldError{{"capabilities", plugins.ErrAgentStandsAlone}},
		},
		{
			name:   "a host",
			change: func(m *plugins.Manifest) { m.Egress = []plugins.EgressHost{host("api.example.com", 443)} },
			want:   []fieldError{{"egress", plugins.ErrAgentReachesOnlyCore}},
		},
		{
			name:   "a host from its config",
			change: func(m *plugins.Manifest) { m.EgressFromConfig = []string{"baseUrl"} },
			want:   []fieldError{{"egressFromConfig", plugins.ErrAgentReachesOnlyCore}},
		},
		{
			name:   "an in-cluster service",
			change: func(m *plugins.Manifest) { m.ClusterService = &plugins.ClusterServiceRequest{} },
			want:   []fieldError{{"clusterService", plugins.ErrAgentReachesOnlyCore}},
		},
		{
			name: "a Secret, an optional one too",
			change: func(m *plugins.Manifest) {
				m.Secrets = []plugins.SecretMount{{Role: "token", MountPath: "/etc/openfief/token", Optional: true}}
			},
			want: []fieldError{{"secrets", plugins.ErrAgentHoldsNoSecret}},
		},
		{
			name:   "the whole portfolio",
			change: func(m *plugins.Manifest) { m.DataTiers = []plugins.DataTier{"T2", "T0"} },
			want:   []fieldError{{"dataTiers[1]", plugins.ErrAgentSeesNoPortfolio}},
		},
		{
			name:   "the whole portfolio in lower case",
			change: func(m *plugins.Manifest) { m.DataTiers = []plugins.DataTier{"t0"} },
			want:   []fieldError{{"dataTiers[0]", plugins.ErrAgentSeesNoPortfolio}},
		},
		{
			name:   "browsers",
			change: func(m *plugins.Manifest) { m.BrowserPath = "/" },
			want:   []fieldError{{"browserPath", plugins.ErrBrowserPathNeedsView}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := agentPlugin().Manifest
			tt.change(&m)
			if diff := cmp.Diff(tt.want, fieldErrors(m.Validate()), cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Validate() (-want +got):\n%s", diff)
			}
		})
	}
}

// TestCompileAgentReachesOnlyTheCore compiles an agent under a grant that
// approves far more than its manifest asks for: its pod still reaches the core's
// port and nothing else, and holds no Secret and no token but the core's.
func TestCompileAgentReachesOnlyTheCore(t *testing.T) {
	t.Parallel()
	p, g := agentPlugin(), fullGrant()
	g.Permissions.Capabilities = plugins.Capabilities()
	g.Permissions.DataTiers = []plugins.DataTier{"T0", "T1", "TF"}
	g.Permissions.ClusterServices = []plugins.ClusterService{{Namespace: "other", Service: "db", Port: 5432}}
	e, err := plugins.Effective(&p, &g)
	if err != nil {
		t.Fatalf("Effective: %v", err)
	}
	topo := topology()
	topo.ClusterService = &plugins.Service{Address: "192.0.2.30", Port: 5432, TargetPort: 5432}
	got, err := plugins.Compile(e, topo)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	image, err := plugins.ParseImageRef(imageA)
	if err != nil {
		t.Fatalf("ParseImageRef: %v", err)
	}
	want := plugins.Workload{
		Plugin:       "sample",
		Image:        image,
		Capabilities: []plugins.Capability{plugins.CapabilityAgent},
		DataTiers:    []plugins.DataTier{"T1", "TF"},
		NetworkPolicy: plugins.NetworkPolicy{
			Ingress: []plugins.NetworkRule{{Peer: plugins.PeerCore, Port: 9090}},
			Egress:  []plugins.NetworkRule{{Peer: plugins.PeerCore, Port: 8080}},
		},
		EgressAllowList: plugins.EgressAllowList{Plugin: "sample"},
		Config:          []byte(`{"script":"plain"}`),
	}
	identityParts(&want)
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Compile() (-want +got):\n%s", diff)
	}
}

// TestEffectiveRefusesAnAgentWithEgress: a Plugin resource written past the CLI
// gets no workload at all, even with a grant that approves its host.
func TestEffectiveRefusesAnAgentWithEgress(t *testing.T) {
	t.Parallel()
	p, g := agentPlugin(), fullGrant()
	p.Manifest.Egress = []plugins.EgressHost{host("api.example.com", 443)}
	g.Permissions.Capabilities = []plugins.Capability{plugins.CapabilityAgent}
	if _, err := plugins.Effective(&p, &g); !errors.Is(err, plugins.ErrAgentReachesOnlyCore) {
		t.Errorf("Effective() error = %v, want %v", err, plugins.ErrAgentReachesOnlyCore)
	}
}
