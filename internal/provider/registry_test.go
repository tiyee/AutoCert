package provider

import (
	"strings"
	"testing"
)

func TestInvalidProviderDefinitions(t *testing.T) {
	p := Provider{Name: "dns", NewApplier: func(ApplyConfig) (Applier, error) { panic("factory called during registration") }}
	for _, tc := range []struct {
		providers []Provider
		message   string
	}{
		{[]Provider{{}}, "name is empty"},
		{[]Provider{{Name: "missing"}}, "has no capabilities"},
		{[]Provider{p, p}, "duplicate provider"},
	} {
		r, err := NewRegistry(tc.providers...)
		if r != nil || err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Fatalf("expected %q, got %v", tc.message, err)
		}
	}
	r, err := NewRegistry(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Applier("missing", ApplyConfig{}); err == nil || !strings.Contains(err.Error(), "unknown apply provider") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := r.Deployer("missing", DeployConfig{}); err == nil || !strings.Contains(err.Error(), "unknown deploy provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}
