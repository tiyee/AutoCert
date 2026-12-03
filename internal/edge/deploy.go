package edge

import (
	"context"

	"github.com/tiyee/AutoCert/internal/provider"
)

type edgeAPI interface {
	CheckTarget(context.Context, string) error
	Deploy(context.Context, string, string, string) error
	Certificates(context.Context, string) ([]Certificate, error)
}
type Deployer struct{ Client edgeAPI }

func (d *Deployer) Deploy(ctx context.Context, domain string, cert *provider.Certificate) (provider.DeployResult, error) {
	if err := d.Client.Deploy(ctx, domain, cert.Certificate, cert.PrivateKey); err != nil {
		return "", err
	}
	return provider.Submitted, nil
}

func (d *Deployer) Search(ctx context.Context, domain string) ([]provider.CertStat, error) {
	certs, err := d.Client.Certificates(ctx, domain)
	if err != nil {
		return nil, err
	}
	results := make([]provider.CertStat, 0, len(certs))
	for _, c := range certs {
		results = append(results, provider.CertStat{CertId: c.ID, CertName: c.Name, Fingerprint: c.Fingerprint, LastTime: c.Expires.Unix()})
	}
	return results, nil
}

func (d *Deployer) Preflight(ctx context.Context, domain string) error {
	return d.Client.CheckTarget(ctx, domain)
}
