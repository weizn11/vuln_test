package lib

import "time"

type Result struct {
	Ordinal  string
	ID       string
	Title    string
	Passed   bool
	Evidence string
	ErrText  string
	Duration time.Duration
}

func Pass(entry TruthEntry, evidence string) Result {
	return Result{
		Ordinal:  entry.Ordinal,
		ID:       entry.ID,
		Title:    entry.Title,
		Passed:   true,
		Evidence: evidence,
	}
}

func Fail(entry TruthEntry, err error) Result {
	return Result{
		Ordinal:  entry.Ordinal,
		ID:       entry.ID,
		Title:    entry.Title,
		Passed:   false,
		Evidence: "",
		ErrText:  err.Error(),
	}
}
