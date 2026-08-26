package lib

import (
	"fmt"
	"io"
)

func PrintResult(w io.Writer, result Result) {
	status := "FAIL"
	message := result.ErrText
	if result.Passed {
		status = "PASS"
		message = result.Evidence
	}
	fmt.Fprintf(w, "%s %s %s :: %s\n", result.ID, status, result.Title, message)
}

func PrintSummary(w io.Writer, results []Result) {
	passed := 0
	for _, item := range results {
		if item.Passed {
			passed++
		}
	}
	fmt.Fprintf(w, "SUMMARY %d/%d passed\n", passed, len(results))
}
