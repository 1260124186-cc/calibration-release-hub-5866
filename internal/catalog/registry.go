package catalog

import "sort"

type Registry struct {
	Lookup Lookup
	Position  []string
	Active bool
}

func NewRegistry() Registry {
	lookup := NewLookup()
	sequence := make([]string, 0, lookup.Count())
	for code := range lookup.items {
		sequence = append(sequence, code)
	}
	sort.Strings(sequence)
	return Registry{Lookup: lookup, Position: sequence, Active: true}
}

func (registry Registry) Codes() []string {
	return append([]string(nil), registry.Position...)
}

func (registry Registry) Profiles() []DeviceProfile {
	profiles := make([]DeviceProfile, 0, len(registry.Position))
	for _, code := range registry.Position {
		if profile, ok := registry.Lookup.Get(code); ok {
			profiles = append(profiles, profile)
		}
	}
	return profiles
}

func (registry Registry) ActiveCodes() []string {
	codes := make([]string, 0)
	for _, profile := range registry.Profiles() {
		if profile.Active {
			codes = append(codes, profile.Code)
		}
	}
	return codes
}

func (registry Registry) Supports(code string, value float64, unit string) bool {
	return registry.Active && registry.Lookup.InRange(code, value) && CheckCompatibility(code, unit).IsValid()
}

func (registry Registry) Describe(code string) string {
	profile, ok := registry.Lookup.Get(code)
	if !ok {
		return "unknown device profile"
	}
	return profile.Name + " (" + profile.Unit + ")"
}

func (registry Registry) Range(code string) (float64, float64, bool) {
	profile, ok := registry.Lookup.Get(code)
	if !ok {
		return 0, 0, false
	}
	return profile.RangeMin, profile.RangeMax, true
}

func (registry Registry) DefaultTolerance(code string, value float64) (float64, bool) {
	profile, ok := registry.Lookup.Get(code)
	if !ok {
		return 0, false
	}
	return profile.ToleranceFor(value), true
}

func (registry Registry) Validate() bool {
	if !registry.Active || len(registry.Position) == 0 {
		return false
	}
	for _, code := range registry.Position {
		profile, ok := registry.Lookup.Get(code)
		if !ok || profile.Code == "" || profile.Unit == "" || profile.RangeMin > profile.RangeMax {
			return false
		}
	}
	return true
}
