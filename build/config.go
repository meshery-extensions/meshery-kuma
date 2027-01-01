package build

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-kuma/internal/version"
	"github.com/layer5io/meshkit/utils"
	"github.com/layer5io/meshkit/utils/manifests"
	smp "github.com/layer5io/service-mesh-performance/spec"
)

var DefaultGenerationMethod string
var DefaultGenerationURL string
var LatestVersion string
var WorkloadPath string
var MeshModelPath string
var AllVersions []string

const Component = "Kuma"

var MeshModelConfig = adapter.MeshModelConfig{ //Move to build/config.go
	Category: "Cloud Native Network",
}

// NewConfig creates the configuration for creating components
func NewConfig(version string) manifests.Config {
	return manifests.Config{
		Name:        smp.ServiceMesh_Type_name[int32(smp.ServiceMesh_KUMA)],
		Type:        Component,
		MeshVersion: version,
		CrdFilter: manifests.NewCueCrdFilter(manifests.ExtractorPaths{
			NamePath:    "spec.names.kind",
			IdPath:      "spec.names.kind",
			VersionPath: "spec.versions[0].name",
			GroupPath:   "spec.group",
			SpecPath:    "spec.versions[0].schema.openAPIV3Schema"}, false),
		ExtractCrds: func(manifest string) []string {
			crds := strings.Split(manifest, "---")
			return crds
		},
	}
}
func init() {
	//Initialize Metadata including logo svgs
	f, _ := os.Open("./build/meshmodel_metadata.json")
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Error closing file: %s\n", err)
		}
	}()
	byt, _ := io.ReadAll(f)
	_ = json.Unmarshal(byt, &MeshModelConfig.Metadata)
	wd, _ := os.Getwd()
	WorkloadPath = filepath.Join(wd, "templates", "oam", "workloads")
	MeshModelPath = filepath.Join(wd, "templates", "meshmodel", "components")
	AllVersions, _ = utils.GetLatestReleaseTagsSorted("kumahq", "kuma")
	setLatestVersion(AllVersions)
}

// setLatestVersion picks the version to generate components for. It is the
// same version the install picks, so a prerelease is skipped here too.
func setLatestVersion(versions []string) {
	LatestVersion = version.Latest(versions)
	if LatestVersion == "" {
		return
	}
	DefaultGenerationMethod, DefaultGenerationURL = defaultGeneration(LatestVersion)
}

// defaultGeneration returns how and from where the components of a Kuma version are generated.
// The Helm chart has all CRDs of that version, so a CRD that Kuma adds or removes needs no change here.
func defaultGeneration(version string) (method, url string) {
	chart := "kuma-" + strings.TrimPrefix(version, "v") // chart releases have no "v" in their name
	return adapter.HelmCHARTS, "https://github.com/kumahq/charts/releases/download/" + chart + "/" + chart + ".tgz"
}
