package main

import "testing"

func TestMarkerContinuedBy(t *testing.T) {
	t.Parallel()
	later := func(edit func(*config)) *config {
		cfg := testConfig(t, "2026-10-29", false)
		cfg.Seed, cfg.Loader = 7, "build-1"
		edit(cfg)
		return cfg
	}
	m := marker{seed: 7, day: testConfig(t, "2026-10-28", false).Today, loader: "build-1"}
	tests := []struct {
		name string
		cfg  *config
		want bool
	}{
		{name: "a later day of the same seed and build", cfg: later(func(*config) {}), want: true},
		{name: "the same day", cfg: later(func(c *config) { c.Today = m.day })},
		{name: "an earlier day", cfg: later(func(c *config) { c.Today = m.day.AddDays(-1) })},
		{name: "another seed", cfg: later(func(c *config) { c.Seed = 8 })},
		{name: "another build", cfg: later(func(c *config) { c.Loader = "build-2" })},
		{name: "an unknown build", cfg: later(func(c *config) { c.Loader = "" })},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := m.continuedBy(tt.cfg); got != tt.want {
				t.Errorf("continuedBy = %v, want %v", got, tt.want)
			}
		})
	}
}
