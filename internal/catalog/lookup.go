package catalog

import "strings"

type Lookup struct {
	items map[string]DeviceProfile
}

func NewLookup() Lookup {
	items := make(map[string]DeviceProfile)
	for _, profile := range Profiles() {
		items[profile.Code] = profile
	}
	return Lookup{items: items}
}

func (lookup Lookup) Get(code string) (DeviceProfile, bool) {
	profile, ok := lookup.items[strings.TrimSpace(code)]
	return profile, ok
}

func (lookup Lookup) Count() int {
	return len(lookup.items)
}

func (lookup Lookup) Families() []string {
	families := make([]string, 0)
	seen := make(map[string]bool)
	for _, profile := range lookup.items {
		if !seen[profile.Family] {
			seen[profile.Family] = true
			families = append(families, profile.Family)
		}
	}
	return families
}

func (lookup Lookup) InRange(code string, value float64) bool {
	profile, ok := lookup.Get(code)
	return ok && profile.Contains(value)
}

func (lookup Lookup) DefaultTolerance(code string, value float64) float64 {
	profile, ok := lookup.Get(code)
	if !ok {
		return 0
	}
	return profile.ToleranceFor(value)
}
