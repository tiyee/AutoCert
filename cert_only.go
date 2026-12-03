package AutoCert

import (
	"context"
	"fmt"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

func CertOnly(cfg config.Config) error {
	return defaultWorkflow.certOnly(context.Background(), cfg)
}

func (w workflow) certOnly(ctx context.Context, cfg config.Config) error {
	cfg = cfg.WithDefaults()
	a, err := w.applier(cfg)
	if err != nil {
		return err
	}
	d, err := w.deployer(cfg)
	if err != nil {
		return err
	}
	if preflight, ok := d.(provider.PreflightDeployer); ok {
		if err := preflight.Preflight(ctx, cfg.Domain); err != nil {
			return fmt.Errorf("deployment preflight: %w", err)
		}
	}
	return applyAndDeploy(ctx, cfg, a, d)
}
