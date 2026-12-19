package applicant

import (
	"testing"

	"github.com/go-acme/lego/v5/certcrypto"

	"github.com/tiyee/AutoCert/internal/provider"
)

func TestObtainRequest(t *testing.T) {
	for _, tc := range []struct {
		keyType, want certcrypto.KeyType
	}{
		{"", certcrypto.RSA2048},
		{certcrypto.EC384, certcrypto.EC384},
	} {
		req := newObtainRequest(provider.ApplyRequest{Domain: "example.invalid", KeyType: tc.keyType})
		if req.KeyType != tc.want {
			t.Errorf("key type %q: got %q, want %q", tc.keyType, req.KeyType, tc.want)
		}
		if !req.Bundle || !req.EnableCommonName || len(req.Domains) != 1 || req.Domains[0] != "example.invalid" {
			t.Error("expected bundled certificate with the requested common name")
		}
	}
}
