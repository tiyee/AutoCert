package esa

import (
	"time"

	"github.com/tiyee/AutoCert/internal/applicant"
	"github.com/tiyee/AutoCert/internal/edge"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Definition() provider.Provider {
	return provider.Provider{
		Name:           "esa",
		ApplyConfiger:  edge.ESAConfiger{},
		NewApplier:     newApplier,
		DeployConfiger: edge.ESAConfiger{},
		NewDeployer:    newDeployer,
	}
}

func newApplier(cfg provider.ApplyConfig) (provider.Applier, error) {
	client, err := edge.NewESA(cfg.Options)
	if err != nil {
		return nil, err
	}
	return &applicant.Applier{DNS: client, Nameservers: cfg.Nameservers, PropagationTimeout: 20 * time.Minute}, nil
}

func newDeployer(cfg provider.DeployConfig) (provider.Deployer, error) {
	client, err := edge.NewESA(cfg)
	if err != nil {
		return nil, err
	}
	return &edge.Deployer{Client: client}, nil
}
