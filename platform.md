# 平台参数手册

用 `--dns-platform` 选择负责 DNS-01 验证的平台，用 `--deploy-platform` 选择接收证书的平台。两端可以使用不同厂商和账号。未指定平台时，默认使用阿里云云解析 DNS 和阿里云 CDN。

| 平台 | DNS 验证 | 部署目标 |
| --- | --- | --- |
| [aliyun](#aliyun) | 阿里云云解析 DNS | 阿里云 CDN 加速域名 |
| [tencent](#tencent) | 腾讯云 DNSPod | 腾讯云 SSL 证书库，仅上传 |
| [esa](#esa) | 阿里云 ESA 的 NS 托管站点 | ESA 站点证书 |
| [teo](#teo) | 腾讯云 EdgeOne 的 NS 接入站点 | EdgeOne 加速域名 |
| [clb / slb](#clb) | — | CLB 的 HTTPS 监听器默认证书 |
| [alb](#alb) | — | ALB 的 HTTPS 或 QUIC 监听器默认证书 |

## 通用参数

主入口申请和续期时均需配置 DNS 和部署两组凭据。独立申请入口只需 DNS 凭据，独立查询入口只需部署凭据。下表的环境变量由 README 的运行脚本或 GitHub Action 转换为命令行参数。

| 命令行参数 | 脚本 / Action 环境变量 | 要求 |
| --- | --- | --- |
| `--domain` | `DOMAIN` | 必填。命令行中的泛域名需加引号，如 `'*.example.com'` |
| `--email` | `EMAIL` | 必填。申请、续期和查询均需传入 |
| `--key-type` | `KEY_TYPE` | 可选。指定首次申请或续期签发的站点证书密钥类型，如 `P-384`。留空使用 `RSA-2048` |
| `--dns-platform` | `DNS_PLATFORM` | 选择上表支持 DNS 验证的平台 |
| `--dns-access-key-id` / `--dns-access-key-secret` | `DNS_ACCESS_KEY_ID` / `DNS_ACCESS_KEY_SECRET` | DNS 账号的 AK/SK |
| `--dns-security-token` | `DNS_SECURITY_TOKEN` | 使用 DNS 临时凭据时填写配套的 STS Token |
| `--deploy-platform` | `CDN_PLATFORM` | 选择上表中的部署目标 |
| `--deploy-access-key-id` / `--deploy-access-key-secret` | `CDN_ACCESS_KEY_ID` / `CDN_ACCESS_KEY_SECRET` | 部署账号的 AK/SK，查询时也使用这组凭据 |
| `--deploy-security-token` | `CDN_SECURITY_TOKEN` | 使用部署临时凭据时填写配套的 STS Token |
| `--dns-site-id` / `--deploy-site-id` | `DNS_SITE_ID` / `CDN_SITE_ID` | ESA 或 EdgeOne 的站点 ID，两端独立设置 |
| `--dns-region` / `--deploy-region` | `DNS_REGION` / `CDN_REGION` | 取值和必填条件见对应平台 |
| `--extra` | `EXTRA` | 部署专用键值对。一次传入多个键时使用英文逗号，如 `--extra='load-balancer-id=lb-xxxxx,listener-port=443'`。键和值均须非空，键不能重复 |

下面的示例仅列出平台选择和专用参数，运行时需同时传入域名、邮箱和对应凭据。主入口首次申请并部署时加 `--certonly`，日常续期时省略。旧参数的优先级和授权操作见 [README 命令行参数](README.md#命令行参数)和[云账号权限](README.md#云账号权限)。

## aliyun

| 用途 | 平台参数 | 目标和凭据 |
| --- | --- | --- |
| DNS 验证 | `--dns-platform=aliyun` | 使用 DNS 凭据在云解析 DNS 的权威域中创建和清理 TXT 记录 |
| 证书部署 | `--deploy-platform=aliyun` | 使用部署凭据更新 `--domain` 对应的 CDN 加速域名证书 |

两端都只需通用参数。部署前须在 CDN 接入目标域名。例如，`--dns-platform=tencent --deploy-platform=aliyun` 使用 DNSPod 验证，再部署到阿里云 CDN。

## tencent

| 用途 | 平台参数 | 目标和凭据 |
| --- | --- | --- |
| DNS 验证 | `--dns-platform=tencent` | 使用 DNSPod 账号的 SecretId、SecretKey 作为 DNS 凭据 |
| 证书上传 | `--deploy-platform=tencent` | 使用部署账号的 SecretId、SecretKey 上传到腾讯云 SSL 证书库，查询时按域名筛选库中证书 |

使用临时凭据时，将同一会话的 SessionToken 填入对应的 `--dns-security-token` 或 `--deploy-security-token`。两端都只需通用参数。例如，`--dns-platform=tencent --deploy-platform=tencent` 完成 DNSPod 验证和证书入库。若要绑定到 EdgeOne 加速域名，将部署平台设为 `teo`。

## esa

使用 `--dns-platform=esa` 时，验证记录所在站点须由 ESA 以 NS 方式托管。使用 `--deploy-platform=esa` 时，证书部署到匹配的 ESA 站点。CNAME 接入的站点可将 DNS 验证交给其权威 DNS 服务商。

| 参数 | 必填 | 默认值与取值 |
| --- | --- | --- |
| `--dns-site-id` | 可选 | 默认按验证记录所属域名匹配站点。手动指定时填正整数站点 ID |
| `--deploy-site-id` | 可选 | 默认按证书域名匹配站点。手动指定时填部署站点的正整数 ID |
| `--dns-region` | 可选 | DNS API 地域，默认 `cn-hangzhou`，也支持 `ap-southeast-1` |
| `--deploy-region` | 可选 | 部署 API 地域，取值和默认值同 DNS 端，独立设置 |

同名站点无法区分时，填写对应端的站点 ID。使用 DNS CNAME 委派时，DNS 站点 ID 应指向最终承载验证记录的站点。例如，`--dns-platform=aliyun --deploy-platform=esa --deploy-site-id=12345 --deploy-region=ap-southeast-1`。

## teo

使用 `--dns-platform=teo` 时，验证记录须位于 EdgeOne 的 NS 接入站点。使用 `--deploy-platform=teo` 时，程序先向腾讯云 SSL 上传证书，再绑定到 `--domain` 对应的 EdgeOne 加速域名。该加速域名须已接入、完成归属权验证并启用。

| 参数 | 必填 | 默认值与取值 |
| --- | --- | --- |
| `--dns-site-id` | 可选 | 默认按验证记录所属域名匹配站点。手动指定时填 `zone-...` 格式的站点 ID |
| `--deploy-site-id` | 可选 | 默认按证书域名匹配站点。手动指定时填部署站点的 `zone-...` ID |
| `--dns-region` / `--deploy-region` | 可选 | 默认留空。指定时传给对应端的腾讯云 SDK |

例如，`--dns-platform=tencent --deploy-platform=teo --deploy-site-id=zone-xxxxx` 使用 DNSPod 验证，再绑定到指定 EdgeOne 站点内的加速域名。

## clb

阿里云传统型负载均衡使用 `--deploy-platform=clb`，别名 `slb` 接受相同参数。DNS 端另选权威 DNS 服务商。部署会替换指定实例上已有 HTTPS 监听器的**默认服务器证书**。

| 参数 | 必填 | 取值 |
| --- | --- | --- |
| `--deploy-region` | 是 | CLB 实例所在地，如 `cn-shanghai` |
| `--extra` 中的 `load-balancer-id` | 是 | CLB 实例 ID，如 `lb-xxxxx` |
| `--extra` 中的 `listener-port` | 是 | HTTPS 监听器的前端端口，十进制整数 1–65535，须显式填写 |

例如，`--dns-platform=aliyun --deploy-platform=clb --deploy-region=cn-shanghai --extra='load-balancer-id=lb-xxxxx,listener-port=443'`。续期时检查该监听器已绑定且覆盖申请域名的默认证书。

## alb

阿里云应用型负载均衡使用 `--deploy-platform=alb`，DNS 端另选权威 DNS 服务商。部署时将证书上传到阿里云数字证书管理服务（CAS），再提交指定 HTTPS 或 QUIC 监听器的**默认服务器证书**更新。

| 参数 | 必填 | 默认值与取值 |
| --- | --- | --- |
| `--deploy-region` | 是 | ALB 实例所在地，如 `cn-shanghai` |
| `--extra` 中的 `listener-id` | 是 | 已有监听器 ID，如 `lsn-xxxxx` |
| `--extra` 中的 `cas-region` | 可选 | CAS 地域。国内站默认 `cn-hangzhou`，国际站填写 `ap-southeast-1` |

例如，`--dns-platform=aliyun --deploy-platform=alb --deploy-region=cn-shanghai --extra='listener-id=lsn-xxxxx,cas-region=cn-hangzhou'`。续期时使用监听器上绑定的全局证书 ID，从对应 CAS 地域读取有效期。部署结果显示“已提交”表示 ALB 已受理异步更新。
