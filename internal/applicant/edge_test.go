package applicant

import (
	"context"
	"testing"

	"time"
)

type fakeEdgeDNS struct{ created, deleted int }

func (f *fakeEdgeDNS) CreateTXT(context.Context, string, string) (Record, error) {
	f.created++
	return Record{Zone: "zone-own", ID: "record-own"}, nil
}
func (f *fakeEdgeDNS) DeleteTXT(_ context.Context, r Record) error {
	if r.Zone != "zone-own" || r.ID != "record-own" {
		panic("wrong record deleted")
	}
	f.deleted++
	return nil
}
func TestEdgeProviderRetainsRecordHandle(t *testing.T) {
	t.Setenv("LEGO_DISABLE_CNAME_SUPPORT", "true")
	f := &fakeEdgeDNS{}
	a := &Applier{DNS: f, PropagationTimeout: 20 * time.Minute}
	p := a.challenge()
	if err := p.Present(t.Context(), "example.invalid", "token", "authorization"); err != nil {
		t.Fatal(err)
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "token", "authorization"); err != nil {
		t.Fatal(err)
	}
	if err := p.CleanUp(t.Context(), "example.invalid", "token", "authorization"); err != nil {
		t.Fatal(err)
	}
	if f.created != 1 || f.deleted != 1 {
		t.Fatal("edge cleanup not idempotent")
	}
}
