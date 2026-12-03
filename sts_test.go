package AutoCert

import (
	"os"
	"testing"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

func TestCLISeparateSTSCredentials(t *testing.T) {
	oldArgs, oldCfg := os.Args, Cfg
	oldDomain, oldEmail, oldDNS, oldCDN, oldRenew, oldVersion := *domain, *email, *dnsSecurityToken, *cdnSecurityToken, *renew, *version
	defer func() {
		os.Args = oldArgs
		Cfg = oldCfg
		*domain = oldDomain
		*email = oldEmail
		*dnsSecurityToken = oldDNS
		*cdnSecurityToken = oldCDN
		*renew = oldRenew
		*version = oldVersion
	}()
	os.Args = []string{"autocert"}
	*domain = "example.invalid"
	*email = "test@example.invalid"
	*version = false
	*dnsSecurityToken = "fake-dns-token"
	*cdnSecurityToken = "fake-cdn-token"
	InitCLI()
	if Cfg.DNSCredentials.SecurityToken != *dnsSecurityToken || Cfg.CertCredentials.SecurityToken != *cdnSecurityToken {
		t.Fatal("CLI token configuration mismatch")
	}
	*dnsSecurityToken = ""
	*cdnSecurityToken = ""
	InitCLI()
	if Cfg.DNSCredentials.SecurityToken != "" || Cfg.CertCredentials.SecurityToken != "" {
		t.Fatal("legacy credentials inherited a token")
	}
}
func TestFactoriesKeepSTSCredentialsSeparate(t *testing.T) {
	var aopts provider.ApplyConfig
	var dopts provider.DeployConfig
	r, err := provider.NewRegistry(
		provider.Provider{Name: "dns", NewApplier: func(cfg provider.ApplyConfig) (provider.Applier, error) { aopts = cfg; return &fakeApplicant{}, nil }},
		provider.Provider{Name: "cdn", NewDeployer: func(cfg provider.DeployConfig) (provider.Deployer, error) { dopts = cfg; return &fakeDeployer{}, nil }},
	)
	if err != nil {
		t.Fatal(err)
	}
	w := workflow{registry: r}
	cfg := config.Config{DNSSiteID: "dns-site", DeploySiteID: "cdn-site", DNSRegion: "dns-region", DeployRegion: "cdn-region", ApplyPlatform: "dns", DeployPlatform: "cdn", DNSCredentials: config.ICredentials{AccessKeyId: "dns-id", AccessKeySecret: "dns-secret", SecurityToken: "fake-dns-token"}, CertCredentials: config.ICredentials{AccessKeyId: "cdn-id", AccessKeySecret: "cdn-secret", SecurityToken: "fake-cdn-token"}}
	if _, err := w.applier(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := w.deployer(cfg); err != nil {
		t.Fatal(err)
	}
	if aopts.SiteID != cfg.DNSSiteID || dopts.SiteID != cfg.DeploySiteID || aopts.Region != cfg.DNSRegion || dopts.Region != cfg.DeployRegion {
		t.Fatal("site/region settings crossed between DNS and deployment")
	}
	if aopts.ICredentials != cfg.DNSCredentials || dopts.ICredentials != cfg.CertCredentials {
		t.Fatal("credentials crossed between DNS and certificate services")
	}
	cfg.DNSCredentials.SecurityToken = ""
	if _, err := w.applier(cfg); err != nil {
		t.Fatal(err)
	}
	if aopts.SecurityToken != "" {
		t.Fatal("CDN token leaked to DNS")
	}
}
