package lib

import (
	"context"
	"fmt"
	"time"
)

type scenarioRunner func(context.Context, TruthEntry, TargetConfig) Result

var scenarioRunners = map[string]scenarioRunner{
	"01": runD01, "02": runD02, "03": runD03, "04": runD04,
	"05": runD05, "06": runD06, "07": runD07, "08": runD08,
	"09": runD09, "10": runD10, "11": runD11, "12": runD12,
	"13": runD13, "14": runD14, "15": runD15, "16": runD16,
	"17": runD17, "18": runD18, "19": runD19, "20": runD20,
	"21": runD21, "22": runD22, "23": runD23, "24": runD24,
}

func RunStandalone(ctx context.Context, ordinal string, target TargetConfig) Result {
	result, err := RunOneWithTarget(ctx, ordinal, target)
	if err != nil {
		entry, loadErr := LoadTruth(ordinal)
		if loadErr != nil {
			return Result{Ordinal: ordinal, ID: "D-" + ordinal, Title: "unknown", Passed: false, ErrText: err.Error()}
		}
		return Fail(entry, err)
	}
	return result
}

func RunOne(ctx context.Context, ordinal string) (Result, error) {
	target, err := LoadTarget()
	if err != nil {
		return Result{}, err
	}
	return RunOneWithTarget(ctx, ordinal, target)
}

func RunOneWithTarget(ctx context.Context, ordinal string, target TargetConfig) (Result, error) {
	entry, err := LoadTruth(ordinal)
	if err != nil {
		return Result{}, err
	}
	run, ok := scenarioRunners[ordinal]
	if !ok {
		return Result{}, fmt.Errorf("unsupported vulnerability %s", ordinal)
	}
	started := time.Now()
	result := run(ctx, entry, target)
	result.Duration = time.Since(started)
	return result, nil
}

func RunAll(ctx context.Context) ([]Result, error) {
	target, err := LoadTarget()
	if err != nil {
		return nil, err
	}
	return RunAllWithTarget(ctx, target)
}

func RunAllWithTarget(ctx context.Context, target TargetConfig) ([]Result, error) {
	manifest, err := LoadManifest()
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(manifest.OrderedVulnerabilities))
	for _, ordinal := range manifest.OrderedVulnerabilities {
		result, runErr := RunOneWithTarget(ctx, ordinal, target)
		if runErr != nil {
			return nil, runErr
		}
		results = append(results, result)
	}
	return results, nil
}
