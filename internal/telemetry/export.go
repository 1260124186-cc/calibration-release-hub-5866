package telemetry

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

type Export struct {
	Metrics map[string]int64 `json:"metrics"`
	Labels  Labels           `json:"labels"`
	Events  []Event          `json:"events"`
}

func BuildExport(metrics *Metrics, labels Labels, log *EventLog) Export {
	return Export{Metrics: metrics.Snapshot(), Labels: labels.Clone(), Events: log.All()}
}

func EncodeJSON(export Export) ([]byte, error) {
	return json.Marshal(export)
}

func MetricNames(metrics Export) []string {
	names := make([]string, 0, len(metrics.Metrics))
	for name := range metrics.Metrics {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func ContainsEvent(export Export, name string) bool {
	for _, event := range export.Events {
		if event.Name == name {
			return true
		}
	}
	return false
}

func SummaryLine(export Export) string {
	parts := make([]string, 0, len(export.Metrics))
	for _, name := range MetricNames(export) {
		parts = append(parts, name+":"+formatInt(export.Metrics[name]))
	}
	return strings.Join(parts, " ")
}

func formatInt(value int64) string {
	return strconv.FormatInt(value, 10)
}
