package main

import (
	"context"
	"fmt"
	"os"

	"github.com/tiyee/AutoCert"
)

func main() {
	if !AutoCert.InitCLI() || !AutoCert.ValidApplyCfg() {
		return
	}
	cfg := AutoCert.Cfg
	lst, err := AutoCert.Apply(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] %v\n", cfg.Domain, err)
		return
	}
	fmt.Println(lst)
}
