package config

import "cmp"

type ICredentials struct {
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
}
type Config struct {
	DNSSiteID       string       `yaml:"dns_site_id"`
	DeploySiteID    string       `yaml:"deploy_site_id"`
	DNSRegion       string       `yaml:"dns_region"`
	DeployRegion    string       `yaml:"deploy_region"`
	ApplyPlatform   string       `yaml:"apply_platform"`
	DeployPlatform  string       `yaml:"deploy_platform"`
	Platform        string       `yaml:"platform"`
	DNSPlatform     string       `yaml:"dns_platform"`
	CertOnly        bool         `yaml:"cert_only"`
	Renew           bool         `yaml:"renew"`
	Domain          string       `yaml:"domain"`
	Product         string       `yaml:"product"`
	Email           string       `yaml:"email"`
	DNSCredentials  ICredentials `yaml:"dnsCredentials"`
	CertCredentials ICredentials `yaml:"certCredentials"`
}

// WithDefaults 分别解析申请端和部署端。显式指定的能力平台优先于兼容参数。
func (c Config) WithDefaults() Config {
	c.Platform = cmp.Or(c.Platform, "aliyun")
	c.DNSPlatform = cmp.Or(c.DNSPlatform, c.ApplyPlatform, c.Platform)
	c.ApplyPlatform = c.DNSPlatform
	c.DeployPlatform = cmp.Or(c.DeployPlatform, c.Platform)
	return c
}
