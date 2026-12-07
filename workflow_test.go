package AutoCert

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v4/certcrypto"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

type fakeApplicant struct {
	calls   int
	err     error
	request provider.ApplyRequest
}

func (f *fakeApplicant) Apply(_ context.Context, req provider.ApplyRequest) (*provider.Certificate, error) {
	f.calls++
	f.request = req
	if f.err != nil {
		return nil, f.err
	}
	return &provider.Certificate{}, nil
}

type fakeDeployer struct {
	certs                []provider.CertStat
	searchErr, deployErr error
	deployed             int
}

func (f *fakeDeployer) Search(context.Context, string) ([]provider.CertStat, error) {
	return f.certs, f.searchErr
}
func (f *fakeDeployer) Deploy(context.Context, string, *provider.Certificate) (provider.DeployResult, error) {
	f.deployed++
	return provider.Deployed, f.deployErr
}

func testWorkflow(t *testing.T, a provider.Applier, d provider.Deployer) workflow {
	t.Helper()
	r, err := provider.NewRegistry(
		provider.Provider{Name: "test-dns", NewApplier: func(provider.ApplyConfig) (provider.Applier, error) { return a, nil }},
		provider.Provider{Name: "test-cdn", NewDeployer: func(provider.DeployConfig) (provider.Deployer, error) { return d, nil }},
	)
	if err != nil {
		t.Fatal(err)
	}
	return workflow{registry: r}
}

func setupFlow(t *testing.T) (workflow, config.Config, *fakeApplicant, *fakeDeployer) {
	a, d := &fakeApplicant{}, &fakeDeployer{}
	return testWorkflow(t, a, d), config.Config{DNSPlatform: "test-dns", DeployPlatform: "test-cdn", Domain: "example.invalid"}, a, d
}
func TestRenewChoosesLatest(t *testing.T) {
	w, cfg, a, d := setupFlow(t)
	cfg.KeyType = certcrypto.EC384
	d.certs = []provider.CertStat{{LastTime: 1}, {LastTime: time.Now().Add(30 * 24 * time.Hour).Unix()}}
	// 有效期充足时仅查询部署端，无需初始化申请客户端。
	queryOnly := cfg
	queryOnly.ApplyPlatform = "unavailable"
	if err := w.renew(t.Context(), queryOnly); err != nil {
		t.Fatal(err)
	}
	if a.calls != 0 || d.deployed != 0 {
		t.Fatal("renewed despite valid certificate")
	}
	d.certs = []provider.CertStat{{LastTime: time.Now().Add(time.Hour).Unix()}}
	if err := w.renew(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	if a.calls != 1 || d.deployed != 1 {
		t.Fatal("renewal not deployed")
	}
	if a.request.KeyType != cfg.KeyType {
		t.Fatalf("renewal requested key type %q, want %q", a.request.KeyType, cfg.KeyType)
	}
}
func TestFlowErrors(t *testing.T) {
	w, cfg, a, d := setupFlow(t)
	if w.renew(t.Context(), cfg) == nil {
		t.Fatal("empty search accepted")
	}
	d.searchErr = errors.New("query failed")
	if w.renew(t.Context(), cfg) == nil {
		t.Fatal("query failure lost")
	}
	d.searchErr = nil
	d.certs = []provider.CertStat{{LastTime: 1}}
	a.err = errors.New("apply failed")
	if w.renew(t.Context(), cfg) == nil || d.deployed != 0 {
		t.Fatal("application failure lost")
	}
	a.err = nil
	d.deployErr = errors.New("deploy failed")
	if w.certOnly(t.Context(), cfg) == nil {
		t.Fatal("deployment failure lost")
	}
}
func TestPreflightBeforeIssuing(t *testing.T) {
	w, cfg, a, _ := setupFlow(t)
	cfg.DeployPlatform = "unsupported"
	if w.certOnly(t.Context(), cfg) == nil || a.calls != 0 {
		t.Fatal("issued before validating deploy platform")
	}
}

type preflightDeployer struct {
	*fakeDeployer
	err    error
	checks int
}

func (f *preflightDeployer) Preflight(context.Context, string) error { f.checks++; return f.err }
func (f *preflightDeployer) SelectRenewalCertificate(certs []provider.CertStat) (provider.CertStat, bool) {
	if len(certs) == 0 {
		return provider.CertStat{}, false
	}
	return certs[0], true
}
func TestTargetPreflightBeforeACME(t *testing.T) {
	_, cfg, a, d := setupFlow(t)
	checked := &preflightDeployer{fakeDeployer: d, err: errors.New("target missing")}

	w := testWorkflow(t, a, checked)
	if w.certOnly(t.Context(), cfg) == nil || a.calls != 0 || checked.checks != 1 {
		t.Fatal("ACME called before target check")
	}
	checked.err = nil
	d.certs = []provider.CertStat{{LastTime: time.Now().Add(time.Hour).Unix()}, {LastTime: time.Now().Add(40 * 24 * time.Hour).Unix()}}
	if err := w.renew(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	if a.calls != 1 || d.deployed != 1 {
		t.Fatal("platform renewal selection ignored")
	}
}

// uploadOnly 实现部署能力，可用于首次部署，但无法提供续期查询。
type uploadOnly struct {
	cert   *provider.Certificate
	domain string
}

func (d *uploadOnly) Deploy(_ context.Context, domain string, cert *provider.Certificate) (provider.DeployResult, error) {
	d.cert, d.domain = cert, domain
	return provider.Uploaded, nil
}

func TestOneSidedProviders(t *testing.T) {
	a, d := &fakeApplicant{}, &uploadOnly{}
	w := testWorkflow(t, a, d)
	cfg := config.Config{ApplyPlatform: "test-dns", DeployPlatform: "test-cdn", Domain: "example.invalid"}
	if err := w.certOnly(t.Context(), cfg); err != nil || d.cert == nil || d.domain != cfg.Domain || a.calls != 1 {
		t.Fatalf("first issuance: %v", err)
	}
	if err := w.renew(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "does not support certificate search") || a.calls != 1 {
		t.Fatalf("renewal without search: %v", err)
	}
	cfg.DeployPlatform = "test-dns"
	if err := w.certOnly(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "does not support deploy") || a.calls != 1 {
		t.Fatalf("unsupported deployment: %v", err)
	}
	cfg.ApplyPlatform = "test-cdn"
	if err := w.certOnly(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "does not support apply") || a.calls != 1 {
		t.Fatalf("unsupported application: %v", err)
	}
}

func TestRenewAutoCreate(t *testing.T) {
	queryErr := errors.New("query failed")
	targetErr := errors.New("target unavailable")
	for _, tc := range []struct {
		name                    string
		enabled                 bool
		certs                   []provider.CertStat
		searchErr, preflightErr error
		wantErr                 bool
		wantChecks, wantIssued  int
	}{
		{name: "empty without flag", wantErr: true},
		{name: "empty with flag", enabled: true, wantChecks: 1, wantIssued: 1},
		{name: "query failed", enabled: true, searchErr: queryErr, wantErr: true},
		{name: "preflight failed", enabled: true, preflightErr: targetErr, wantErr: true, wantChecks: 1},
		{name: "invalid expiry", enabled: true, certs: []provider.CertStat{{}}, wantErr: true},
		{name: "valid certificate", enabled: true, certs: []provider.CertStat{{LastTime: time.Now().Add(30 * 24 * time.Hour).Unix()}}},
		{name: "expired certificate", enabled: true, certs: []provider.CertStat{{LastTime: 1}}, wantIssued: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cfg, a, d := setupFlow(t)
			cfg.AutoCreate = tc.enabled
			d.certs, d.searchErr = tc.certs, tc.searchErr
			checked := &preflightDeployer{fakeDeployer: d, err: tc.preflightErr}
			w := testWorkflow(t, a, checked)
			err := w.renew(t.Context(), cfg)
			if (err != nil) != tc.wantErr {
				t.Fatalf("renew() error = %v, want error %v", err, tc.wantErr)
			}
			if tc.searchErr != nil && !errors.Is(err, tc.searchErr) || tc.preflightErr != nil && !errors.Is(err, tc.preflightErr) {
				t.Fatalf("unexpected error: %v", err)
			}
			if checked.checks != tc.wantChecks || a.calls != tc.wantIssued || d.deployed != tc.wantIssued {
				t.Fatalf("preflight/apply/deploy = %d/%d/%d, want %d/%d/%d", checked.checks, a.calls, d.deployed, tc.wantChecks, tc.wantIssued, tc.wantIssued)
			}
		})
	}
}
