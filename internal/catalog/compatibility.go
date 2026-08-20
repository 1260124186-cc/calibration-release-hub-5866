package catalog

type Compatibility struct {
	ProfileCode string
	Unit        string
	Compatible  bool
	Reason      string
}

func CheckCompatibility(code string, unit string) Compatibility {
	profile, ok := Find(code)
	if !ok {
		return Compatibility{ProfileCode: code, Unit: unit, Reason: "unknown profile"}
	}
	if profile.Unit != unit {
		return Compatibility{ProfileCode: code, Unit: unit, Reason: "unit mismatch"}
	}
	return Compatibility{ProfileCode: code, Unit: unit, Compatible: true, Reason: "compatible"}
}

func (compatibility Compatibility) IsValid() bool {
	return compatibility.Compatible && compatibility.ProfileCode != "" && compatibility.Unit != ""
}

func (compatibility Compatibility) Message() string {
	if compatibility.IsValid() {
		return "measurement accepted"
	}
	return compatibility.Reason
}

func CompatibleUnits(code string) []string {
	profile, ok := Find(code)
	if !ok {
		return nil
	}
	return []string{profile.Unit}
}

func Supports(code string, value float64, unit string) bool {
	return CheckCompatibility(code, unit).Compatible && FindValue(code, value)
}

func FindValue(code string, value float64) bool {
	profile, ok := Find(code)
	return ok && profile.Contains(value)
}
