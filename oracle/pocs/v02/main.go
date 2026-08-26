package main

import (
	"context"
	"os"

	"github.com/wayne/vuln_test/oracle/lib"
)

func main() {
	target, err := lib.LoadTarget()
	if err != nil {
		panic(err)
	}
	result := lib.RunStandalone(context.Background(), "02", target)
	lib.PrintResult(os.Stdout, result)
	if !result.Passed {
		os.Exit(1)
	}
}
