package AutoCert

import (
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/tiyee/AutoCert/internal/config"
)

func TestInitCLIReturnsWithoutExiting(t *testing.T) {
	oldArgs, oldCfg := os.Args, Cfg
	oldDomain, oldEmail, oldVersion, oldRenew := *domain, *email, *version, *renew
	oldCertOnly := *certOnly
	oldPlatform, oldDNS, oldCDN := *platform, *dnsPlatform, *cdnPlatform
	oldApply, oldDeploy, oldLegacyDeploy := *applyPlatform, *deployPlatform, *legacyDeployPlatform
	oldName, oldHandling := flag.CommandLine.Name(), flag.CommandLine.ErrorHandling()
	t.Cleanup(func() {
		os.Args, Cfg = oldArgs, oldCfg
		*domain, *email, *version, *renew = oldDomain, oldEmail, oldVersion, oldRenew
		*certOnly = oldCertOnly
		*platform, *dnsPlatform, *cdnPlatform = oldPlatform, oldDNS, oldCDN
		*applyPlatform, *deployPlatform, *legacyDeployPlatform = oldApply, oldDeploy, oldLegacyDeploy
		flag.CommandLine.Init(oldName, oldHandling)
	})

	for _, tc := range []struct {
		name                  string
		args                  []string
		want                  bool
		wantApply, wantDeploy string
	}{
		{name: "missing domain and email"},
		{name: "missing email", args: []string{"--domain=example.invalid"}},
		{name: "missing domain", args: []string{"--email=test@example.invalid"}},
		{name: "help", args: []string{"--help"}},
		{name: "version", args: []string{"--version"}},
		{name: "unknown flag", args: []string{"--unknown-option"}},
		{name: "invalid flag value", args: []string{"--certonly=invalid"}},
		{name: "valid", want: true, wantApply: "aliyun", wantDeploy: "aliyun"},
		{name: "shared platform", args: []string{"--platform=esa"}, want: true, wantApply: "esa", wantDeploy: "esa"},
		{name: "legacy split", args: []string{"--dns-platform=tencent", "--cdn-platform=teo"}, want: true, wantApply: "tencent", wantDeploy: "teo"},
		{name: "explicit platforms", args: []string{"--dns-platform=esa", "--deploy-platform=teo"}, want: true, wantApply: "esa", wantDeploy: "teo"},
		{name: "DNS overrides apply alias", args: []string{"--apply--platform=teo", "--dns-platform=tencent", "--platform=esa"}, want: true, wantApply: "tencent", wantDeploy: "esa"},
		{name: "DNS first", args: []string{"--dns-platform=tencent", "--apply--platform=teo"}, want: true, wantApply: "tencent", wantDeploy: "aliyun"},
		{name: "apply alias", args: []string{"--apply--platform=teo", "--platform=esa"}, want: true, wantApply: "teo", wantDeploy: "esa"},
		{name: "deploy override", args: []string{"--platform=esa", "--cdn-platform=tencent", "--deploy-platform=teo"}, want: true, wantApply: "esa", wantDeploy: "teo"},
		{name: "old deploy spelling", args: []string{"--deploy--platform=esa", "--cdn-platform=tencent"}, want: true, wantApply: "aliyun", wantDeploy: "esa"},
		{name: "canonical deploy first", args: []string{"--deploy-platform=teo", "--deploy--platform=esa", "--cdn-platform=tencent"}, want: true, wantApply: "aliyun", wantDeploy: "teo"},
		{name: "empty overrides", args: []string{"--apply--platform=", "--deploy-platform=", "--dns-platform=teo", "--platform=tencent"}, want: true, wantApply: "teo", wantDeploy: "tencent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*domain, *email, *version = "", "", false
			*certOnly = false
			*platform, *dnsPlatform, *cdnPlatform = "aliyun", "", ""
			*applyPlatform, *deployPlatform, *legacyDeployPlatform = "", "", ""
			os.Args = append([]string{"autocert"}, tc.args...)
			if tc.want {
				os.Args = append(os.Args, "--domain=example.invalid", "--email=test@example.invalid")
			}
			if got := InitCLI(); got != tc.want {
				t.Fatalf("InitCLI() = %v, want %v", got, tc.want)
			}
			if tc.want && (Cfg.ApplyPlatform != tc.wantApply || Cfg.DeployPlatform != tc.wantDeploy) {
				t.Fatalf("resolved platforms = (%q, %q), want (%q, %q)", Cfg.ApplyPlatform, Cfg.DeployPlatform, tc.wantApply, tc.wantDeploy)
			}
		})
	}
}

func TestCredentialValidationReturnsWithoutExiting(t *testing.T) {
	oldCfg := Cfg
	t.Cleanup(func() { Cfg = oldCfg })
	for _, tc := range []struct {
		name        string
		credentials config.ICredentials
		want        bool
	}{
		{name: "missing pair"},
		{name: "missing secret", credentials: config.ICredentials{AccessKeyId: "mock-id"}},
		{name: "missing id", credentials: config.ICredentials{AccessKeySecret: "mock-secret"}},
		{name: "complete pair", credentials: config.ICredentials{AccessKeyId: "mock-id", AccessKeySecret: "mock-secret"}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			Cfg = config.Config{Domain: "example.invalid", DNSCredentials: tc.credentials, CertCredentials: tc.credentials}
			if got := ValidApplyCfg(); got != tc.want {
				t.Fatalf("ValidApplyCfg() = %v, want %v", got, tc.want)
			}
			if got := ValidDeployCfg(); got != tc.want {
				t.Fatalf("ValidDeployCfg() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDeploymentFlagAliases(t *testing.T) {
	oldArgs, oldCfg, oldRenew := os.Args, Cfg, *renew
	t.Cleanup(func() { os.Args, Cfg, *renew = oldArgs, oldCfg, oldRenew })
	suffixes := []string{"site-id", "region", "access-key-id", "access-key-secret", "security-token"}
	for _, tc := range []struct {
		name     string
		prefixes []string
		want     string
	}{
		{"legacy only", []string{"cdn"}, "cdn"},
		{"deploy only", []string{"deploy"}, "deploy"},
		{"legacy first", []string{"cdn", "deploy"}, "deploy"},
		{"deploy first", []string{"deploy", "cdn"}, "deploy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"autocert", "--domain=example.invalid", "--email=test@example.invalid"}
			for _, prefix := range tc.prefixes {
				for _, suffix := range suffixes {
					args = append(args, "--"+prefix+"-"+suffix+"="+prefix+"-"+suffix)
				}
			}
			for _, arg := range args[1:] {
				name, _, _ := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
				f := flag.Lookup(name)
				saved := f.Value.String()
				t.Cleanup(func() { _ = f.Value.Set(saved) })
			}
			os.Args = args
			if !InitCLI() {
				t.Fatal("deployment options rejected")
			}
			want := tc.want + "-"
			credentials := config.ICredentials{AccessKeyId: want + "access-key-id", AccessKeySecret: want + "access-key-secret", SecurityToken: want + "security-token"}
			if Cfg.DeploySiteID != want+"site-id" || Cfg.DeployRegion != want+"region" || Cfg.CertCredentials != credentials {
				t.Fatal("incorrect deployment option mapping")
			}
		})
	}
}
