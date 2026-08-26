package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wayne/vuln_test/oracle/lib"
)

func main() {
	results, err := lib.RunAll(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	failed := false
	for _, item := range results {
		lib.PrintResult(os.Stdout, item)
		if !item.Passed {
			failed = true
		}
	}
	lib.PrintSummary(os.Stdout, results)
	if failed {
		os.Exit(1)
	}
}
