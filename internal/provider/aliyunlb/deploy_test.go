package aliyunlb

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

// 使用真实 SDK 的签名和序列化，所有请求由内存中的传输层接收。
type apiStep struct {
	action   string
	params   map[string]string
	response string
}

type script struct {
	t     *testing.T
	steps []apiStep
}

func (s *script) Call(r *http.Request, _ *http.Transport) (*http.Response, error) {
	s.t.Helper()
	header := make(http.Header)
	for key, values := range r.Header {
		header[http.CanonicalHeaderKey(key)] = values
	}
	r.Header = header
	if r.Body == nil {
		r.Body = http.NoBody
	}
	if err := r.ParseForm(); err != nil {
		s.t.Fatal(err)
	}
	action := r.Header.Get("X-Acs-Action")
	if action == "" {
		action = r.Form.Get("Action")
	}
	if len(s.steps) == 0 || action != s.steps[0].action {
		s.t.Fatalf("unexpected API call %s", action)
	}
	step := s.steps[0]
	s.steps = s.steps[1:]
	for key, want := range step.params {
		if r.Form.Get(key) != want {
			s.t.Errorf("%s: incorrect %s", action, key)
		}
	}
	if r.Header.Get("X-Acs-Security-Token") != "test-token" && r.Form.Get("SecurityToken") != "test-token" {
		s.t.Errorf("%s missing STS token", action)
	}
	code := http.StatusOK
	if strings.Contains(step.response, `"Code":"Forbidden"`) {
		code = http.StatusForbidden
	}
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(step.response)), Request: r}, nil
}

func scripted(t *testing.T, steps ...apiStep) *script {
	s := &script{t: t, steps: steps}
	t.Cleanup(func() {
		if len(s.steps) != 0 {
			t.Errorf("missing call %s", s.steps[0].action)
		}
	})
	return s
}

func options() provider.Options {
	return provider.Options{
		ICredentials: config.ICredentials{AccessKeyId: "test-id", AccessKeySecret: "test-secret", SecurityToken: "test-token"},
		Region:       "cn-shanghai",
	}
}

func TestCLBSearchAndDeploy(t *testing.T) {
	cfg := options()
	cfg.Extra = map[string]string{"load-balancer-id": "lb-test", "listener-port": "8443"}
	d, err := newCLB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c := d.(*clbDeployer)
	target := map[string]string{"RegionId": "cn-shanghai", "LoadBalancerId": "lb-test", "ListenerPort": "8443"}
	c.client.HttpClient = scripted(t,
		apiStep{"DescribeLoadBalancerHTTPSListenerAttribute", target, `{"ListenerPort":8443,"ServerCertificateId":"bound","DomainExtensions":{"DomainExtension":[{"ServerCertificateId":"sni"}]}}`},
		apiStep{"DescribeServerCertificates", map[string]string{"ServerCertificateId": "bound"}, `{"ServerCertificates":{"ServerCertificate":[{"ServerCertificateId":"sni"},{"ServerCertificateId":"bound","ExpireTime":"2030-01-01T00:00:00Z","CommonName":"other.invalid","SubjectAlternativeNames":{"SubjectAlternativeName":["*.example.com"]}}]}}`},
		apiStep{"UploadServerCertificate", map[string]string{"RegionId": "cn-shanghai", "ServerCertificate": "test-chain", "PrivateKey": "test-key"}, `{"ServerCertificateId":"new"}`},
		apiStep{"SetLoadBalancerHTTPSListenerAttribute", map[string]string{"LoadBalancerId": "lb-test", "ListenerPort": "8443", "ServerCertificateId": "new", "RegionId": "cn-shanghai"}, `{"RequestId":"ok"}`},
	)
	got, err := c.Search(t.Context(), "www.example.com")
	if err != nil || len(got) != 1 || got[0].CertId != "bound" || got[0].LastTime != 1893456000 {
		t.Fatalf("search = %v, %v", got, err)
	}
	result, err := c.Deploy(t.Context(), "www.example.com", &provider.Certificate{Certificate: "test-chain", PrivateKey: "test-key"})
	if result != provider.Deployed || err != nil {
		t.Fatalf("deploy = %q, %v", result, err)
	}
}

func TestALBSearchAndDeploy(t *testing.T) {
	cfg := options()
	cfg.Extra = map[string]string{"listener-id": "lsn-test", "cas-region": "ap-southeast-1"}
	d, err := newALB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a := d.(*albDeployer)
	s := scripted(t,
		apiStep{"GetListenerAttribute", map[string]string{"ListenerId": "lsn-test"}, `{"ListenerId":"lsn-test","ListenerProtocol":"QUIC","ListenerStatus":"Running","Certificates":[{"CertificateId":"123-ap-southeast-1"}],"CaCertificates":[{"CertificateId":"ca-only"}]}`},
		apiStep{"GetCertificateDetail", map[string]string{"CertificateId": "123"}, `{"CertIdentifier":"123-ap-southeast-1","SubjectAlternativeNames":["*.example.com"],"NotAfter":1893456000000}`},
		apiStep{"UploadUserCertificate", map[string]string{"Cert": "test-chain", "Key": "test-key"}, `{"CertId":456}`},
		apiStep{"UpdateListenerAttribute", map[string]string{"ListenerId": "lsn-test", "Certificates.1.CertificateId": "456-ap-southeast-1", "CaEnabled": ""}, `{"JobId":"binding-job"}`},
	)
	a.client.HttpClient, a.cas.HttpClient = s, s
	got, err := a.Search(t.Context(), "*.example.com")
	if err != nil || len(got) != 1 || got[0].LastTime != time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC).Unix() {
		t.Fatalf("search = %v, %v", got, err)
	}
	result, err := a.Deploy(t.Context(), "*.example.com", &provider.Certificate{Certificate: "test-chain", PrivateKey: "test-key"})
	if result != provider.Submitted || err != nil {
		t.Fatalf("deploy = %q, %v", result, err)
	}
}

func TestALBFailures(t *testing.T) {
	cfg := options()
	cfg.Extra = map[string]string{"listener-id": "lsn-test"}
	d, err := newALB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a := d.(*albDeployer)
	for _, body := range []string{
		`{"ListenerId":"lsn-test","ListenerProtocol":"HTTP","ListenerStatus":"Running"}`,
		`{"ListenerId":"lsn-test","ListenerProtocol":"HTTPS","ListenerStatus":"Configuring"}`,
		`{"ListenerId":"lsn-test","ListenerProtocol":"HTTPS","ListenerStatus":"Running","Certificates":[{},{}]}`,
	} {
		a.client.HttpClient = scripted(t, apiStep{"GetListenerAttribute", nil, body})
		if err := a.Preflight(t.Context(), "a.example.com"); err == nil {
			t.Error("invalid target accepted")
		}
	}
	cert := &provider.Certificate{Certificate: "test-chain", PrivateKey: "test-key"}
	for _, tc := range []struct {
		name  string
		steps []apiStep
		want  string
	}{
		{"no upload ID", []apiStep{{"UploadUserCertificate", nil, `{}`}}, "no certificate ID"},
		{"upload error", []apiStep{{"UploadUserCertificate", nil, `{"Code":"Forbidden","Message":"test-key"}`}}, "Forbidden"},
		{"binding error", []apiStep{{"UploadUserCertificate", nil, `{"CertId":42}`}, {"UpdateListenerAttribute", nil, `{"Code":"Forbidden","Message":"test-key"}`}}, "42-cn-hangzhou"},
		{"missing job", []apiStep{{"UploadUserCertificate", nil, `{"CertId":42}`}, {"UpdateListenerAttribute", nil, `{}`}}, "no binding job"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := scripted(t, tc.steps...)
			a.client.HttpClient, a.cas.HttpClient = s, s
			result, err := a.Deploy(t.Context(), "a.example.com", cert)
			if result != "" || err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), cert.PrivateKey) {
				t.Fatalf("unexpected result %q or unsafe error: %v", result, err)
			}
		})
	}
}

func TestInvalidListenerTargets(t *testing.T) {
	for _, tc := range []struct {
		kind   targetConfig
		region string
		extra  map[string]string
	}{
		{"clb", "", map[string]string{"load-balancer-id": "lb-test", "listener-port": "443"}},
		{"clb", "cn-shanghai", map[string]string{"listener-port": "443"}},
		{"clb", "cn-shanghai", map[string]string{"load-balancer-id": "lb-test"}},
		{"clb", "cn-shanghai", map[string]string{"load-balancer-id": "lb-test", "listener-port": "65536"}},
		{"clb", "cn-shanghai", map[string]string{"load-balancer-id": "lb-test", "listener-port": "https"}},
		{"clb", "cn-shanghai", map[string]string{"load-balancer-id": "lb-test", "listener-port": "0"}},
		{"clb", "cn-shanghai", map[string]string{"load-balancer-id": "lb-test", "listener-port": "443", "listener-id": "wrong-product"}},
		{"alb", "cn-shanghai", map[string]string{"listener-id": "lsn-test", "cas-regoin": "ap-southeast-1"}},
		{"alb", "cn-shanghai", map[string]string{}},
		{"alb", "cn-shanghai", map[string]string{"listener-id": "lsn-test", "cas-region": "cn-shanghai"}},
	} {
		cfg := options()
		cfg.Region, cfg.Extra = tc.region, tc.extra
		if err := tc.kind.Configure(&cfg); err == nil {
			t.Errorf("invalid %s listener accepted", tc.kind)
		}
	}
}

func TestCLBBindingFailure(t *testing.T) {
	cfg := options()
	cfg.Extra = map[string]string{"load-balancer-id": "lb-test", "listener-port": "443"}
	d, err := newCLB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c := d.(*clbDeployer)
	c.client.HttpClient = scripted(t,
		apiStep{"UploadServerCertificate", nil, `{"ServerCertificateId":"uploaded"}`},
		apiStep{"SetLoadBalancerHTTPSListenerAttribute", nil, `{"Code":"Forbidden","Message":"test-key"}`},
	)
	result, err := c.Deploy(t.Context(), "example.com", &provider.Certificate{Certificate: "test-chain", PrivateKey: "test-key"})
	if result != "" || err == nil || !strings.Contains(err.Error(), "uploaded") || !strings.Contains(err.Error(), "Forbidden") || strings.Contains(err.Error(), "test-key") {
		t.Fatal("binding failure did not report the uploaded ID and redacted error")
	}
}
