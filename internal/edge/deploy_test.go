package edge

import (
	"context"
	"testing"
	"time"

	"github.com/tiyee/AutoCert/internal/provider"
)

type fakeEdgeAPI struct{ domain string }

func (f *fakeEdgeAPI) CheckTarget(ctx context.Context, domain string) error {
	f.domain = domain
	return ctx.Err()
}
func (f *fakeEdgeAPI) Deploy(ctx context.Context, domain, public, private string) error {
	f.domain = domain
	if public != "fake-cert" || private != "fake-key" {
		panic("wrong certificate")
	}
	return ctx.Err()
}
func (f *fakeEdgeAPI) Certificates(context.Context, string) ([]Certificate, error) {
	return []Certificate{{ID: "bound", Expires: time.Unix(1700000000, 0)}}, nil
}
func TestEdgeDeployerBridge(t *testing.T) {
	f := &fakeEdgeAPI{}
	d := &Deployer{Client: f}
	cert := &provider.Certificate{Certificate: "fake-cert", PrivateKey: "fake-key"}
	if result, err := d.Deploy(context.Background(), "example.invalid", cert); err != nil || result != provider.Submitted {
		t.Fatal(err)
	}
	if f.domain != "example.invalid" {
		t.Fatal("wrong deployment domain")
	}
	certs, err := d.Search(context.Background(), "example.invalid")
	if err != nil || len(certs) != 1 || certs[0].LastTime != 1700000000 {
		t.Fatal("expiry conversion failed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.Deploy(ctx, "example.invalid", cert); err == nil {
		t.Fatal("context lost")
	}
}

func TestEdgePreflightBridge(t *testing.T) {
	f := &fakeEdgeAPI{}
	d := &Deployer{Client: f}
	if err := d.Preflight(context.Background(), "example.invalid"); err != nil || f.domain != "example.invalid" {
		t.Fatal("target preflight not forwarded")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if d.Preflight(ctx, "example.invalid") == nil {
		t.Fatal("preflight context lost")
	}
}
