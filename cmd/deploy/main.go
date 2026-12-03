package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tiyee/AutoCert"
)

func main() {
	if !AutoCert.InitCLI() || !AutoCert.ValidDeployCfg() {
		return
	}
	cfg := AutoCert.Cfg
	lst, err := AutoCert.Search(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] %v\n", cfg.Domain, err)
		return
	}
	for _, l := range lst {
		fmt.Println(l.CertId, l.CertName, l.Fingerprint, l.Renewable())
	}
}
