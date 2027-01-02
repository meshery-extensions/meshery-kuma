package kuma

import (
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshkit/errors"
)

// When GitHub is not reachable at startup the Kuma version list is
// empty. Install and remove both take their version through
// kumaVersion, so an empty list must return an error there instead of
// panicking and taking the whole adapter down.
func TestKumaVersionEmptyList(t *testing.T) {
	for _, operation := range []*adapter.Operation{
		nil,
		{},
		{Versions: []adapter.Version{}},
	} {
		version, err := kumaVersion(operation)
		if err == nil {
			t.Fatalf("expected an error for operation %+v, got version %q", operation, version)
		}
		if code := errors.GetCode(err); code != ErrNoKumaVersionCode {
			t.Errorf("expected error code %s, got %s", ErrNoKumaVersionCode, code)
		}
		if version != "" {
			t.Errorf("expected no version, got %q", version)
		}
	}
}

func TestKumaVersionReturnsFirstVersion(t *testing.T) {
	operation := &adapter.Operation{
		Versions: []adapter.Version{"v2.11.19", "v3.0.1"},
	}
	version, err := kumaVersion(operation)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if version != "v2.11.19" {
		t.Errorf("expected v2.11.19, got %q", version)
	}
}
