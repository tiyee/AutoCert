// Package provider 定义平台可以独立提供的申请、部署及查询能力。
package provider

import (
	"context"
	"fmt"

	"github.com/tiyee/AutoCert/internal/config"
)

type ApplyConfig struct {
	config.ICredentials
	SiteID, Region string
	Nameservers    []string
}

type DeployConfig struct {
	config.ICredentials
	SiteID, Region string
}

type ApplyRequest struct{ Domain, Email string }

type Applier interface {
	Apply(context.Context, ApplyRequest) (*Certificate, error)
}

type DeployResult string

const (
	Uploaded  DeployResult = "uploaded"
	Submitted DeployResult = "submitted"
	Deployed  DeployResult = "deployed"
)

type Deployer interface {
	Deploy(context.Context, string, *Certificate) (DeployResult, error)
}

type CertificateReader interface {
	Search(context.Context, string) ([]CertStat, error)
}

type PreflightDeployer interface {
	Preflight(context.Context, string) error
}

type RenewalSelector interface {
	SelectRenewalCertificate([]CertStat) (CertStat, bool)
}

type Provider struct {
	Name        string
	NewApplier  func(ApplyConfig) (Applier, error)
	NewDeployer func(DeployConfig) (Deployer, error)
}

// Registry 在构造时验证平台声明，之后只读。
type Registry struct{ platforms map[string]Provider }

func NewRegistry(platforms ...Provider) (*Registry, error) {
	r := &Registry{platforms: make(map[string]Provider, len(platforms))}
	for _, p := range platforms {
		if p.Name == "" {
			return nil, fmt.Errorf("provider name is empty")
		}
		if p.NewApplier == nil && p.NewDeployer == nil {
			return nil, fmt.Errorf("provider %q has no capabilities", p.Name)
		}
		if _, exists := r.platforms[p.Name]; exists {
			return nil, fmt.Errorf("duplicate provider %q", p.Name)
		}
		r.platforms[p.Name] = p
	}
	return r, nil
}

func (r *Registry) Applier(name string, cfg ApplyConfig) (Applier, error) {
	p, ok := r.platforms[name]
	if !ok {
		return nil, fmt.Errorf("unknown apply provider %q", name)
	}
	if p.NewApplier == nil {
		return nil, fmt.Errorf("provider %q does not support apply", name)
	}
	return p.NewApplier(cfg)
}

func (r *Registry) Deployer(name string, cfg DeployConfig) (Deployer, error) {
	p, ok := r.platforms[name]
	if !ok {
		return nil, fmt.Errorf("unknown deploy provider %q", name)
	}
	if p.NewDeployer == nil {
		return nil, fmt.Errorf("provider %q does not support deploy", name)
	}
	return p.NewDeployer(cfg)
}
