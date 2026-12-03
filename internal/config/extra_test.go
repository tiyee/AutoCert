package config

import (
	"maps"
	"testing"
)

func TestParseExtra(t *testing.T) {
	got, err := ParseExtra(" load-balancer-id = lb-test , listener-port=443,other=a=b ")
	want := map[string]string{"load-balancer-id": "lb-test", "listener-port": "443", "other": "a=b"}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("ParseExtra() = %v, %v", got, err)
	}
	if got, err := ParseExtra(" "); err != nil || len(got) != 0 {
		t.Fatal("empty --extra should be optional")
	}
	for _, raw := range []string{"listener-id", "=abc", "listener-id= ", "a=1,a=2", "a=1,", "a=1,,b=2"} {
		if got, err := ParseExtra(raw); err == nil || got != nil {
			t.Errorf("invalid or partial --extra accepted for %q", raw)
		}
	}
}
