package tencent

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	dnspod "github.com/go-acme/tencentclouddnspod/v20210323"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	sdkerrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"

	"github.com/tiyee/AutoCert/internal/applicant"
	"github.com/tiyee/AutoCert/internal/provider"
)

func Definition() provider.Provider {
	return provider.Provider{
		Name:           "tencent",
		ApplyConfiger:  provider.AccessKeyConfiger{},
		NewApplier:     newApplier,
		DeployConfiger: provider.AccessKeyConfiger{},
		NewDeployer:    newDeployer,
	}
}

type dnsStore struct{ client *dnspod.Client }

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
	req := dnspod.NewCreateRecordRequest()
	req.Domain = new(zone)
	req.SubDomain = new(rr)
	req.RecordType = new("TXT")
	req.RecordLine = new("默认")
	req.Value = new(value)
	req.TTL = new(uint64(600))
	rsp, err := dnspod.CreateRecordWithContext(ctx, s.client, req)
	if err != nil {
		return applicant.Record{}, tencentDNSError("create", err)
	}
	if rsp == nil || rsp.Response == nil || rsp.Response.RecordId == nil || *rsp.Response.RecordId == 0 {
		return applicant.Record{}, fmt.Errorf("Tencent DNS did not return a record ID")
	}
	return applicant.Record{Zone: zone, ID: strconv.FormatUint(*rsp.Response.RecordId, 10)}, nil
}

func (s *dnsStore) DeleteTXT(ctx context.Context, record applicant.Record) error {
	id, err := strconv.ParseUint(record.ID, 10, 64)
	if err != nil {
		return err
	}
	req := dnspod.NewDeleteRecordRequest()
	req.Domain = new(record.Zone)
	req.RecordId = new(id)
	rsp, err := dnspod.DeleteRecordWithContext(ctx, s.client, req)
	if sdkErr, ok := errors.AsType[*sdkerrors.TencentCloudSDKError](err); ok && sdkErr.Code == "ResourceNotFound.NoDataOfRecord" {
		return nil
	}
	if err == nil && (rsp == nil || rsp.Response == nil) {
		return fmt.Errorf("Tencent DNS delete returned an empty response")
	}
	return tencentDNSError("delete", err)
}

func tencentDNSError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if sdkErr, ok := errors.AsType[*sdkerrors.TencentCloudSDKError](err); ok {
		return fmt.Errorf("Tencent DNS %s failed (%s)", operation, sdkErr.Code)
	}
	return fmt.Errorf("Tencent DNS %s failed (%T)", operation, err)
}

func newDNSClient(cfg provider.ApplyConfig) (*dnspod.Client, error) {
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "dnspod.tencentcloudapi.com"
	cpf.HttpProfile.ReqTimeout = 100
	return dnspod.NewClient(common.NewTokenCredential(cfg.AccessKeyId, cfg.AccessKeySecret, cfg.SecurityToken), "ap-beijing", cpf)
}
