package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wayne/vuln_test/oracle/lib"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: runone <01-10>")
		os.Exit(2)
	}
	result, err := lib.RunOne(context.Background(), os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lib.PrintResult(os.Stdout, result)
	if !result.Passed {
		os.Exit(1)
	}
}
