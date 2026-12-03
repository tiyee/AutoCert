package config

import (
	"cmp"
	"fmt"
	"strings"
)

type ICredentials struct {
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
}

type Config struct {
	Extra           map[string]string `yaml:"extra"`
	DNSSiteID       string            `yaml:"dns_site_id"`
	DeploySiteID    string            `yaml:"deploy_site_id"`
	DNSRegion       string            `yaml:"dns_region"`
	DeployRegion    string            `yaml:"deploy_region"`
	ApplyPlatform   string            `yaml:"apply_platform"`
	DeployPlatform  string            `yaml:"deploy_platform"`
	Platform        string            `yaml:"platform"`
	DNSPlatform     string            `yaml:"dns_platform"`
	AutoCreate      bool              `yaml:"auto_create"`
	CertOnly        bool              `yaml:"cert_only"`
	Renew           bool              `yaml:"renew"`
	Domain          string            `yaml:"domain"`
	Product         string            `yaml:"product"`
	Email           string            `yaml:"email"`
	DNSCredentials  ICredentials      `yaml:"dnsCredentials"`
	CertCredentials ICredentials      `yaml:"certCredentials"`
}

// WithDefaults 分别解析申请端和部署端。显式指定的能力平台优先于兼容参数。
func (c Config) WithDefaults() Config {
	c.Platform = cmp.Or(c.Platform, "aliyun")
	c.DNSPlatform = cmp.Or(c.DNSPlatform, c.ApplyPlatform, c.Platform)
	c.ApplyPlatform = c.DNSPlatform
	c.DeployPlatform = cmp.Or(c.DeployPlatform, c.Platform)
	return c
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
