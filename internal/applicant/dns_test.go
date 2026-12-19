package applicant

import (
	"context"
	"errors"
	"testing"
)

func TestOwnedDNSLifecycle(t *testing.T) {
	t.Setenv("LEGO_DISABLE_CNAME_SUPPORT", "true")
	var created, deleted int
	p := &ownedDNSProvider{create: func(_ context.Context, fqdn, value string) (Record, error) {
		created++
		return Record{Zone: "example.invalid", ID: value}, nil
	}, remove: func(context.Context, Record) error { deleted++; return nil }}
	if err := p.Present(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if err := p.Present(t.Context(), "EXAMPLE.INVALID.", "", "first"); err != nil {
		t.Fatal(err)
	}
	if err := p.Present(t.Context(), "example.invalid", "", "second"); err != nil {
		t.Fatal(err)
	}
	if created != 2 {
		t.Fatalf("created %d", created)
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if deleted != 0 {
		t.Fatal("deleted shared record too soon")
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "", "second"); err != nil {
		t.Fatal(err)
	}
	if len(p.records) != 1 || deleted != 1 {
		t.Fatal("cleanup removed another challenge")
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if deleted != 2 || len(p.records) != 0 {
		t.Fatal("cleanup is not idempotent")
	}
}
func TestOwnedDNSFailure(t *testing.T) {
	t.Setenv("LEGO_DISABLE_CNAME_SUPPORT", "true")
	deleted := 0
	p := &ownedDNSProvider{
		create: func(context.Context, string, string) (Record, error) { return Record{}, errors.New("write failed") },
		remove: func(context.Context, Record) error { deleted++; return nil },
	}
	if p.Present(t.Context(), "example.invalid", "", "first") == nil {
		t.Fatal("expected creation error")
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if deleted != 0 {
		t.Fatal("deleted a record after failed creation")
	}
	p.create = func(context.Context, string, string) (Record, error) { return Record{ID: "own-record"}, nil }
	if err := p.Present(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	p.remove = func(context.Context, Record) error { return errors.New("delete failed") }
	if p.CleanUp(t.Context(), "example.invalid", "", "first") == nil || len(p.records) != 1 {
		t.Fatal("failed deletion lost ownership")
	}
	p.remove = func(context.Context, Record) error { deleted++; return nil }
	if err := p.CleanUp(t.Context(), "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if deleted != 1 || len(p.records) != 0 {
		t.Fatal("retry failed")
	}
}

func TestOwnedDNSCleanupAfterCancellation(t *testing.T) {
	t.Setenv("LEGO_DISABLE_CNAME_SUPPORT", "true")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	deleted := false
	p := &ownedDNSProvider{
		create: func(got context.Context, _, _ string) (Record, error) {
			if got != ctx {
				t.Error("creation lost the challenge context")
			}
			return Record{ID: "own-record"}, nil
		},
		remove: func(cleanup context.Context, record Record) error {
			if _, ok := cleanup.Deadline(); !ok || cleanup.Err() != nil {
				t.Error("cleanup needs a live context with a deadline")
			}
			deleted = record.ID == "own-record"
			return nil
		},
	}
	if err := p.Present(ctx, "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := p.CleanUp(ctx, "example.invalid", "", "first"); err != nil {
		t.Fatal(err)
	}
	if !deleted {
		t.Fatal("did not clean up the owned record")
	}
}

func TestCertificateDomains(t *testing.T) {
	for _, domain := range []string{"example.com", "*.example.com", "*.example.com.cn", "*.sub.example.com"} {
		names := certificateDomains(domain)
		if domain[0] == '*' {
			if len(names) != 2 || names[1] != domain[2:] {
				t.Fatal(names)
			}
		} else if len(names) != 1 {
			t.Fatal(names)
		}
	}
}
