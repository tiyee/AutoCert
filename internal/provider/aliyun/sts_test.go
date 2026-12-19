package aliyun

import (
	"testing"

	cdn "github.com/alibabacloud-go/cdn-20180510/v10/client"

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
		cdnClient := d.(*AliyunCdn).client.(*cdn.Client)
		for _, client := range []interface{ GetSecurityToken() (*string, error) }{dns, cdnClient} {
			got, err := client.GetSecurityToken()
			if err != nil || got == nil || *got != token {
				t.Fatal("STS token was not propagated", err)
			}
		}
	}
}
