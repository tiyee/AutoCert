package builtin

import (
	"testing"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

func TestBuiltinCapabilities(t *testing.T) {
	r := NewRegistry()
	credentials := config.ICredentials{AccessKeyId: "fake-id", AccessKeySecret: "fake-secret"}
	for _, name := range []string{"aliyun", "tencent", "esa", "teo"} {
		t.Run(name, func(t *testing.T) {
			a, err := r.Applier(name, provider.ApplyConfig{ICredentials: credentials})
			if err != nil || a == nil {
				t.Fatalf("apply factory: %v", err)
			}
			d, err := r.Deployer(name, provider.DeployConfig{ICredentials: credentials})
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := d.(provider.CertificateReader); !ok {
				t.Fatal("missing certificate search")
			}
			_, preflight := d.(provider.PreflightDeployer)
			if preflight != (name == "esa" || name == "teo") {
				t.Fatal("unexpected preflight capability")
			}
			_, selects := d.(provider.RenewalSelector)
			if selects != (name == "teo") {
				t.Fatal("unexpected renewal policy")
			}
		})
	}
}

func TestBuiltinConfigers(t *testing.T) {
	r := NewRegistry()
	keys := config.ICredentials{AccessKeyId: "fake-id", AccessKeySecret: "fake-secret"}
	for _, tc := range []struct {
		name, platform, region, site string
		creds                        config.ICredentials
		valid                        bool
	}{
		{"aliyun without edge restrictions", "aliyun", "", "zone-example", keys, true},
		{"tencent without edge restrictions", "tencent", "", "1", keys, true},
		{"aliyun missing secret", "aliyun", "", "", config.ICredentials{AccessKeyId: "fake-id"}, false},
		{"tencent missing id", "tencent", "", "", config.ICredentials{AccessKeySecret: "fake-secret"}, false},
		{"esa token alone", "esa", "", "", config.ICredentials{SecurityToken: "fake-token"}, false},
		{"teo token alone", "teo", "", "", config.ICredentials{SecurityToken: "fake-token"}, false},
		{"esa numeric site", "esa", "ap-southeast-1", "001", keys, true},
		{"esa unsupported region", "esa", "other", "1", keys, false},
		{"esa zone id", "esa", "", "zone-example", keys, false},
		{"teo zone id", "teo", "", "zone-example", keys, true},
		{"teo empty zone suffix", "teo", "", "zone-", keys, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := provider.Options{ICredentials: tc.creds, Region: tc.region, SiteID: tc.site}
			apply := provider.ApplyConfig{Options: opts}
			for _, err := range []error{r.ValidateApplyConfig(tc.platform, apply), r.ValidateDeployConfig(tc.platform, opts)} {
				if (err == nil) != tc.valid {
					t.Fatalf("preflight: %v, want valid=%t", err, tc.valid)
				}
			}
			if !tc.valid {
				if _, err := r.Applier(tc.platform, apply); err == nil {
					t.Fatal("apply factory accepted invalid options")
				}
				if _, err := r.Deployer(tc.platform, opts); err == nil {
					t.Fatal("deploy factory accepted invalid options")
				}
			}
		})
	}
}
