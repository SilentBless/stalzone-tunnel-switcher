// Package launch builds the native launcher arguments from the saved selection.
package launch

import (
	"strings"

	"github.com/SilentBless/stalzone-tunnel-switcher/internal/tunnel"
)

const overridePrefix = "-Droxy_address_override."

func Args(original []string, settings tunnel.Settings) []string {
	var overrides []string
	for _, region := range tunnel.Regions() {
		selection, ok := settings.Override(region)
		if !ok || selection.Region != region {
			continue
		}
		if err := selection.Validate(); err != nil {
			continue
		}
		overrides = append(overrides, overridePrefix+string(region)+"="+selection.Address)
	}
	if len(overrides) == 0 {
		return original
	}
	args := make([]string, 0, len(original)+len(overrides))
replace:
	for _, arg := range original {
		key, _, hasValue := strings.Cut(arg, "=")
		if hasValue && strings.HasPrefix(key, overridePrefix) {
			for _, override := range overrides {
				overrideKey, _, _ := strings.Cut(override, "=")
				if key == overrideKey {
					continue replace
				}
			}
		}
		args = append(args, arg)
	}
	return append(args, overrides...)
}
