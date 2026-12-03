// Package aliyunlb 管理指定负载均衡监听器的默认服务器证书。
package aliyunlb

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"

	"github.com/tiyee/AutoCert/internal/provider"
)

type targetConfig string

var regionPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)+$`)

func (kind targetConfig) Configure(cfg *provider.Options) error {
	if err := (provider.AccessKeyConfiger{}).Configure(cfg); err != nil {
		return err
	}
	if !regionPattern.MatchString(cfg.Region) {
		return fmt.Errorf("--deploy-region must specify the load balancer region")
	}
	if kind == "clb" {
		for key := range cfg.Extra {
			if key != "load-balancer-id" && key != "listener-port" {
				return fmt.Errorf("unknown CLB --extra key %q", key)
			}
		}
		if cfg.Extra["load-balancer-id"] == "" {
			return fmt.Errorf("CLB requires load-balancer-id in --extra")
		}
		_, err := clbPort(cfg.Extra["listener-port"])
		return err
	}
	for key := range cfg.Extra {
		if key != "listener-id" && key != "cas-region" {
			return fmt.Errorf("unknown ALB --extra key %q", key)
		}
	}
	if cfg.Extra["listener-id"] == "" {
		return fmt.Errorf("ALB requires listener-id in --extra")
	}
	if region := cfg.Extra["cas-region"]; region != "" && region != "cn-hangzhou" && region != "ap-southeast-1" {
		return fmt.Errorf("cas-region in --extra must be cn-hangzhou or ap-southeast-1")
	}
	return nil
}

func clbPort(raw string) (int32, error) {
	port, err := strconv.ParseUint(raw, 10, 16)
	if err != nil || port == 0 {
		return 0, fmt.Errorf("CLB requires listener-port in --extra to be an integer from 1 to 65535")
	}
	return int32(port), nil
}

func CLB(name string) provider.Provider {
	return provider.Provider{Name: name, DeployConfiger: targetConfig("clb"), NewDeployer: newCLB}
}

func ALB() provider.Provider {
	return provider.Provider{Name: "alb", DeployConfiger: targetConfig("alb"), NewDeployer: newALB}
}

func sdkConfig(cfg provider.DeployConfig, region string) *openapi.Config {
	return &openapi.Config{
		RegionId: &region, AccessKeyId: &cfg.AccessKeyId, AccessKeySecret: &cfg.AccessKeySecret,
		SecurityToken: &cfg.SecurityToken, ConnectTimeout: new(10000), ReadTimeout: new(60000),
	}
}

// 上传请求含私钥，SDK 的原始错误可能含请求 URL 或响应正文。
func requestError(ctx context.Context, action string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var coded interface{ GetCode() *string }
	if errors.As(err, &coded) {
		return fmt.Errorf("%s failed (%s)", action, dara.StringValue(coded.GetCode()))
	}
	if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok {
		return fmt.Errorf("%s failed (%s)", action, dara.StringValue(sdkErr.Code))
	}
	return fmt.Errorf("%s failed (%T)", action, err)
}

func certificateName(cert *provider.Certificate) (string, error) {
	if cert == nil || cert.Certificate == "" || cert.PrivateKey == "" {
		return "", fmt.Errorf("certificate and private key are required")
	}
	hash := sha256.Sum256([]byte(cert.Certificate))
	return fmt.Sprintf("AutoCert-%x", hash[:16]), nil
}

// 续期只接受当前监听器上覆盖申请域名的证书。首次部署可显式替换原默认证书。
func coversDomain(domain, commonName string, sans []*string) bool {
	names := make([]string, 0, len(sans))
	for _, name := range sans {
		if name != nil {
			names = append(names, *name)
		}
	}
	if len(names) == 0 {
		names = append(names, commonName)
	}
	domain = strings.TrimSuffix(domain, ".")
	cert := x509.Certificate{DNSNames: names}
	return domain != "" && cert.VerifyHostname(domain) == nil
}
