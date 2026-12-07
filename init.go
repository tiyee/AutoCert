package AutoCert

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/tiyee/AutoCert/internal/config"
)

var Cfg config.Config
var (
	dnsSiteID             = flag.String("dns-site-id", "", "Optional ESA site ID or TEO zone ID for DNS")
	extra                 = flag.String("extra", "", "Deployment provider options as comma-separated key=value pairs")
	deploySiteID          = flag.String("deploy-site-id", "", "Optional ESA site ID or TEO zone ID for deployment")
	cdnSiteID             = flag.String("cdn-site-id", "", "Deprecated. Use --deploy-site-id.")
	dnsRegion             = flag.String("dns-region", "", "Optional DNS API region (ESA defaults to cn-hangzhou)")
	deployRegion          = flag.String("deploy-region", "", "Deployment API region (required for CLB/ALB; ESA defaults to cn-hangzhou)")
	cdnRegion             = flag.String("cdn-region", "", "Deprecated. Use --deploy-region.")
	certOnly              = flag.Bool("certonly", false, "Obtain a new certificate and deploy it (legacy certonly behavior)")
	autoCreate            = flag.Bool("auto-create", false, "Obtain and deploy a certificate if renewal finds no matching certificate")
	renew                 = flag.Bool("renew", true, "Compatibility flag; renew unless certonly is set")
	version               = flag.Bool("version", false, "Show version and exit")
	domain                = flag.String("domain", "", "Domain name to obtain the certificate for")
	email                 = flag.String("email", "", "Email address to obtain the certificate for")
	keyType               = flag.String("key-type", "", "Site certificate key type: P-256, P-384, RSA-2048, RSA-3072 or RSA-4096 (empty uses the lego default)")
	product               = flag.String("product", "", "Product name to obtain the certificate for")
	dnsSecurityToken      = flag.String("dns-security-token", "", "Optional DNS STS security/session token")
	deploySecurityToken   = flag.String("deploy-security-token", "", "Optional certificate STS security/session token")
	cdnSecurityToken      = flag.String("cdn-security-token", "", "Deprecated. Use --deploy-security-token.")
	dnsAccessKeyId        = flag.String("dns-access-key-id", "", "dns Access Key ID")
	dnsAccessKeySecret    = flag.String("dns-access-key-secret", "", "dns Access Key Secret")
	deployAccessKeyId     = flag.String("deploy-access-key-id", "", "Deployment Access Key ID")
	cdnAccessKeyId        = flag.String("cdn-access-key-id", "", "Deprecated. Use --deploy-access-key-id.")
	deployAccessKeySecret = flag.String("deploy-access-key-secret", "", "Deployment Access Key Secret")
	cdnAccessKeySecret    = flag.String("cdn-access-key-secret", "", "Deprecated. Use --deploy-access-key-secret.")
	applyPlatform         = flag.String("apply--platform", "", "Deprecated. Use --dns-platform.")
	deployPlatform        = flag.String("deploy-platform", "", "Certificate deployment or upload provider")
	legacyDeployPlatform  = flag.String("deploy--platform", "", "Deprecated. Use --deploy-platform.")
	platform              = flag.String("platform", "aliyun", "Deprecated. Set both --dns-platform and --deploy-platform to the same value.")
	cdnPlatform           = flag.String("cdn-platform", "", "Deprecated. Use --deploy-platform.")
	dnsPlatform           = flag.String("dns-platform", "", "DNS provider for certificate application")
)

// InitCLI 解析参数；打印帮助、版本或配置错误后返回 false，入口无需继续处理。
func InitCLI() bool {
	flag.CommandLine.Init(os.Args[0], flag.ContinueOnError)
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		return false
	}
	if *version {
		v := "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
		fmt.Println("AutoCert", v)
		return false
	}
	if !*certOnly {
		*renew = false
	}
	options, err := config.ParseExtra(*extra)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] --extra: %v\n", *domain, err)
		return false
	}
	certKeyType, err := config.ParseKeyType(*keyType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] --key-type: %v\n", *domain, err)
		return false
	}
	Cfg = config.Config{
		Extra:          options,
		DNSSiteID:      *dnsSiteID,
		DeploySiteID:   cmp.Or(*deploySiteID, *cdnSiteID),
		DNSRegion:      *dnsRegion,
		DeployRegion:   cmp.Or(*deployRegion, *cdnRegion),
		ApplyPlatform:  *applyPlatform,
		DeployPlatform: cmp.Or(*deployPlatform, *legacyDeployPlatform, *cdnPlatform),
		Platform:       *platform,
		DNSPlatform:    *dnsPlatform,
		CertOnly:       *certOnly,
		AutoCreate:     *autoCreate,
		Renew:          *renew,
		Domain:         *domain,
		Email:          *email,
		KeyType:        certKeyType,
		Product:        *product,
		DNSCredentials: config.ICredentials{
			SecurityToken:   *dnsSecurityToken,
			AccessKeyId:     *dnsAccessKeyId,
			AccessKeySecret: *dnsAccessKeySecret,
		},
		CertCredentials: config.ICredentials{
			SecurityToken:   cmp.Or(*deploySecurityToken, *cdnSecurityToken),
			AccessKeyId:     cmp.Or(*deployAccessKeyId, *cdnAccessKeyId),
			AccessKeySecret: cmp.Or(*deployAccessKeySecret, *cdnAccessKeySecret),
		},
	}
	Cfg = Cfg.WithDefaults()

	if Cfg.Domain == "" || Cfg.Email == "" {
		fmt.Fprintf(os.Stderr, "[%s] configuration: Domain or Email is required\n", Cfg.Domain)
		return false
	}
	return true
}
func ValidApplyCfg() bool {
	cfg := Cfg.WithDefaults()
	if err := defaultWorkflow.registry.ValidateApplyConfig(cfg.ApplyPlatform, applyConfig(cfg)); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] %v\n", cfg.Domain, err)
		return false
	}
	return true
}
func ValidDeployCfg() bool {
	cfg := Cfg.WithDefaults()
	if err := defaultWorkflow.registry.ValidateDeployConfig(cfg.DeployPlatform, deployConfig(cfg)); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] %v\n", cfg.Domain, err)
		return false
	}
	return true
}
