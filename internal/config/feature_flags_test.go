package config

import "testing"

func TestAnimeAndMLPremapFeatureModes(t *testing.T) {
	tests := []struct {
		name      string
		env       string
		wantAnime bool
		wantFast  bool
		wantTorz  bool
	}{
		{name: "defaults", env: "", wantTorz: true},
		{name: "anime only", env: "+anime", wantAnime: true, wantTorz: true},
		{name: "mlpremap only", env: "+mlpremap", wantFast: true, wantTorz: true},
		{name: "both features", env: "+anime,+mlpremap", wantAnime: true, wantFast: true, wantTorz: true},
		{name: "explicitly disable anime", env: "+mlpremap,-anime", wantFast: true, wantTorz: true},
		{name: "explicitly disable mlpremap", env: "+anime,-mlpremap", wantAnime: true, wantTorz: true},
		{name: "whitelist torz only", env: "torz", wantTorz: true},
		{name: "mlpremap without torz", env: "+mlpremap,-torz", wantFast: false, wantTorz: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := parseFeatureConfig(tc.env)
			if got := f.IsEnabled(FeatureAnime); got != tc.wantAnime {
				t.Errorf("anime enabled = %t, want %t", got, tc.wantAnime)
			}
			if got := f.CanUseMLPremap(true); got != tc.wantFast {
				t.Errorf("mlpremap enabled = %t, want %t", got, tc.wantFast)
			}
			if got := f.HasTorz(); got != tc.wantTorz {
				t.Errorf("torz enabled = %t, want %t", got, tc.wantTorz)
			}
			if f.CanUseMLPremap(false) {
				t.Error("mlpremap must fall back to original behavior when MatchLab is disabled")
			}
		})
	}
}
