package applicant

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v4/challenge/dns01"
)

type Record struct{ Zone, ID string }
type recordLease struct {
	record Record
	users  int
}

// ownedDNSProvider 仅按创建返回的 ID 清理，不重新查询同名 TXT。
// 创建失败（包括响应丢失）时不猜测记录 ID，宁可保留记录也不误删。
type ownedDNSProvider struct {
	timeout time.Duration
	mu      sync.Mutex
	records map[string]recordLease
	create  func(fqdn, value string) (Record, error)
	remove  func(Record) error
}

func (a *Applier) challenge(ctx context.Context) *ownedDNSProvider {
	return &ownedDNSProvider{
		timeout: a.PropagationTimeout,
		create:  func(fqdn, value string) (Record, error) { return a.DNS.CreateTXT(ctx, fqdn, value) },
		remove: func(r Record) error {
			// 即使申请被取消也要给当前记录一次有时限的清理机会。
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer cancel()
			return a.DNS.DeleteTXT(cleanup, r)
		},
	}
}

func (p *ownedDNSProvider) Timeout() (time.Duration, time.Duration) {
	return p.timeout, 5 * time.Second
}
func leaseKey(domain, keyAuth string) string {
	return strings.ToLower(strings.TrimSuffix(domain, ".")) + "\x00" + keyAuth
}
func (p *ownedDNSProvider) Present(domain, token, keyAuth string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	key := leaseKey(domain, keyAuth)
	if lease, ok := p.records[key]; ok {
		lease.users++
		p.records[key] = lease
		return nil
	}
	info := dns01.GetChallengeInfo(domain, keyAuth)
	record, err := p.create(info.EffectiveFQDN, info.Value)
	if err != nil {
		return err
	}
	if record.ID == "" {
		return fmt.Errorf("DNS API did not return a record ID")
	}
	if p.records == nil {
		p.records = make(map[string]recordLease)
	}
	p.records[key] = recordLease{record: record, users: 1}
	return nil
}
func (p *ownedDNSProvider) CleanUp(domain, token, keyAuth string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	key := leaseKey(domain, keyAuth)
	lease, ok := p.records[key]
	if !ok {
		return nil
	}
	if lease.users > 1 {
		lease.users--
		p.records[key] = lease
		return nil
	}
	if err := p.remove(lease.record); err != nil {
		return err
	}
	delete(p.records, key)
	return nil
}
func RecordLocation(fqdn string) (string, string, error) {
	zone, err := dns01.FindZoneByFqdn(fqdn)
	if err != nil {
		return "", "", err
	}
	if strings.EqualFold(dns01.UnFqdn(fqdn), dns01.UnFqdn(zone)) {
		return dns01.UnFqdn(zone), "@", nil
	}
	rr, err := dns01.ExtractSubDomain(fqdn, zone)
	return dns01.UnFqdn(zone), rr, err
}
