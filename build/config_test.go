package build

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-kuma/internal/version"
	"github.com/layer5io/meshkit/utils/manifests"
)

func TestDefaultGeneration(t *testing.T) {
	const charts = "https://github.com/kumahq/charts/releases/download/"
	tests := []struct{ version, wantURL string }{
		{"v3.0.1", charts + "kuma-3.0.1/kuma-3.0.1.tgz"},
		{"2.9.20", charts + "kuma-2.9.20/kuma-2.9.20.tgz"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			method, url := defaultGeneration(tt.version)
			if method != adapter.HelmCHARTS {
				t.Errorf("method = %q, want %q", method, adapter.HelmCHARTS)
			}
			if url != tt.wantURL {
				t.Errorf("url = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

// The CRDs of a chart arrive as one manifest. Each of them has to become a component.
func TestEveryCRDBecomesAComponent(t *testing.T) {
	const crd = `
---
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: %[2]s.kuma.io
spec:
  group: kuma.io
  names:
    kind: %[1]s
    plural: %[2]s
  versions:
  - name: v1alpha1
    schema:
      openAPIV3Schema:
        type: object
`
	manifest := fmt.Sprintf(crd, "Mesh", "meshes") + fmt.Sprintf(crd, "MeshTimeout", "meshtimeouts")
	comp, err := manifests.GenerateComponents(context.Background(), manifest, manifests.SERVICE_MESH, NewConfig("v3.0.1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(comp.Definitions) != 2 {
		t.Fatalf("got %d components, want 2", len(comp.Definitions))
	}
	for i, kind := range []string{"Mesh", "MeshTimeout"} {
		if want := fmt.Sprintf(`"k8sKind": %q`, kind); !strings.Contains(comp.Definitions[i], want) {
			t.Errorf("component %d does not contain %s:\n%s", i, want, comp.Definitions[i])
		}
	}
}

// Component generation has to use the version the install picks, so a newer
// release candidate must not be picked here either.
func TestSetLatestVersionMatchesInstall(t *testing.T) {
	saved := [3]string{LatestVersion, DefaultGenerationMethod, DefaultGenerationURL}
	defer func() { LatestVersion, DefaultGenerationMethod, DefaultGenerationURL = saved[0], saved[1], saved[2] }()

	versions := []string{"v2.14.7", "v3.0.0-rc1", "v3.0.0", "v3.1.0-beta10", "v3.1.0-rc1"}
	setLatestVersion(versions)
	if LatestVersion != "v3.0.0" {
		t.Errorf("LatestVersion = %q, want %q", LatestVersion, "v3.0.0")
	}
	if install := version.Latest(versions); LatestVersion != install {
		t.Errorf("component generation picks %q, install picks %q", LatestVersion, install)
	}
	if _, wantURL := defaultGeneration("v3.0.0"); DefaultGenerationURL != wantURL {
		t.Errorf("DefaultGenerationURL = %q, want %q", DefaultGenerationURL, wantURL)
	}
}
