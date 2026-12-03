package aliyun

import (
	"context"
	"errors"
	"testing"
	"time"

	cdn "github.com/alibabacloud-go/cdn-20180510/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"

	"github.com/tiyee/AutoCert/internal/provider"
)

type fakeAliyunAPI struct {
	response *cdn.DescribeDomainCertificateInfoResponse
	domain   string
}

func (f *fakeAliyunAPI) SetCdnDomainSSLCertificateWithOptions(req *cdn.SetCdnDomainSSLCertificateRequest, _ *util.RuntimeOptions) (*cdn.SetCdnDomainSSLCertificateResponse, error) {
	if tea.StringValue(req.DomainName) != "example.invalid" || tea.StringValue(req.SSLPub) != "fake-cert" || tea.StringValue(req.SSLPri) != "fake-key" {
		return nil, errors.New("wrong certificate or domain")
	}
	return &cdn.SetCdnDomainSSLCertificateResponse{StatusCode: tea.Int32(200)}, nil
}
func (f *fakeAliyunAPI) DescribeDomainCertificateInfoWithOptions(req *cdn.DescribeDomainCertificateInfoRequest, _ *util.RuntimeOptions) (*cdn.DescribeDomainCertificateInfoResponse, error) {
	f.domain = tea.StringValue(req.DomainName)
	return f.response, nil
}
func TestAliyunUsesBoundCertificateExpiry(t *testing.T) {
	f := &fakeAliyunAPI{response: &cdn.DescribeDomainCertificateInfoResponse{StatusCode: tea.Int32(200), Body: &cdn.DescribeDomainCertificateInfoResponseBody{CertInfos: &cdn.DescribeDomainCertificateInfoResponseBodyCertInfos{CertInfo: []*cdn.DescribeDomainCertificateInfoResponseBodyCertInfosCertInfo{{ServerCertificateStatus: tea.String("on"), CertExpireTime: tea.String("2026-11-01T00:00:00Z"), CertId: tea.String("bound")}}}}}}
	d := &AliyunCdn{client: f}
	certs, err := d.Search(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if f.domain != "example.com" || len(certs) != 1 || certs[0].CertId != "bound" {
		t.Fatal(certs)
	}
	if time.Unix(certs[0].LastTime, 0).UTC().Format(time.RFC3339) != "2026-11-01T00:00:00Z" {
		t.Fatal(certs)
	}
	f.response.StatusCode = tea.Int32(500)
	if _, err := d.Search(context.Background(), "example.com"); err == nil {
		t.Fatal("HTTP error swallowed")
	}
	f.response.StatusCode = tea.Int32(200)
	f.response.Body.CertInfos.CertInfo[0].CertExpireTime = nil
	if _, err := d.Search(context.Background(), "example.com"); err == nil {
		t.Fatal("empty expiry accepted")
	}
}

func TestDeployResult(t *testing.T) {
	d := &AliyunCdn{client: &fakeAliyunAPI{}}
	got, err := d.Deploy(t.Context(), "example.invalid", &provider.Certificate{Certificate: "fake-cert", PrivateKey: "fake-key"})
	if err != nil || got != provider.Deployed {
		t.Fatalf("Deploy returned %q, %v", got, err)
	}
}
