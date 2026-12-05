// Package policy defines automation settings and their composition rules.
package policy

import "reflect"

// Settings contains the runtime controls used to render an automation artifact.
type Settings struct {
	Driver     string `json:"driver" merge:"immutable"`
	UseSandbox bool   `json:"use_sandbox" merge:"immutable"`
	Template   string `json:"template"`
	Layout     string `json:"layout"`
	OutputName string `json:"output_name"`
}

// Merge overlays every field from override, including its zero values.
func Merge(base, override Settings) Settings {
	return merge(base, override, false)
}

// MergeStrict overlays mutable fields while retaining immutable baseline fields.
func MergeStrict(base, override Settings) Settings {
	return merge(base, override, true)
}

func merge(base, override Settings, strict bool) Settings {
	baseValue := reflect.ValueOf(&base).Elem()
	overrideValue := reflect.ValueOf(override)
	settingsType := reflect.TypeOf(override)
	for index := 0; index < settingsType.NumField(); index++ {
		field := settingsType.Field(index)
		if strict && field.Tag.Get("merge") == "immutable" {
			continue
		}
		baseValue.Field(index).Set(overrideValue.Field(index))
	}
	return base
}
