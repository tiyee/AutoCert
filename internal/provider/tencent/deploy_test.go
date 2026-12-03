package tencent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	ssl "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"

	"github.com/tiyee/AutoCert/internal/provider"
)

type fakeTencentAPI struct {
	pages []*ssl.DescribeCertificatesResponse
	calls int
}

func (f *fakeTencentAPI) UploadCertificateWithContext(_ context.Context, req *ssl.UploadCertificateRequest) (*ssl.UploadCertificateResponse, error) {
	if tea.StringValue(req.CertificatePublicKey) != "fake-cert" || tea.StringValue(req.CertificatePrivateKey) != "fake-key" {
		return nil, errors.New("wrong certificate")
	}
	return &ssl.UploadCertificateResponse{Response: &ssl.UploadCertificateResponseParams{CertificateId: tea.String("upload-id")}}, nil
}
func (f *fakeTencentAPI) DescribeCertificatesWithContext(_ context.Context, req *ssl.DescribeCertificatesRequest) (*ssl.DescribeCertificatesResponse, error) {
	if tea.Uint64Value(req.Offset) != uint64(f.calls) {
		return nil, errors.New("wrong offset")
	}
	rsp := f.pages[f.calls]
	f.calls++
	return rsp, nil
}
func tencentPage(total uint64, certs ...*ssl.Certificates) *ssl.DescribeCertificatesResponse {
	return &ssl.DescribeCertificatesResponse{Response: &ssl.DescribeCertificatesResponseParams{TotalCount: tea.Uint64(total), Certificates: certs}}
}
func TestTencentSearchPaginationAndFiltering(t *testing.T) {
	f := &fakeTencentAPI{pages: []*ssl.DescribeCertificatesResponse{
		tencentPage(3, &ssl.Certificates{Domain: tea.String("notexample.com"), Status: tea.Uint64(1)}),
		tencentPage(3, &ssl.Certificates{Domain: tea.String("*.example.com"), Status: tea.Uint64(1), CertEndTime: tea.String("2026-11-01 08:00:00")}),
		tencentPage(3, &ssl.Certificates{Domain: tea.String("www.example.com"), Status: tea.Uint64(10)}),
	}}
	d := &Tencent{client: f}
	certs, err := d.Search(context.Background(), "www.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(certs) != 1 || f.calls != 3 {
		t.Fatalf("certs %d calls %d", len(certs), f.calls)
	}
	if time.Unix(certs[0].LastTime, 0).UTC().Format(time.RFC3339) != "2026-11-01T00:00:00Z" {
		t.Fatal(certs)
	}
}
func TestTencentSearchInvalidResponses(t *testing.T) {
	for _, rsp := range []*ssl.DescribeCertificatesResponse{nil, {Response: &ssl.DescribeCertificatesResponseParams{}}, tencentPage(1), tencentPage(1, &ssl.Certificates{Domain: tea.String("example.com"), Status: tea.Uint64(1)})} {
		d := &Tencent{client: &fakeTencentAPI{pages: []*ssl.DescribeCertificatesResponse{rsp}}}
		if _, err := d.Search(context.Background(), "example.com"); err == nil {
			t.Fatal("invalid response accepted")
		}
	}
}

func TestTencentExpiry(t *testing.T) {
	got, err := parseTencentExpiry("2026-11-01 08:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if got.UTC().Format(time.RFC3339) != "2026-11-01T00:00:00Z" {
		t.Fatal(got)
	}
	for _, value := range []string{"", "invalid"} {
		if _, err := parseTencentExpiry(value); err == nil {
			t.Fatal("accepted invalid expiry")
		}
	}
}
func TestCoversDomain(t *testing.T) {
	for _, tc := range []struct {
		pattern, domain string
		want            bool
	}{
		{"*.example.com", "www.example.com", true}, {"*.example.com", "example.com", false}, {"*.example.com", "a.b.example.com", false}, {"*.example.com", "*.example.com", true}, {"www.example.com", "*.example.com", false}, {"EXAMPLE.COM.", "example.com", true}, {"badexample.com", "example.com", false}, {"", "", false},
	} {
		if got := coversDomain(tc.pattern, tc.domain); got != tc.want {
			t.Errorf("%s covers %s: %v", tc.pattern, tc.domain, got)
		}
	}
}

func TestDeployResult(t *testing.T) {
	d := &Tencent{client: &fakeTencentAPI{}}
	got, err := d.Deploy(t.Context(), "example.invalid", &provider.Certificate{Certificate: "fake-cert", PrivateKey: "fake-key"})
	if err != nil || got != provider.Uploaded {
		t.Fatalf("Deploy returned %q, %v", got, err)
	}
}
