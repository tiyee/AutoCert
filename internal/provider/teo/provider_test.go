package teo

import (
	"testing"

	"github.com/tiyee/AutoCert/internal/provider"
)

func TestTEORenewsEarliestBoundCertificate(t *testing.T) {
	d, err := newDeployer(provider.DeployConfig{AccessKeyId: "fake-id", AccessKeySecret: "fake-key"})
	if err != nil {
		t.Fatal(err)
	}
	certs := []provider.CertStat{{CertId: "later", LastTime: 200}, {CertId: "soon", LastTime: 100}}
	selected, ok := d.(provider.RenewalSelector).SelectRenewalCertificate(certs)
	if !ok || selected.CertId != "soon" {
		t.Fatal("expiring bound certificate ignored")
	}
	if _, ok = d.(provider.RenewalSelector).SelectRenewalCertificate(nil); ok {
		t.Fatal("empty result accepted")
	}
}
