package builtin

import (
	"github.com/tiyee/AutoCert/internal/provider"
	"github.com/tiyee/AutoCert/internal/provider/aliyun"
	"github.com/tiyee/AutoCert/internal/provider/aliyunlb"
	"github.com/tiyee/AutoCert/internal/provider/esa"
	"github.com/tiyee/AutoCert/internal/provider/tencent"
	"github.com/tiyee/AutoCert/internal/provider/teo"
)

func NewRegistry() *provider.Registry {
	r, err := provider.NewRegistry(aliyun.Definition(), tencent.Definition(), esa.Definition(), teo.Definition(),
		aliyunlb.CLB("clb"), aliyunlb.CLB("slb"), aliyunlb.ALB())
	if err != nil {
		panic(err)
	}
	return r
}
