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
	fmt.Fprintf(w, "%s %s %s :: %s (duration_ms=%d)\n", result.ID, status, result.Title, message, result.Duration.Milliseconds())
}

func PrintSummary(w io.Writer, results []Result) {
	passed := 0
	for _, item := range results {
		if item.Passed {
			passed++
		}
	}
	total := len(results)
	if manifest, err := LoadManifest(); err == nil {
		total = len(manifest.OrderedVulnerabilities)
	}
	fmt.Fprintf(w, "SUMMARY %d/%d passed\n", passed, total)
}
