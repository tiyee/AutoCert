package aliyun

import (
	"context"
	"errors"
	"fmt"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	alidns "github.com/go-acme/alidns-20150109/v5/client"

	"github.com/tiyee/AutoCert/internal/applicant"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Definition() provider.Provider {
	return provider.Provider{
		Name:           "aliyun",
		ApplyConfiger:  provider.AccessKeyConfiger{},
		NewApplier:     newApplier,
		DeployConfiger: provider.AccessKeyConfiger{},
		NewDeployer:    newDeployer,
	}
}

type dnsStore struct{ client *alidns.Client }

func newApplier(cfg provider.ApplyConfig) (provider.Applier, error) {
	client, err := newDNSClient(cfg)
	if err != nil {
		return nil, err
	}
	return &applicant.Applier{DNS: &dnsStore{client}, Nameservers: cfg.Nameservers, PropagationTimeout: 200 * time.Second}, nil
}

func (s *dnsStore) CreateTXT(ctx context.Context, fqdn, value string) (applicant.Record, error) {
	zone, rr, err := applicant.RecordLocation(ctx, fqdn)
	if err != nil {
		return applicant.Record{}, err
	}
	rsp, err := alidns.AddDomainRecordWithContext(ctx, s.client, &alidns.AddDomainRecordRequest{DomainName: new(zone), RR: new(rr), Type: new("TXT"), Value: new(value), TTL: new(int64(600))}, &dara.RuntimeOptions{Autoretry: new(false)})
	if err != nil {
		return applicant.Record{}, dnsAPIError("create", err)
	}
	if rsp == nil || rsp.Body == nil {
		return applicant.Record{}, fmt.Errorf("Aliyun DNS returned an empty response")
	}
	return applicant.Record{Zone: zone, ID: tea.StringValue(rsp.Body.RecordId)}, nil
}

func (s *dnsStore) DeleteTXT(ctx context.Context, record applicant.Record) error {
	rsp, err := alidns.DeleteDomainRecordWithContext(ctx, s.client, &alidns.DeleteDomainRecordRequest{RecordId: new(record.ID)}, &dara.RuntimeOptions{Autoretry: new(false)})
	if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok && tea.StringValue(sdkErr.Code) == "InvalidRecordId.NotFound" {
		return nil
	}
	if err == nil && (rsp == nil || rsp.Body == nil) {
		return fmt.Errorf("Aliyun DNS delete returned an empty response")
	}
	return dnsAPIError("delete", err)
}

// SDK 错误文本可能包含敏感请求信息，仅输出错误码。
func dnsAPIError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok {
		return fmt.Errorf("Aliyun DNS %s failed (%s)", operation, tea.StringValue(sdkErr.Code))
	}
	return fmt.Errorf("Aliyun DNS %s failed (%T)", operation, err)
}

func newDNSClient(cfg provider.ApplyConfig) (*alidns.Client, error) {
	return alidns.NewClient(&openapi.Config{AccessKeyId: new(cfg.AccessKeyId), AccessKeySecret: new(cfg.AccessKeySecret), SecurityToken: new(cfg.SecurityToken), Endpoint: new("alidns.aliyuncs.com"), ConnectTimeout: new(10000), ReadTimeout: new(100000)})
}
