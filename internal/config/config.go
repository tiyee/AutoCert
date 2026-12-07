package config

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/go-acme/lego/v4/certcrypto"
)

type ICredentials struct {
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
}

type Config struct {
	Extra           map[string]string  `yaml:"extra"`
	DNSSiteID       string             `yaml:"dns_site_id"`
	DeploySiteID    string             `yaml:"deploy_site_id"`
	DNSRegion       string             `yaml:"dns_region"`
	DeployRegion    string             `yaml:"deploy_region"`
	ApplyPlatform   string             `yaml:"apply_platform"`
	DeployPlatform  string             `yaml:"deploy_platform"`
	Platform        string             `yaml:"platform"`
	DNSPlatform     string             `yaml:"dns_platform"`
	AutoCreate      bool               `yaml:"auto_create"`
	CertOnly        bool               `yaml:"cert_only"`
	Renew           bool               `yaml:"renew"`
	Domain          string             `yaml:"domain"`
	Product         string             `yaml:"product"`
	Email           string             `yaml:"email"`
	KeyType         certcrypto.KeyType `yaml:"key_type"`
	DNSCredentials  ICredentials       `yaml:"dnsCredentials"`
	CertCredentials ICredentials       `yaml:"certCredentials"`
}

// WithDefaults 分别解析申请端和部署端。显式指定的能力平台优先于兼容参数。
func (c Config) WithDefaults() Config {
	c.Platform = cmp.Or(c.Platform, "aliyun")
	c.DNSPlatform = cmp.Or(c.DNSPlatform, c.ApplyPlatform, c.Platform)
	c.ApplyPlatform = c.DNSPlatform
	c.DeployPlatform = cmp.Or(c.DeployPlatform, c.Platform)
	return c
}

// ParseKeyType 解析站点证书密钥类型，空值保留 lego 的默认配置。
func ParseKeyType(raw string) (certcrypto.KeyType, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "":
		return "", nil
	case "P-256", "P256", "EC256":
		return certcrypto.EC256, nil
	case "P-384", "P384", "EC384":
		return certcrypto.EC384, nil
	case "RSA-2048", "RSA2048", "2048":
		return certcrypto.RSA2048, nil
	case "RSA-3072", "RSA3072", "3072":
		return certcrypto.RSA3072, nil
	case "RSA-4096", "RSA4096", "4096":
		return certcrypto.RSA4096, nil
	default:
		return "", fmt.Errorf("unsupported certificate key type %q (choose P-256, P-384, RSA-2048, RSA-3072 or RSA-4096)", raw)
	}
}

// ParseExtra 将命令行中的附加参数分解为键值对，值中可以包含等号。
func ParseExtra(raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	options := make(map[string]string)
	for index, pair := range strings.Split(raw, ",") {
		key, value, found := strings.Cut(pair, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !found || key == "" || value == "" {
			return nil, fmt.Errorf("item %d must be a non-empty key=value pair", index+1)
		}
		if _, exists := options[key]; exists {
			return nil, fmt.Errorf("duplicate key %q", key)
		}
		options[key] = value
	}
	return options, nil
}
