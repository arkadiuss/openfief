package plugins

import (
	"errors"
	"testing"
)

// TestCompileRefusesAnAgentWithAWayOut hands Compile permissions no valid
// manifest leads to: it refuses them itself.
func TestCompileRefusesAnAgentWithAWayOut(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(e *EffectivePermissions)
		want   error
	}{
		{name: "nothing but the core", change: func(*EffectivePermissions) {}},
		{
			name: "another capability",
			change: func(e *EffectivePermissions) {
				e.capabilities = append(e.capabilities, CapabilityConnector)
			},
			want: ErrAgentStandsAlone,
		},
		{
			name: "a host",
			change: func(e *EffectivePermissions) {
				e.egress = []EgressHost{{Host: "api.example.com", Port: 443}}
			},
			want: ErrAgentReachesOnlyCore,
		},
		{
			name: "an in-cluster service",
			change: func(e *EffectivePermissions) {
				e.clusterService = &ClusterService{Namespace: "other", Service: "db", Port: 5432}
			},
			want: ErrAgentReachesOnlyCore,
		},
		{
			name: "a Secret",
			change: func(e *EffectivePermissions) {
				e.secrets = []SecretMount{{Role: "token", MountPath: "/etc/openfief/token"}}
			},
			want: ErrAgentHoldsNoSecret,
		},
		{
			name:   "the whole portfolio",
			change: func(e *EffectivePermissions) { e.dataTiers = []DataTier{"T0"} },
			want:   ErrAgentSeesNoPortfolio,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := &EffectivePermissions{plugin: "sample", capabilities: []Capability{CapabilityAgent}}
			tt.change(e)
			_, err := Compile(e, &Topology{
				Core:        Service{Address: "192.0.2.10", Port: 80, TargetPort: 8081},
				EgressProxy: Service{Address: "192.0.2.20", Port: 4750, TargetPort: 4750},
				PluginPort:  9090, CoreServiceAccount: "openfief-core",
				ClusterService: &Service{Address: "192.0.2.30", Port: 5432, TargetPort: 5432},
			})
			if !errors.Is(err, tt.want) {
				t.Errorf("Compile() error = %v, want %v", err, tt.want)
			}
		})
	}
}
