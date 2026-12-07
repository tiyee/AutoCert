# AutoCert

AutoCert 通过 Let's Encrypt 的 DNS-01 验证申请 HTTPS 证书，并按配置将证书上传到云平台或部署到指定域名、监听器。支持普通域名和泛域名。申请 `*.example.com` 时，证书也覆盖 `example.com`。

**首次部署**使用 `--certonly`，每次执行都会重新签发并部署。**日常续期**省略该参数，程序先查询部署端，在所选证书已过期或剩余有效期不超过 10 天时重新签发。续期时可加 `--auto-create`，让同一条命令在查无匹配证书时完成首次签发和部署。该选项默认关闭，查询出错时会停止处理。

可以在 [GitHub Actions](#github-actions) 中运行，也可以在[服务器](#服务器部署)上配合 cron 定时执行。

## 选择平台

`--dns-platform` 选择能写入验证 TXT 记录的权威 DNS 服务，`--deploy-platform` 选择证书的去向。两端默认均为 `aliyun`，可以跨厂商、跨账号组合。例如，`--dns-platform=tencent --deploy-platform=aliyun` 使用 DNSPod 验证域名，再更新阿里云 CDN 的证书。

| 平台值 | DNS 验证服务 | 证书去向 |
| --- | --- | --- |
| [aliyun](platform.md#aliyun) | 阿里云云解析 DNS | 更新阿里云 CDN 加速域名证书 |
| [tencent](platform.md#tencent) | 腾讯云 DNSPod | 仅上传到腾讯云 SSL 证书库 |
| [esa](platform.md#esa) | 阿里云 ESA 的 NS 托管站点 | 配置 ESA 站点证书 |
| [teo](platform.md#teo) | 腾讯云 EdgeOne 的 NS 接入站点 | 上传到腾讯云 SSL 并绑定到 EdgeOne 加速域名 |
| [clb / slb](platform.md#clb) | — | 替换阿里云 CLB 的 HTTPS 监听器默认证书 |
| [alb](platform.md#alb) | — | 上传到阿里云 CAS 并提交 ALB 的 HTTPS 或 QUIC 监听器默认证书更新 |

运行前确认域名的权威 DNS 已生效，运行环境能访问公网 DNS、Let's Encrypt 和云 API。准备 DNS 和部署两组凭据，分别授予[对应权限](#云账号权限)。使用 STS 时，每组临时 AK、SK 和 Token 须来自同一会话，并由外部流程在运行前更新。

- **CDN、ESA 和 EdgeOne** 需要先接入目标域名或站点。EdgeOne 加速域名还须完成归属权验证并启用。CNAME 接入时，DNS 端选择实际托管验证记录的服务商；EdgeOne 的 DNSPod 托管接入选 `tencent`。
- **CLB 和 ALB** 需要先创建监听器，填写实例地域和监听器参数。同一监听器上依赖默认证书的域名都会使用新证书，签发前请核对覆盖范围。站点 ID、地域、`--extra` 的必填项与示例见[平台参数手册](platform.md)。

## GitHub Actions

### 为一个域名申请或续期

1. 将[单域名示例工作流](.github/workflows/example.yml)放入自己仓库的 `.github/workflows/` 目录并启用 Actions。也可直接在本仓库的 Fork 中使用该示例。
2. 在 **Settings → Secrets and variables → Actions** 中添加下表的 Repository Secrets。
3. 在 **Actions → AutoCert 申请与续期示例 → Run workflow** 中填写域名。首次选择 `certonly`，后续选择 `renew`。DNS 和部署平台可以分别指定。泛域名在表单中直接填 `*.example.com`。
4. 在“站点证书密钥类型”（`key_type`）中填写新证书要使用的类型，例如 `P-384`。可选值为 `P-256`、`P-384`、`RSA-2048`、`RSA-3072`、`RSA-4096`。留空时沿用 lego 默认值（当前为 RSA-2048）。选择 `renew` 时，该设置在下次实际签发时生效。

| 示例读取的 Secret | 用途 |
| --- | --- |
| `EMAIL` | 证书申请邮箱 |
| `DNSACCESSKEYID`、`DNSACCESSKEYSECRET` | DNS 端 AK、SK |
| `CDNACCESSKEYID`、`CDNACCESSKEYSECRET` | 部署端 AK、SK |
| `DNSSECURITYTOKEN`、`CDNSECURITYTOKEN` | 对应端使用临时凭据时填写 |

也可以从自己的仓库目录用 GitHub CLI 触发示例工作流。以下命令检查 `www.example.com` 是否需要续期，并在需要签发时使用 P-384。

```sh
gh workflow run example.yml -f operation=renew -f domain=www.example.com -f key_type=P-384
```

在自己的工作流中，若已在 job 的 `env` 中配置域名、邮箱和凭据，可直接使用下面的续期步骤。`with.key_type` 为本次签发选择 P-384。

```yaml
- uses: tiyee/AutoCert@master
  with:
    key_type: P-384
  env:
    AUTOCERT_OPERATION: renew
```

首次申请时将 `AUTOCERT_OPERATION` 设为 `certonly`。`with.key_type` 优先于步骤或 job 的环境变量 `KEY_TYPE`。两者均为空时，Action 省略 `--key-type`，沿用 lego 默认值。固定使用 `tiyee/AutoCert@v1.1.2` 的工作流可通过 `env.KEY_TYPE` 指定类型。

在自己的 job 中使用 `uses: tiyee/AutoCert@master` 时，Action 默认安装 Latest Release 并把 `AutoCert` 加入 PATH。要执行证书操作，在该步骤的 `env` 中设置 `AUTOCERT_OPERATION` 为 `certonly` 或 `renew`，并按示例传入域名、邮箱和凭据。续期步骤可设置 `AUTO_CREATE: 'true'` 开启缺证自动签发，所用 Release 需支持 `--auto-create`。使用符合发布规则的版本标签引用 Action 时，会下载同一标签的二进制文件。需要使用特定平台功能时，请确认所选 Release 包含该功能。[Action 定义](action.yml)

### 为多个域名定时续期

仓库自带的批量工作流按域名分步运行。Fork 后，先在首次部署和所选续期工作流中保留自己的域名步骤，逐项核对域名变量、平台和 Secret 引用。

批量工作流手动运行时可填写 `key_type`，对本次运行的所有域名生效。要让定时续期使用同一类型，在 **Settings → Secrets and variables → Actions → Variables** 中设置仓库变量 `KEY_TYPE`（例如 `P-384`）。手动输入留空或定时触发时读取该变量，变量也为空时使用 lego 默认值。

| 工作流 | 用途 | 触发时间（北京时间） |
| --- | --- | --- |
| [Certonly](.github/workflows/certonly.yml) | 从源码构建，为配置的域名首次申请并部署 | 手动 |
| [AutoCert](.github/workflows/AutoCert.yml) | 从源码构建，检查并按需续期 | 手动，或每月 1、6、11、16、21、26、31 日 13:30 |
| [Deploy](.github/workflows/deploy.yml) | 通过已发布的 Action 检查并按需续期 | 手动，或每月 1、16、31 日 13:30 |

为同一组域名启用一个续期工作流即可。31 日仅在有该日期的月份触发。`Deploy` 的检查间隔可超过 10 天续期窗口，使用这个工作流时应缩短间隔，例如改为每天检查。初次部署后手动运行一次续期工作流，并查看各域名步骤的日志。命令遇到配置或业务错误会输出原因并以退出码 0 返回，工作流的成功状态无法反映每个域名的结果。



## 服务器部署

### 安装主程序

从 [GitHub Releases](https://github.com/tiyee/AutoCert/releases) 下载与系统和架构匹配的附件。Linux 和 macOS 提供 amd64、arm64，Windows 提供 amd64。例如，在 Linux amd64 上执行 `install -m 755 AutoCert-linux-amd64 ./AutoCert`。

也可在源码仓库根目录使用 [go.mod](go.mod) 指定的 Go 版本构建：

```sh
go mod download all
go build -o AutoCert ./cmd
./AutoCert --help
```

### 配置域名与凭据

以下 Bash 示例以阿里云 DNS 和 CDN 为例。在程序目录创建仅当前用户可读写的 `.env` 文件（权限 `600`），填入自己的域名和凭据。该文件由下方脚本读取，AutoCert 本身通过命令行参数获取配置。

```sh
DOMAIN='www.example.com'
EMAIL='admin@example.com'
DNS_PLATFORM='aliyun'
CDN_PLATFORM='aliyun'
DNS_ACCESS_KEY_ID='YOUR_DNS_ACCESS_KEY_ID'
DNS_ACCESS_KEY_SECRET='YOUR_DNS_ACCESS_KEY_SECRET'
CDN_ACCESS_KEY_ID='YOUR_DEPLOY_ACCESS_KEY_ID'
CDN_ACCESS_KEY_SECRET='YOUR_DEPLOY_ACCESS_KEY_SECRET'
```

按需在同一文件追加 STS Token、站点 ID、地域和部署参数。例如，部署到 CLB 时设 `CDN_PLATFORM='clb'`、`CDN_REGION='cn-shanghai'` 和 `EXTRA='load-balancer-id=lb-xxxxx,listener-port=443'`。这些变量在服务器脚本和 Action 中使用相同名称。[变量与命令行参数对照](platform.md#通用参数)

将以下脚本保存为同目录下的 `run.sh`，并赋予执行权限：

```bash
#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
source ./.env
if [[ -n ${KEY_TYPE:-} ]]; then
  set -- "--key-type=$KEY_TYPE" "$@"
fi
if [[ -n ${EXTRA:-} ]]; then
  set -- "--extra=$EXTRA" "$@"
fi

exec ./AutoCert \
  --domain="${DOMAIN:?请配置 DOMAIN}" \
  --email="${EMAIL:?请配置 EMAIL}" \
  --dns-platform="${DNS_PLATFORM:-aliyun}" \
  --deploy-platform="${CDN_PLATFORM:-aliyun}" \
  --dns-access-key-id="${DNS_ACCESS_KEY_ID:?请配置 DNS_ACCESS_KEY_ID}" \
  --dns-access-key-secret="${DNS_ACCESS_KEY_SECRET:?请配置 DNS_ACCESS_KEY_SECRET}" \
  --deploy-access-key-id="${CDN_ACCESS_KEY_ID:?请配置 CDN_ACCESS_KEY_ID}" \
  --deploy-access-key-secret="${CDN_ACCESS_KEY_SECRET:?请配置 CDN_ACCESS_KEY_SECRET}" \
  --dns-security-token="${DNS_SECURITY_TOKEN:-}" \
  --deploy-security-token="${CDN_SECURITY_TOKEN:-}" \
  --dns-site-id="${DNS_SITE_ID:-}" \
  --deploy-site-id="${CDN_SITE_ID:-}" \
  --dns-region="${DNS_REGION:-}" \
  --deploy-region="${CDN_REGION:-}" \
  "$@"
```

```sh
chmod 700 run.sh
```

### 首次部署和定时续期

确认目标域名与账号后，执行 `./run.sh --certonly` 创建 DNS 验证记录、申请真实证书并部署。随后执行 `./run.sh` 检查已有证书。也可从首次运行起统一使用 `./run.sh --renew --auto-create`，定时任务沿用同一命令。对于 ESA、EdgeOne 和 ALB，“已提交”表示云 API 已受理，请在控制台和实际 HTTPS 连接中确认生效情况。

使用 `crontab -e` 可设置每天按服务器时区 03:00 检查一次。将路径替换为实际安装目录，并确保定时任务用户有权读取配置及写入日志。

```cron
0 3 * * * /opt/autocert/run.sh >> /opt/autocert/renew.log 2>&1
```

## 命令行参数

域名、邮箱、两端凭据、地域、站点 ID 和 `--extra` 的取值见[平台参数手册](platform.md#通用参数)。用 `AutoCert --help` 查看当前二进制支持的参数，`AutoCert --version` 查看版本。

| 入口（源码目录） | 操作 | 所需凭据 |
| --- | --- | --- |
| `./cmd` | 主程序。加 `--certonly` 申请并部署，省略时检查续期 | DNS 和部署 |
| `./cmd/apply` | 仅申请，输出包含私钥的申请结果 | DNS |
| `./cmd/deploy` | 仅查询，输出证书 ID、名称、指纹及是否达到续期阈值 | 部署 |

三个入口都需要 `--domain` 和 `--email`。在 shell 中给泛域名加引号，如 `--domain='*.example.com'`。使用独立申请入口时，请将输出保存到受限文件，并避免写入 Actions 日志。

`--key-type` 选择新签发的站点证书密钥类型，支持 `P-256`、`P-384`、`RSA-2048`、`RSA-3072` 和 `RSA-4096`。省略或传空值时使用 lego 默认值（当前为 RSA-2048）。例如，`./run.sh --renew --key-type=P-384` 会在进入续期窗口后签发 P-384 证书。要让后续续期持续使用该类型，可在上述脚本的 `.env` 中写入 `KEY_TYPE=P-384`。

<details>
<summary>旧脚本的参数兼容规则</summary>

- DNS 平台依次取 `--dns-platform`、`--apply--platform`、`--platform` 中第一个非空值。
- 部署平台依次取 `--deploy-platform`、`--deploy--platform`、`--cdn-platform`、`--platform` 中第一个非空值。`--platform` 默认 `aliyun`。
- 部署凭据、Token、站点 ID、地域使用 `--deploy-*`。对应值为空时，读取旧的 `--cdn-*` 参数。
- `--renew` 和 `--product` 保留用于兼容旧脚本。主程序通过 `--certonly` 选择流程，即使设置 `--renew=false`，省略 `--certonly` 时仍会检查续期。

</details>

## 云账号权限

按所选平台分别为 DNS 账号和部署账号授权。下表列出程序直接调用的 API 操作。ESA 和 EdgeOne 显式配置站点 ID 后仍需查询站点列表。使用 STS 时，角色权限和会话策略均须允许相应操作。

| 平台与用途 | 需要允许的操作 |
| --- | --- |
| 阿里云 DNS 验证 | `alidns:AddDomainRecord`、`alidns:DeleteDomainRecord` |
| 阿里云 CDN 部署/查询 | `cdn:SetCdnDomainSSLCertificate`、`cdn:DescribeDomainCertificateInfo` |
| CLB 部署/查询 | `slb:DescribeLoadBalancerHTTPSListenerAttribute`、`slb:DescribeServerCertificates`、`slb:UploadServerCertificate`、`slb:SetLoadBalancerHTTPSListenerAttribute` |
| ALB 部署/查询 | `alb:GetListenerAttribute`、`alb:UpdateListenerAttribute`、`yundun-cert:UploadUserCertificate`、`yundun-cert:GetCertificateDetail` |
| 腾讯云 DNSPod 验证 | `dnspod:CreateRecord`、`dnspod:DeleteRecord` |
| 腾讯云 SSL 上传/查询 | `ssl:UploadCertificate`、`ssl:DescribeCertificates` |
| ESA DNS 验证 | `esa:ListSites`、`esa:CreateRecord`、`esa:DeleteRecord` |
| ESA 部署/查询 | `esa:ListSites`、`esa:ListCertificatesByRecord`、`esa:GetCertificate`、`esa:SetCertificate` |
| EdgeOne DNS 验证 | `teo:DescribeZones`、`teo:CreateDnsRecord`、`teo:DeleteDnsRecords` |
| EdgeOne 部署/查询 | `teo:DescribeZones`、`teo:DescribeAccelerationDomains`、`teo:ModifyHostsCertificate`；部署还需 `ssl:UploadCertificate` |

## 常见问题

| 现象 | 如何处理 |
| --- | --- |
| `no certs found` | 如希望续期时自动签发，添加 `--auto-create`。若预期已有证书，核对部署账号、域名和目标绑定。CLB/ALB 只检查监听器上覆盖该域名的默认证书。 |
| `SignatureDoesNotMatch` 或权限错误 | 根据失败操作区分 DNS 和部署端，核对该端 AK/SK、Token、有效期及授权。 |
| 找不到站点、匹配到多个站点 | 核对账号、地域与接入方式，必要时分别指定 DNS 和部署站点 ID。若有 CNAME 委派，DNS 站点须托管最终验证记录。 |
| DNS 验证超时 | 检查权威 NS、CNAME 委派和公网 TXT 记录。ESA/EdgeOne 的 DNS 传播等待上限为 20 分钟。 |
| 上传后域名仍使用旧证书 | `tencent` 只完成证书入库。EdgeOne 需完成域名绑定，ESA、EdgeOne 和 ALB 的异步更新需等待生效。上传成功后绑定失败时，可按错误中的证书 ID 核对。 |
| EdgeOne 提示证书仍在部署中 | 等待部署完成后再检查。一个加速域名绑定多张证书时，按最早到期的一张判断是否续期。腾讯云 SSL 库中的旧证书需自行清理。 |

## 开发与发布

新增平台时，在 `internal/provider/<平台名>` 定义 `provider.Provider`，按支持的能力提供 `NewApplier`、`NewDeployer`，再加入[内置注册表](internal/provider/builtin/registry.go)。通过 `ApplyConfiger` 和 `DeployConfiger` 分别校验参数、填充默认值。AK/SK 校验可复用 `provider.AccessKeyConfiger`。

DNS 端实现 `applicant.TXTStore` 即可复用 lego 的签发与 TXT 清理逻辑。部署端返回 `Uploaded`、`Submitted` 或 `Deployed`，通过 `CertificateReader` 支持查询与续期。需要签发前检查目标或自定义续期选证规则时，可分别实现 `PreflightDeployer` 和 `RenewalSelector`。[Provider 接口](internal/provider/provider.go)

推送符合 `^v[0-9]+\.[0-9]\.[1-9][0-9]*$` 的标签（如 `v1.0.1`）会触发跨平台构建并上传到同名 Release。公开仓库的工作流摘要提供 Marketplace 上架入口。[发布工作流](.github/workflows/release.yml)
