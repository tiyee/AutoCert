package AutoCert

import (
	"context"
	"fmt"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
	"github.com/tiyee/AutoCert/internal/provider/builtin"
)

type workflow struct{ registry *provider.Registry }

var defaultWorkflow = workflow{registry: builtin.NewRegistry()}

func applyConfig(cfg config.Config) provider.ApplyConfig {
	return provider.ApplyConfig{
		ICredentials: cfg.DNSCredentials, Region: cfg.DNSRegion, SiteID: cfg.DNSSiteID,
		Nameservers: []string{"1.1.1.1", "8.8.8.8"},
	}
}

func deployConfig(cfg config.Config) provider.DeployConfig {
	return provider.DeployConfig{
		ICredentials: cfg.CertCredentials, Region: cfg.DeployRegion, SiteID: cfg.DeploySiteID,
		Extra: cfg.Extra,
	}
}

func (w workflow) applier(cfg config.Config) (provider.Applier, error) {
	return w.registry.Applier(cfg.ApplyPlatform, applyConfig(cfg))
}

func (w workflow) deployer(cfg config.Config) (provider.Deployer, error) {
	return w.registry.Deployer(cfg.DeployPlatform, deployConfig(cfg))
}

func apply(ctx context.Context, cfg config.Config, a provider.Applier) (*provider.Certificate, error) {
	cert, err := a.Apply(ctx, provider.ApplyRequest{Domain: cfg.Domain, Email: cfg.Email, KeyType: cfg.KeyType})
	if err != nil {
		return nil, fmt.Errorf("apply: %w", err)
	}
	if cert == nil {
		return nil, fmt.Errorf("apply returned no certificate")
	}
	return cert, nil
}

func search(ctx context.Context, cfg config.Config, d provider.Deployer) ([]provider.CertStat, error) {
	reader, ok := d.(provider.CertificateReader)
	if !ok {
		return nil, fmt.Errorf("provider %q does not support certificate search", cfg.DeployPlatform)
	}
	certs, err := reader.Search(ctx, cfg.Domain)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return certs, nil
}

// Apply 供独立申请入口使用。
func Apply(ctx context.Context, cfg config.Config) (*provider.Certificate, error) {
	cfg = cfg.WithDefaults()
	a, err := defaultWorkflow.applier(cfg)
	if err != nil {
		return nil, err
	}
	return apply(ctx, cfg, a)
}

// Search 查询部署端的证书状态。
func Search(ctx context.Context, cfg config.Config) ([]provider.CertStat, error) {
	cfg = cfg.WithDefaults()
	d, err := defaultWorkflow.deployer(cfg)
	if err != nil {
		return nil, err
	}
	return search(ctx, cfg, d)
}

func applyAndDeploy(ctx context.Context, cfg config.Config, a provider.Applier, d provider.Deployer) error {
	cert, err := apply(ctx, cfg, a)
	if err != nil {
		return err
	}
	result, err := d.Deploy(ctx, cfg.Domain, cert)
	if err != nil {
		return fmt.Errorf("deploy: %w", err)
	}
	switch result {
	case provider.Uploaded:
		fmt.Println("Successfully uploaded; CDN binding is not performed")
	case provider.Submitted:
		fmt.Println("Certificate deployment submitted successfully")
	case provider.Deployed:
		fmt.Println("Successfully deployed")
	default:
		return fmt.Errorf("deploy provider returned unknown result %q", result)
	}
	return nil
}
