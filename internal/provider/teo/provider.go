package teo

import (
	"time"

	"github.com/tiyee/AutoCert/internal/applicant"
	"github.com/tiyee/AutoCert/internal/edge"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Definition() provider.Provider {
	return provider.Provider{
		Name:           "teo",
		ApplyConfiger:  edge.TEOConfiger{},
		NewApplier:     newApplier,
		DeployConfiger: edge.TEOConfiger{},
		NewDeployer:    newDeployer,
	}
}

func newApplier(cfg provider.ApplyConfig) (provider.Applier, error) {
	client, err := edge.NewTEO(cfg.Options)
	if err != nil {
		return nil, err
	}
	return &applicant.Applier{DNS: client, Nameservers: cfg.Nameservers, PropagationTimeout: 20 * time.Minute}, nil
}

func newDeployer(cfg provider.DeployConfig) (provider.Deployer, error) {
	client, err := edge.NewTEO(cfg)
	if err != nil {
		return nil, err
	}
	return &deployer{Client: client}, nil
}

type deployer struct{ edge.Deployer }

// EdgeOne 可同时绑定多张证书，按最早到期的一张续期。
func (*deployer) SelectRenewalCertificate(certs []provider.CertStat) (provider.CertStat, bool) {
	if len(certs) == 0 {
		return provider.CertStat{}, false
	}
	earliest := certs[0]
	for _, cert := range certs[1:] {
		if cert.LastTime < earliest.LastTime {
			earliest = cert
		}
	}
	return earliest, true
}
