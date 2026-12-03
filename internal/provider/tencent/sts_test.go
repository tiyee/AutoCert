package tencent

import (
	"testing"

	ssl "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"

	"github.com/tiyee/AutoCert/internal/config"
	"github.com/tiyee/AutoCert/internal/provider"
)

func TestSTSClientCredentials(t *testing.T) {
	for _, token := range []string{"", "fake-session-token"} {
		credentials := config.ICredentials{AccessKeyId: "fake-id", AccessKeySecret: "fake-secret", SecurityToken: token}
		dns, err := newDNSClient(provider.ApplyConfig{ICredentials: credentials})
		if err != nil {
			t.Fatal(err)
		}
		d, err := newDeployer(provider.DeployConfig{ICredentials: credentials})
		if err != nil {
			t.Fatal(err)
		}
		sslClient := d.(*Tencent).client.(*ssl.Client)
		if dns.GetCredential().GetToken() != token || sslClient.GetCredential().GetToken() != token {
			t.Fatal("STS token was not propagated")
		}
	}
}
