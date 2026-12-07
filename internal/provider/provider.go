// Package provider 定义平台可以独立提供的申请、部署及查询能力。
package provider

import (
	"context"
	"fmt"
	"maps"

	"github.com/go-acme/lego/v4/certcrypto"

	"github.com/tiyee/AutoCert/internal/config"
)

// Options 只包含当前申请端或部署端的配置。
type Options struct {
	config.ICredentials
	Extra          map[string]string
	SiteID, Region string
}

// Configer 校验本端配置并填充平台默认值。注册表传入配置副本。
type Configer interface {
	Configure(*Options) error
}

// AccessKeyConfiger 适用于使用 AK/SK 和可选 STS Token 的平台。
type AccessKeyConfiger struct{}

func (AccessKeyConfiger) Configure(cfg *Options) error {
	if cfg.AccessKeyId == "" || cfg.AccessKeySecret == "" {
		return fmt.Errorf("access key ID and secret are required")
	}
	return nil
}

type ApplyConfig struct {
	Options
	Nameservers []string
}

type DeployConfig = Options

type ApplyRequest struct {
	Domain, Email string
	KeyType       certcrypto.KeyType
}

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
	Name           string
	ApplyConfiger  Configer
	DeployConfiger Configer
	NewApplier     func(ApplyConfig) (Applier, error)
	NewDeployer    func(DeployConfig) (Deployer, error)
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

func (r *Registry) applyProvider(name string, cfg *ApplyConfig) (Provider, error) {
	p, ok := r.platforms[name]
	if !ok {
		return Provider{}, fmt.Errorf("unknown apply provider %q", name)
	}
	if p.NewApplier == nil {
		return Provider{}, fmt.Errorf("provider %q does not support apply", name)
	}
	return p, configure("apply", name, p.ApplyConfiger, &cfg.Options)
}

func (r *Registry) deployProvider(name string, cfg *DeployConfig) (Provider, error) {
	p, ok := r.platforms[name]
	if !ok {
		return Provider{}, fmt.Errorf("unknown deploy provider %q", name)
	}
	if p.NewDeployer == nil {
		return Provider{}, fmt.Errorf("provider %q does not support deploy", name)
	}
	return p, configure("deploy", name, p.DeployConfiger, cfg)
}

func configure(role, name string, c Configer, cfg *Options) error {
	cfg.Extra = maps.Clone(cfg.Extra)
	if c != nil {
		if err := c.Configure(cfg); err != nil {
			return fmt.Errorf("%s provider %q configuration: %w", role, name, err)
		}
	}
	return nil
}

func (r *Registry) ValidateApplyConfig(name string, cfg ApplyConfig) error {
	_, err := r.applyProvider(name, &cfg)
	return err
}

func (r *Registry) ValidateDeployConfig(name string, cfg DeployConfig) error {
	_, err := r.deployProvider(name, &cfg)
	return err
}

func (r *Registry) Applier(name string, cfg ApplyConfig) (Applier, error) {
	p, err := r.applyProvider(name, &cfg)
	if err != nil {
		return nil, err
	}
	return p.NewApplier(cfg)
}

func (r *Registry) Deployer(name string, cfg DeployConfig) (Deployer, error) {
	p, err := r.deployProvider(name, &cfg)
	if err != nil {
		return nil, err
	}
	return p.NewDeployer(cfg)
}
