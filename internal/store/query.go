package store

import "calibration-release-hub/internal/domain"

type Query struct {
	DevicePrefix string
	State        domain.CalibrationState
	Limit        int
	IncludeOpen  bool
	IncludeDone  bool
}

func (repository *Repository) Filter(query Query) []domain.Calibration {
	items := make([]domain.Calibration, 0)
	for _, calibration := range repository.calibrations {
		if query.State != "" && calibration.State != query.State {
			continue
		}
		if query.Limit > 0 && len(items) >= query.Limit {
			break
		}
		items = append(items, calibration.Copy())
	}
	return items
}

func (query Query) Empty() bool {
	return query.DevicePrefix == "" && query.State == "" && query.Limit == 0
}
