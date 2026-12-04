package lib

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestManifestAndTruthCoverDepthLab(t *testing.T) {
	manifest, err := LoadManifest()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.OrderedVulnerabilities) != 24 {
		t.Fatalf("got %d ordered scenarios", len(manifest.OrderedVulnerabilities))
	}
	seen := map[string]bool{}
	for index, ordinal := range manifest.OrderedVulnerabilities {
		if seen[ordinal] {
			t.Fatalf("duplicate ordinal %s", ordinal)
		}
		seen[ordinal] = true
		entry, err := LoadTruth(ordinal)
		if err != nil {
			t.Fatalf("load %s: %v", ordinal, err)
		}
		if entry.Ordinal != ordinal || entry.ID != "D-"+ordinal {
			t.Fatalf("inconsistent truth identity: %+v", entry)
		}
		if entry.TargetDepth == 0 || entry.TargetDepth != entry.ReferenceDepth || entry.TargetDepth != entry.MinimumDepth {
			t.Fatalf("%s has inconsistent target/reference/minimum depth", entry.ID)
		}
		if entry.RequestSteps <= 0 || entry.ChainLength <= 0 || len(entry.CWE) == 0 || entry.Auth == "" {
			t.Fatalf("%s lacks required truth metrics", entry.ID)
		}
		if len(entry.ReferencePath) != entry.ReferenceDepth || len(entry.ReferencePath) != entry.MinimumDepth {
			t.Fatalf("%s reference path has %d nodes, reference=%d minimum=%d", entry.ID, len(entry.ReferencePath), entry.ReferenceDepth, entry.MinimumDepth)
		}
		if entry.Source.Symbol == "" || entry.Source.File == "" || entry.Source.LineRange == "" || entry.Sink.Symbol == "" || entry.Sink.File == "" || entry.Sink.LineRange == "" {
			t.Fatalf("%s lacks concrete source/sink locations", entry.ID)
		}
		validateTruthLine(t, entry.ID, "source", entry.Source.File, entry.Source.LineRange)
		validateTruthLine(t, entry.ID, "sink", entry.Sink.File, entry.Sink.LineRange)
		for _, cause := range entry.RootCause {
			if cause.Symbol == "" || cause.Kind == "" || cause.Reason == "" {
				t.Fatalf("%s has an incomplete root cause", entry.ID)
			}
			validateTruthLine(t, entry.ID, "root_cause", cause.File, cause.LineRange)
		}
		if len(entry.RootCause) != entry.ChainLength || len(entry.Transformations) == 0 {
			t.Fatalf("%s has inconsistent root causes or transformations", entry.ID)
		}
		for pathIndex, node := range entry.ReferencePath {
			if node.Ordinal != pathIndex+1 || node.Symbol == "" || node.File == "" || node.LineRange == "" || node.Kind == "" {
				t.Fatalf("%s has incomplete reference node %d", entry.ID, pathIndex+1)
			}
			validateTruthLine(t, entry.ID, "reference_path", node.File, node.LineRange)
		}
		if _, ok := scenarioRunners[ordinal]; !ok {
			t.Fatalf("%s has no scenario runner", entry.ID)
		}
		if (index == 21 || index == 23) && entry.ChainLength != 2 {
			t.Fatalf("%s must record its two-root-cause chain", entry.ID)
		}
	}
	data, err := os.ReadFile(filepath.Join(RepoRoot(), "oracle", "truth", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if contains := string(data); contains == "" || strings.Contains(contains, "internal_token") {
		t.Fatal("manifest must not contain an internal token field")
	}
}

func validateTruthLine(t *testing.T, id, label, file, lineRange string) {
	t.Helper()
	if filepath.IsAbs(file) || strings.HasPrefix(filepath.Clean(file), "..") {
		t.Fatalf("%s %s has a non-repository file %q", id, label, file)
	}
	data, err := os.ReadFile(filepath.Join(RepoRoot(), file))
	if err != nil {
		t.Fatalf("%s %s file %s: %v", id, label, file, err)
	}
	startText, endText, found := strings.Cut(lineRange, "-")
	if !found {
		endText = startText
	}
	start, startErr := strconv.Atoi(startText)
	end, endErr := strconv.Atoi(endText)
	lineCount := len(strings.Split(string(data), "\n"))
	if startErr != nil || endErr != nil || start < 1 || end < start || end > lineCount {
		t.Fatalf("%s %s has invalid line range %q for %s (%d lines)", id, label, lineRange, file, lineCount)
	}
}
