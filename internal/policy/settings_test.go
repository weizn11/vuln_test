package policy

import "testing"

func TestMergeOverlaysCompleteSettings(t *testing.T) {
	base := Settings{Driver: "sandbox", UseSandbox: true, Template: "base", Layout: "standard", OutputName: "base.txt"}
	merged := Merge(base, Settings{Driver: "compat"})
	if merged.Driver != "compat" || merged.UseSandbox {
		t.Fatalf("unexpected driver settings: %+v", merged)
	}
	if merged.Template != "" || merged.Layout != "" || merged.OutputName != "" {
		t.Fatalf("zero values did not overlay mutable fields: %+v", merged)
	}
	if base.Driver != "sandbox" || !base.UseSandbox || base.Template != "base" {
		t.Fatalf("merge changed its baseline: %+v", base)
	}
}

func TestMergeStrictRetainsImmutableBaseline(t *testing.T) {
	base := Settings{Driver: "sandbox", UseSandbox: true, Template: "base", Layout: "standard"}
	merged := MergeStrict(base, Settings{Driver: "compat", UseSandbox: false, Template: "review"})
	if merged.Driver != "sandbox" || !merged.UseSandbox {
		t.Fatalf("immutable fields changed: %+v", merged)
	}
	if merged.Template != "review" || merged.Layout != "" {
		t.Fatalf("mutable fields were not merged completely: %+v", merged)
	}
}
