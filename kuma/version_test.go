package kuma

import (
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
)

// The releases list is sorted oldest first, so the install must take the
// newest version from it, not the first entry.
func TestLatestVersion(t *testing.T) {
	tests := []struct {
		name     string
		versions []adapter.Version
		want     string
	}{
		{
			name:     "oldest first, as read from the releases page",
			versions: []adapter.Version{"v2.11.19", "v2.11.20", "v2.12.15", "v2.13.11", "v2.13.12", "v2.14.5", "v2.14.6", "v2.14.7", "v3.0.0", "v3.0.0", "v3.0.1"},
			want:     "v3.0.1",
		},
		{
			name:     "unsorted",
			versions: []adapter.Version{"v2.9.3", "v2.10.0", "v2.8.4"},
			want:     "v2.10.0",
		},
		{
			name:     "final release beats its release candidate",
			versions: []adapter.Version{"v3.0.0-rc1", "v3.0.0"},
			want:     "v3.0.0",
		},
		{
			name:     "newer release candidate is skipped",
			versions: []adapter.Version{"v3.0.0", "v3.1.0-rc1"},
			want:     "v3.0.0",
		},
		{
			name:     "beta and alpha are skipped",
			versions: []adapter.Version{"v2.14.7", "v3.0.0-beta.1", "v3.0.0-alpha.2"},
			want:     "v2.14.7",
		},
		{
			name:     "only release candidates",
			versions: []adapter.Version{"v3.0.0-rc1", "v3.1.0-rc2", "v3.1.0-rc1"},
			want:     "v3.1.0-rc2",
		},
		{
			name:     "only prereleases, ordered by semver precedence",
			versions: []adapter.Version{"v3.1.0-beta10", "v3.1.0-rc1"},
			want:     "v3.1.0-rc1",
		},
		{
			name:     "single version",
			versions: []adapter.Version{"v2.9.3"},
			want:     "v2.9.3",
		},
		{
			name:     "empty",
			versions: nil,
			want:     "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			versions := append([]adapter.Version(nil), tt.versions...)
			if got := latestVersion(versions); got != tt.want {
				t.Errorf("latestVersion(%v) = %q, want %q", tt.versions, got, tt.want)
			}
			for i := range versions {
				if versions[i] != tt.versions[i] {
					t.Fatalf("latestVersion reordered its input: %v", versions)
				}
			}
		})
	}
}
