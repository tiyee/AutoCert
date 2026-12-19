package applicant

import (
	"cmp"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"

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
	client, err := lego.NewClient(lego.NewConfig(user))
	if err != nil {
		return nil, err
	}

	// 延续 v4 的传播检查策略，只要求所有权威服务器都能查到 TXT。
	if err := client.Challenge.SetDNS01Provider(a.challenge(), dns01.DisableRecursiveNSsPropagationRequirement()); err != nil {
		return nil, err
	}
	reg, err := client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return nil, err
	}

	user.Registration = reg

	certificates, err := a.obtain(ctx, client, newObtainRequest(req))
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

func newObtainRequest(req provider.ApplyRequest) certificate.ObtainRequest {
	return certificate.ObtainRequest{
		Domains:          certificateDomains(req.Domain),
		KeyType:          cmp.Or(req.KeyType, certcrypto.RSA2048),
		Bundle:           true,
		EnableCommonName: true,
	}
}

// lego v5 的 DNS 客户端由整个进程共享，避免并发申请互相覆盖解析器配置。
var dnsClientSlot = make(chan struct{}, 1)

func (a *Applier) obtain(ctx context.Context, client *lego.Client, req certificate.ObtainRequest) (*certificate.Resource, error) {
	select {
	case dnsClientSlot <- struct{}{}:
		defer func() { <-dnsClientSlot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if len(a.Nameservers) > 0 {
		opts := dns01.NewOptions()
		opts.RecursiveNameservers = a.Nameservers
		defer dns01.SetDefaultClient(dns01.DefaultClient())
		dns01.SetDefaultClient(dns01.NewClient(opts))
	}
	return client.Certificate.Obtain(ctx, req)
}

func certificateDomains(domain string) []string {
	domains := []string{domain}
	if base, ok := strings.CutPrefix(domain, "*."); ok {
		domains = append(domains, base)
	}
	return domains
}
