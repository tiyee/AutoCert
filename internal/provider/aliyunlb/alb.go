package aliyunlb

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	alb "github.com/alibabacloud-go/alb-20200616/v2/client"
	cas "github.com/alibabacloud-go/cas-20200407/v4/client"
	"github.com/alibabacloud-go/tea/dara"

	"github.com/tiyee/AutoCert/internal/provider"
)

type albDeployer struct {
	client              *alb.Client
	cas                 *cas.Client
	listener, casRegion string
}

func newALB(cfg provider.DeployConfig) (provider.Deployer, error) {
	client, err := alb.NewClient(sdkConfig(cfg, cfg.Region))
	if err != nil {
		return nil, err
	}
	region := cmp.Or(cfg.Extra["cas-region"], "cn-hangzhou")
	certs, err := cas.NewClient(sdkConfig(cfg, region))
	if err != nil {
		return nil, err
	}
	return &albDeployer{client: client, cas: certs, listener: cfg.Extra["listener-id"], casRegion: region}, nil
}

func (a *albDeployer) defaultCertificate(ctx context.Context) (string, error) {
	resp, err := a.client.GetListenerAttributeWithContext(ctx, &alb.GetListenerAttributeRequest{ListenerId: &a.listener}, &dara.RuntimeOptions{})
	if err != nil {
		return "", requestError(ctx, "GetListenerAttribute", err)
	}
	if resp == nil || resp.Body == nil || dara.StringValue(resp.Body.ListenerId) != a.listener {
		return "", fmt.Errorf("ALB did not return the requested listener")
	}
	body := resp.Body
	protocol := dara.StringValue(body.ListenerProtocol)
	if protocol != "HTTPS" && protocol != "QUIC" {
		return "", fmt.Errorf("ALB listener must use HTTPS or QUIC")
	}
	if status := dara.StringValue(body.ListenerStatus); status != "Running" && status != "Stopped" {
		return "", fmt.Errorf("ALB listener is not ready (status %q)", status)
	}
	if len(body.Certificates) == 0 {
		return "", nil
	}
	if len(body.Certificates) != 1 || body.Certificates[0] == nil || dara.StringValue(body.Certificates[0].CertificateId) == "" {
		return "", fmt.Errorf("ALB did not return a single default server certificate")
	}
	return *body.Certificates[0].CertificateId, nil
}

func (a *albDeployer) Preflight(ctx context.Context, _ string) error {
	_, err := a.defaultCertificate(ctx)
	return err
}

func (a *albDeployer) Search(ctx context.Context, domain string) ([]provider.CertStat, error) {
	id, err := a.defaultCertificate(ctx)
	if err != nil || id == "" {
		return nil, err
	}
	number, region, _ := strings.Cut(id, "-")
	if region != a.casRegion {
		return nil, fmt.Errorf("bound certificate %s is not in configured CAS region %s", id, a.casRegion)
	}
	certID, err := strconv.ParseInt(number, 10, 64)
	if err != nil || certID <= 0 {
		return nil, fmt.Errorf("invalid CAS certificate identifier %q", id)
	}
	resp, err := a.cas.GetCertificateDetailWithContext(ctx, &cas.GetCertificateDetailRequest{CertificateId: &certID}, &dara.RuntimeOptions{})
	if err != nil {
		return nil, requestError(ctx, "GetCertificateDetail", err)
	}
	if resp == nil || resp.Body == nil || dara.StringValue(resp.Body.CertIdentifier) != id || dara.Int64Value(resp.Body.NotAfter) <= 0 {
		return nil, fmt.Errorf("CAS returned invalid details for bound certificate %s", id)
	}
	cert := resp.Body
	if !coversDomain(domain, dara.StringValue(cert.CommonName), cert.SubjectAlternativeNames) {
		return nil, nil
	}
	return []provider.CertStat{{CertId: id, CertName: dara.StringValue(cert.CertificateName), Fingerprint: dara.StringValue(cert.FingerPrint), LastTime: time.UnixMilli(*cert.NotAfter).Unix()}}, nil
}

func (a *albDeployer) Deploy(ctx context.Context, _ string, cert *provider.Certificate) (provider.DeployResult, error) {
	name, err := certificateName(cert)
	if err != nil {
		return "", err
	}
	resp, err := a.cas.UploadUserCertificateWithContext(ctx, &cas.UploadUserCertificateRequest{
		Name: &name, Cert: &cert.Certificate, Key: &cert.PrivateKey, ClientToken: &name,
	}, &dara.RuntimeOptions{})
	if err != nil {
		return "", requestError(ctx, "UploadUserCertificate", err)
	}
	if resp == nil || resp.Body == nil || dara.Int64Value(resp.Body.CertId) <= 0 {
		return "", fmt.Errorf("CAS upload returned no certificate ID")
	}
	id := fmt.Sprintf("%d-%s", *resp.Body.CertId, a.casRegion)
	bound, err := a.client.UpdateListenerAttributeWithContext(ctx, &alb.UpdateListenerAttributeRequest{
		ListenerId: &a.listener, Certificates: []*alb.UpdateListenerAttributeRequestCertificates{{CertificateId: &id}},
	}, &dara.RuntimeOptions{})
	if err != nil {
		return "", fmt.Errorf("bind uploaded ALB certificate %s: %w", id, requestError(ctx, "UpdateListenerAttribute", err))
	}
	if bound == nil || bound.Body == nil || dara.StringValue(bound.Body.JobId) == "" {
		return "", fmt.Errorf("ALB returned no binding job for uploaded certificate %s", id)
	}
	return provider.Submitted, nil
}
