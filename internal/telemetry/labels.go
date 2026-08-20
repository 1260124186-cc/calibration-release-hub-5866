package telemetry

import "strings"

type Labels map[string]string

func NewLabels() Labels {
	return Labels{"service": "calibration-release-hub", "domain": "laboratory"}
}

func (labels Labels) With(key string, value string) Labels {
	copy := labels.Clone()
	copy[key] = value
	return copy
}

func (labels Labels) Clone() Labels {
	copy := make(Labels, len(labels))
	for key, value := range labels {
		copy[key] = value
	}
	return copy
}

func (labels Labels) Get(key string) string {
	return labels[key]
}

func (labels Labels) Keys() []string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	return keys
}

func (labels Labels) Values() []string {
	values := make([]string, 0, len(labels))
	for _, value := range labels {
		values = append(values, value)
	}
	return values
}

func (labels Labels) IsEmpty() bool {
	return len(labels) == 0
}

func (labels Labels) String() string {
	parts := make([]string, 0, len(labels))
	for key, value := range labels {
		parts = append(parts, key+"="+value)
	}
	return strings.Join(parts, ",")
}
