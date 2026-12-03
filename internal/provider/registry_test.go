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

type siteConfiger struct{}

func (siteConfiger) Configure(cfg *Options) error {
	if cfg.SiteID == "" {
		cfg.SiteID = "default-site"
	}
	return nil
}

func TestConfigerPerCapability(t *testing.T) {
	var applySite string
	r, err := NewRegistry(Provider{
		Name:          "mixed",
		ApplyConfiger: siteConfiger{},
		NewApplier: func(cfg ApplyConfig) (Applier, error) {
			applySite = cfg.SiteID
			return nil, nil
		},
		DeployConfiger: AccessKeyConfiger{},
		NewDeployer: func(DeployConfig) (Deployer, error) {
			t.Fatal("invalid deploy configuration reached factory")
			return nil, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := ApplyConfig{}
	if err := r.ValidateApplyConfig("mixed", cfg); err != nil || applySite != "" {
		t.Fatalf("apply preflight: factory site = %q, err = %v", applySite, err)
	}
	if _, err := r.Applier("mixed", cfg); err != nil || applySite != "default-site" || cfg.SiteID != "" {
		t.Fatalf("apply: factory site = %q, caller site = %q, err = %v", applySite, cfg.SiteID, err)
	}
	if _, err := r.Deployer("mixed", DeployConfig{}); err == nil {
		t.Fatal("deploy configuration accepted")
	}
}
