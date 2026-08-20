package domain

import "math"

type MeasurementSet struct {
	Values      []float64
	Reference   float64
	Tolerance   float64
	Device      string
	Calibration string
}

func BuildMeasurementSet(calibration Calibration) MeasurementSet {
	values := make([]float64, 0, len(calibration.Evidence))
	for _, evidence := range calibration.Evidence {
		values = append(values, evidence.Value)
	}
	return MeasurementSet{Values: values, Reference: calibration.Reference, Tolerance: calibration.Tolerance, Device: calibration.Device, Calibration: calibration.ID}
}

func (set MeasurementSet) Mean() float64 {
	if len(set.Values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range set.Values {
		total += value
	}
	return total / float64(len(set.Values))
}

func (set MeasurementSet) Minimum() float64 {
	if len(set.Values) == 0 {
		return 0
	}
	minimum := set.Values[0]
	for _, value := range set.Values[1:] {
		if value < minimum {
			minimum = value
		}
	}
	return minimum
}

func (set MeasurementSet) Maximum() float64 {
	if len(set.Values) == 0 {
		return 0
	}
	maximum := set.Values[0]
	for _, value := range set.Values[1:] {
		if value > maximum {
			maximum = value
		}
	}
	return maximum
}

func (set MeasurementSet) Spread() float64 {
	return set.Maximum() - set.Minimum()
}

func (set MeasurementSet) MeanDeviation() float64 {
	return math.Abs(set.Mean() - set.Reference)
}

func (set MeasurementSet) IsWithinTolerance() bool {
	return set.MeanDeviation() <= set.Tolerance
}

func (set MeasurementSet) HasReadings() bool {
	return len(set.Values) > 0
}

func (set MeasurementSet) Count() int {
	return len(set.Values)
}
