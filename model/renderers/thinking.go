package renderers

import (
	"slices"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/types/model"
)

// ThinkingForRenderer returns the controls of the selected renderer variant.
// Unknown or invalid descriptors are omitted.
func ThinkingForRenderer(name string) *model.Thinking {
	if name == "harmony" {
		return &model.Thinking{
			Values:  []any{"low", "medium", "high"},
			Default: "medium",
		}
	}
	r := rendererForName(name)
	if r == nil {
		return nil
	}
	thinking := r.Thinking()
	if !thinking.Valid() {
		return nil
	}
	return thinking.Clone()
}

// ResolveThinking preserves supported explicit values. Omission or an unsupported
// name uses the default. Explicit off uses the lowest advertised level when the
// model cannot disable thinking, and an unsupported "max" uses the highest named
// level when the model has no plain on. Unknown metadata preserves legacy handling.
func ResolveThinking(requestedThink *api.ThinkValue, thinking *model.Thinking) *api.ThinkValue {
	if !thinking.Valid() {
		return requestedThink
	}
	if requestedThink != nil {
		switch value := requestedThink.Value.(type) {
		case bool:
			if !value && !thinking.Supports(false) {
				return &api.ThinkValue{Value: thinking.Values[0]}
			}
			return requestedThink
		case string:
			if thinking.Supports(value) {
				return requestedThink
			}
			if value == "max" && !thinking.Supports(true) {
				for _, level := range slices.Backward(thinking.Values) {
					if _, named := level.(string); named {
						return &api.ThinkValue{Value: level}
					}
				}
			}
		}
	}
	return &api.ThinkValue{Value: thinking.Default}
}
