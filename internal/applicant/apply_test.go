package applicant

import (
	"testing"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/lego"
)

func TestLegoCertificateKeyType(t *testing.T) {
	user := &User{Email: "test@example.invalid"}
	for _, tc := range []struct {
		keyType, want certcrypto.KeyType
	}{
		{"", lego.NewConfig(user).Certificate.KeyType},
		{certcrypto.EC384, certcrypto.EC384},
	} {
		if got := newLegoConfig(user, tc.keyType).Certificate.KeyType; got != tc.want {
			t.Errorf("key type %q: got %q, want %q", tc.keyType, got, tc.want)
		}
	}
}
