package aliyunlb

import (
	"context"
	"fmt"
	"time"

	slb "github.com/alibabacloud-go/slb-20140515/v4/client"
	"github.com/alibabacloud-go/tea/dara"

	"github.com/tiyee/AutoCert/internal/provider"
)

type clbDeployer struct {
	client           *slb.Client
	region, instance string
	port             int32
}

func newCLB(cfg provider.DeployConfig) (provider.Deployer, error) {
	port, err := clbPort(cfg.Extra["listener-port"])
	if err != nil {
		return nil, err
	}
	client, err := slb.NewClient(sdkConfig(cfg, cfg.Region))
	if err != nil {
		return nil, err
	}
	return &clbDeployer{client: client, region: cfg.Region, instance: cfg.Extra["load-balancer-id"], port: port}, nil
}

func (c *clbDeployer) defaultCertificate(ctx context.Context) (string, error) {
	resp, err := c.client.DescribeLoadBalancerHTTPSListenerAttributeWithContext(ctx, &slb.DescribeLoadBalancerHTTPSListenerAttributeRequest{
		RegionId: &c.region, LoadBalancerId: &c.instance, ListenerPort: &c.port,
	}, &dara.RuntimeOptions{})
	if err != nil {
		return "", requestError(ctx, "DescribeLoadBalancerHTTPSListenerAttribute", err)
	}
	if resp == nil || resp.Body == nil || dara.Int32Value(resp.Body.ListenerPort) != c.port {
		return "", fmt.Errorf("CLB did not return the requested HTTPS listener")
	}
	return dara.StringValue(resp.Body.ServerCertificateId), nil
}

func (c *clbDeployer) Preflight(ctx context.Context, _ string) error {
	_, err := c.defaultCertificate(ctx)
	return err
}

func (c *clbDeployer) Search(ctx context.Context, domain string) ([]provider.CertStat, error) {
	id, err := c.defaultCertificate(ctx)
	if err != nil || id == "" {
		return nil, err
	}
	resp, err := c.client.DescribeServerCertificatesWithContext(ctx, &slb.DescribeServerCertificatesRequest{
		RegionId: &c.region, ServerCertificateId: &id,
	}, &dara.RuntimeOptions{})
	if err != nil {
		return nil, requestError(ctx, "DescribeServerCertificates", err)
	}
	if resp == nil || resp.Body == nil || resp.Body.ServerCertificates == nil {
		return nil, fmt.Errorf("CLB returned no details for bound certificate %s", id)
	}
	for _, cert := range resp.Body.ServerCertificates.ServerCertificate {
		if cert == nil || dara.StringValue(cert.ServerCertificateId) != id {
			continue
		}
		var sans []*string
		if cert.SubjectAlternativeNames != nil {
			sans = cert.SubjectAlternativeNames.SubjectAlternativeName
		}
		if !coversDomain(domain, dara.StringValue(cert.CommonName), sans) {
			return nil, nil
		}
		end, err := time.Parse(time.RFC3339, dara.StringValue(cert.ExpireTime))
		if err != nil {
			return nil, fmt.Errorf("invalid expiration for CLB certificate %s: %w", id, err)
		}
		return []provider.CertStat{{CertId: id, CertName: dara.StringValue(cert.ServerCertificateName), Fingerprint: dara.StringValue(cert.Fingerprint), LastTime: end.Unix()}}, nil
	}
	return nil, fmt.Errorf("bound CLB certificate %s not found", id)
}

func (c *clbDeployer) Deploy(ctx context.Context, _ string, cert *provider.Certificate) (provider.DeployResult, error) {
	name, err := certificateName(cert)
	if err != nil {
		return "", err
	}
	resp, err := c.client.UploadServerCertificateWithContext(ctx, &slb.UploadServerCertificateRequest{
		RegionId: &c.region, ServerCertificateName: &name, ServerCertificate: &cert.Certificate, PrivateKey: &cert.PrivateKey,
	}, &dara.RuntimeOptions{})
	if err != nil {
		return "", requestError(ctx, "UploadServerCertificate", err)
	}
	if resp == nil || resp.Body == nil || dara.StringValue(resp.Body.ServerCertificateId) == "" {
		return "", fmt.Errorf("CLB upload returned no certificate ID")
	}
	id := resp.Body.ServerCertificateId
	bound, err := c.client.SetLoadBalancerHTTPSListenerAttributeWithContext(ctx, &slb.SetLoadBalancerHTTPSListenerAttributeRequest{
		RegionId: &c.region, LoadBalancerId: &c.instance, ListenerPort: &c.port, ServerCertificateId: id,
	}, &dara.RuntimeOptions{})
	if err != nil {
		return "", fmt.Errorf("bind uploaded CLB certificate %s: %w", *id, requestError(ctx, "SetLoadBalancerHTTPSListenerAttribute", err))
	}
	if bound == nil || bound.Body == nil || dara.StringValue(bound.Body.RequestId) == "" {
		return "", fmt.Errorf("CLB did not confirm binding uploaded certificate %s", *id)
	}
	return provider.Deployed, nil
}
