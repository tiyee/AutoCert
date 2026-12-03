package esa

import (
	"time"

	"github.com/tiyee/AutoCert/internal/applicant"
	"github.com/tiyee/AutoCert/internal/edge"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Definition() provider.Provider {
	return provider.Provider{Name: "esa", NewApplier: newApplier, NewDeployer: newDeployer}
}

func newApplier(cfg provider.ApplyConfig) (provider.Applier, error) {
	client, err := edge.NewESA(cfg.AccessKeyId, cfg.AccessKeySecret, cfg.SecurityToken, cfg.Region, cfg.SiteID)
	if err != nil {
		return nil, err
	}
	return &applicant.Applier{DNS: client, Nameservers: cfg.Nameservers, PropagationTimeout: 20 * time.Minute}, nil
}

func newDeployer(cfg provider.DeployConfig) (provider.Deployer, error) {
	client, err := edge.NewESA(cfg.AccessKeyId, cfg.AccessKeySecret, cfg.SecurityToken, cfg.Region, cfg.SiteID)
	if err != nil {
		return nil, err
	}
	return &edge.Deployer{Client: client}, nil
}
