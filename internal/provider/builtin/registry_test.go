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
