package aliyun

import (
	"context"
	"fmt"
	"net/http"
	"time"

	cdn20180510 "github.com/alibabacloud-go/cdn-20180510/v5/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"

	"github.com/tiyee/AutoCert/internal/provider"
)

type aliyunAPI interface {
	SetCdnDomainSSLCertificateWithOptions(*cdn20180510.SetCdnDomainSSLCertificateRequest, *util.RuntimeOptions) (*cdn20180510.SetCdnDomainSSLCertificateResponse, error)
	DescribeDomainCertificateInfoWithOptions(*cdn20180510.DescribeDomainCertificateInfoRequest, *util.RuntimeOptions) (*cdn20180510.DescribeDomainCertificateInfoResponse, error)
}

type AliyunCdn struct {
	client aliyunAPI
}

func newDeployer(cfg provider.DeployConfig) (provider.Deployer, error) {
	client, err := cdn20180510.NewClient(&openapi.Config{
		AccessKeyId: tea.String(cfg.AccessKeyId), AccessKeySecret: tea.String(cfg.AccessKeySecret),
		SecurityToken: tea.String(cfg.SecurityToken), Endpoint: tea.String("cdn.aliyuncs.com"),
	})
	if err != nil {
		return nil, err
	}
	return &AliyunCdn{client: client}, nil
}

func (a *AliyunCdn) Deploy(ctx context.Context, domain string, cert *provider.Certificate) (provider.DeployResult, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	certName := fmt.Sprintf("%s-%s", domain, time.Now().Format(time.DateTime))
	setCdnDomainSSLCertificateRequest := &cdn20180510.SetCdnDomainSSLCertificateRequest{
		DomainName:  tea.String(domain),
		CertName:    tea.String(certName),
		CertType:    tea.String("upload"),
		SSLProtocol: tea.String("on"),
		SSLPub:      tea.String(cert.Certificate),
		SSLPri:      tea.String(cert.PrivateKey),
		CertRegion:  tea.String("cn-hangzhou"),
	}

	runtime := &util.RuntimeOptions{}

	resp, err := a.client.SetCdnDomainSSLCertificateWithOptions(setCdnDomainSSLCertificateRequest, runtime)
	if err != nil {
		return "", err
	}
	if resp == nil || resp.StatusCode == nil {
		return "", fmt.Errorf("deploy returned an empty response")
	}
	if tea.Int32Value(resp.StatusCode) < 200 || tea.Int32Value(resp.StatusCode) >= 300 {
		return "", fmt.Errorf("set cdn domain ssl certificate failed")
	}

	return provider.Deployed, nil
}

func (a *AliyunCdn) Search(ctx context.Context, domain string) ([]provider.CertStat, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resp, err := a.client.DescribeDomainCertificateInfoWithOptions(&cdn20180510.DescribeDomainCertificateInfoRequest{DomainName: tea.String(domain)}, &util.RuntimeOptions{})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StatusCode == nil || tea.Int32Value(resp.StatusCode) != http.StatusOK || resp.Body == nil {
		return nil, fmt.Errorf("query domain certificate returned an invalid response")
	}
	if resp.Body.CertInfos == nil {
		return nil, nil
	}
	var results []provider.CertStat
	for _, item := range resp.Body.CertInfos.CertInfo {
		if item == nil {
			return nil, fmt.Errorf("query domain certificate returned an empty item")
		}
		if tea.StringValue(item.ServerCertificateStatus) != "on" {
			continue
		}
		end, err := time.Parse(time.RFC3339, tea.StringValue(item.CertExpireTime))
		if err != nil {
			return nil, fmt.Errorf("invalid domain certificate expiration: %w", err)
		}
		results = append(results, provider.CertStat{LastTime: end.Unix(), CertName: tea.StringValue(item.CertName), CertId: tea.StringValue(item.CertId)})
	}
	return results, nil
}
