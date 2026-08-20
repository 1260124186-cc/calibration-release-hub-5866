package catalog

type DeviceProfile struct {
	Code       string
	Name       string
	Family     string
	Unit       string
	RangeMin   float64
	RangeMax   float64
	DefaultTol float64
	Active     bool
}

func Profiles() []DeviceProfile {
	return []DeviceProfile{
		{Code: "thermo-01", Name: "Thermal reference", Family: "temperature", Unit: "C", RangeMin: -80, RangeMax: 180, DefaultTol: 0.5, Active: true},
		{Code: "press-02", Name: "Pressure reference", Family: "pressure", Unit: "kPa", RangeMin: 0, RangeMax: 400, DefaultTol: 1, Active: true},
		{Code: "flow-03", Name: "Flow reference", Family: "flow", Unit: "L/min", RangeMin: 0, RangeMax: 100, DefaultTol: 0.8, Active: true},
		{Code: "mass-04", Name: "Mass reference", Family: "mass", Unit: "g", RangeMin: 0, RangeMax: 1000, DefaultTol: 0.2, Active: true},
	}
}

func Find(code string) (DeviceProfile, bool) {
	for _, profile := range Profiles() {
		if profile.Code == code {
			return profile, true
		}
	}
	return DeviceProfile{}, false
}

func ActiveProfiles() []DeviceProfile {
	active := make([]DeviceProfile, 0)
	for _, profile := range Profiles() {
		if profile.Active {
			active = append(active, profile)
		}
	}
	return active
}

func (profile DeviceProfile) Contains(value float64) bool {
	return value >= profile.RangeMin && value <= profile.RangeMax
}

func (profile DeviceProfile) ToleranceFor(value float64) float64 {
	if !profile.Contains(value) {
		return 0
	}
	return profile.DefaultTol
}
