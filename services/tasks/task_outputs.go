package tasks

import (
	"encoding/json"
	"maps"
	"slices"
)

// selectTaskOutputs restricts a validated document before it leaves a local
// executor and again after server-side validation of untrusted runner data.
// Keep the original JSON values, including numbers larger than 2^53.
func selectTaskOutputs(document *string, names []string) (*string, error) {
	if document == nil || len(names) == 0 {
		return document, nil
	}
	var outputs struct {
		Values  map[string]json.RawMessage `json:"values"`
		Skipped map[string]string          `json:"skipped,omitempty"`
	}
	if err := json.Unmarshal([]byte(*document), &outputs); err != nil {
		return nil, err
	}
	maps.DeleteFunc(outputs.Values, func(key string, _ json.RawMessage) bool {
		return !slices.Contains(names, key)
	})
	maps.DeleteFunc(outputs.Skipped, func(key, _ string) bool {
		return !slices.Contains(names, key)
	})
	if len(outputs.Values) == 0 && len(outputs.Skipped) == 0 {
		return nil, nil
	}
	data, err := json.Marshal(outputs)
	if err != nil {
		return nil, err
	}
	return new(string(data)), nil
}
