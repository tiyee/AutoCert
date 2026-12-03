package AutoCert

import (
	"context"
	"fmt"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Renew(cfg config.Config) error {
	return defaultWorkflow.renew(context.Background(), cfg)
}

func (w workflow) renew(ctx context.Context, cfg config.Config) error {
	cfg = cfg.WithDefaults()
	sslClient, err := w.deployer(cfg)
	if err != nil {
		return err
	}
	certs, err := search(ctx, cfg, sslClient)
	if err != nil {
		return err
	}
	if cfg.AutoCreate && len(certs) == 0 {
		return w.certOnly(ctx, cfg)
	}
	selectCert := provider.LatestCertificate
	if selector, ok := sslClient.(provider.RenewalSelector); ok {
		selectCert = selector.SelectRenewalCertificate
	}
	selected, ok := selectCert(certs)
	if !ok {
		return fmt.Errorf("no certs found; use --certonly for initial issuance")
	}
	if selected.LastTime <= 0 {
		return fmt.Errorf("certificate has no valid expiration time")
	}
	if !selected.Renewable() {
		fmt.Println("Certificate no need renew")
		return nil
	}
	applyClient, err := w.applier(cfg)
	if err != nil {
		return err
	}
	return applyAndDeploy(ctx, cfg, applyClient, sslClient)
}
