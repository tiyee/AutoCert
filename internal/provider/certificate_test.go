package provider

import (
	"testing"
	"time"
)

func TestRenewalBoundary(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for _, tc := range []struct {
		offset int64
		want   bool
	}{{-1, true}, {0, true}, {864000 - 1, true}, {864000, true}, {864001, false}} {
		if got := (CertStat{LastTime: now.Unix() + tc.offset}).renewableAt(now); got != tc.want {
			t.Errorf("offset %d: %v", tc.offset, got)
		}
	}
	latest, ok := LatestCertificate([]CertStat{{LastTime: 10}, {LastTime: 30}, {LastTime: 20}})
	if !ok || latest.LastTime != 30 {
		t.Fatal("selected wrong certificate")
	}
	if _, ok := LatestCertificate(nil); ok {
		t.Fatal("empty list")
	}
}
