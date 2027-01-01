// Package version picks the Kuma version that the adapter installs and
// generates components for, so both use the same one.
package version

import (
	"github.com/Masterminds/semver/v3"
)

// Latest returns the newest final release in versions, or "" when there are
// none. Prereleases such as v3.1.0-rc1 are skipped in favour of final
// releases, and are only picked when the list holds nothing else. Versions are
// ordered by semver precedence, so v3.1.0-rc1 is newer than v3.1.0-beta10.
// Entries that are not valid semver are ignored. The input is not reordered.
func Latest(versions []string) string {
	var release, prerelease *semver.Version
	var releaseTag, prereleaseTag string
	for _, v := range versions {
		sv, err := semver.NewVersion(v)
		if err != nil {
			continue
		}
		if sv.Prerelease() != "" {
			if prerelease == nil || sv.GreaterThan(prerelease) {
				prerelease, prereleaseTag = sv, v
			}
			continue
		}
		if release == nil || sv.GreaterThan(release) {
			release, releaseTag = sv, v
		}
	}
	if release != nil {
		return releaseTag
	}
	return prereleaseTag
}
