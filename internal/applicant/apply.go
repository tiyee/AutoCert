package applicant

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"strings"
	"time"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/challenge/dns01"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/registration"

	"github.com/tiyee/AutoCert/internal/provider"
)

// TXTStore 由 DNS 平台实现，每次申请独立跟踪其创建的记录。
type TXTStore interface {
	CreateTXT(context.Context, string, string) (Record, error)
	DeleteTXT(context.Context, Record) error
}

type Applier struct {
	DNS                TXTStore
	Nameservers        []string
	PropagationTimeout time.Duration
}

func (a *Applier) Apply(ctx context.Context, req provider.ApplyRequest) (*provider.Certificate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	user := &User{Email: req.Email, key: privateKey}
	client, err := lego.NewClient(newLegoConfig(user, req.KeyType))
	if err != nil {
		return nil, err
	}

	challengeOptions := make([]dns01.ChallengeOption, 0)
	nameservers := a.Nameservers
	if len(nameservers) > 0 {
		challengeOptions = append(challengeOptions,
			dns01.AddRecursiveNameservers(nameservers))
	}

	dns := a.challenge(ctx)
	if err := client.Challenge.SetDNS01Provider(dns, challengeOptions...); err != nil {
		return nil, err
	}
	reg, err := client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return nil, err
	}

	user.Registration = reg

	domains := certificateDomains(req.Domain)

	request := certificate.ObtainRequest{
		Domains: domains,
		Bundle:  true,
	}
	certificates, err := client.Certificate.Obtain(request)
	if err != nil {
		return nil, err
	}

	return &provider.Certificate{
		CertUrl:           certificates.CertURL,
		CertStableUrl:     certificates.CertStableURL,
		PrivateKey:        string(certificates.PrivateKey),
		Certificate:       string(certificates.Certificate),
		IssuerCertificate: string(certificates.IssuerCertificate),
		Csr:               string(certificates.CSR),
	}, nil
}

func newLegoConfig(user *User, keyType certcrypto.KeyType) *lego.Config {
	cfg := lego.NewConfig(user)
	if keyType != "" {
		cfg.Certificate.KeyType = keyType
	}
	return cfg
}

func certificateDomains(domain string) []string {
	domains := []string{domain}
	if base, ok := strings.CutPrefix(domain, "*."); ok {
		domains = append(domains, base)
	}
	return domains
}
