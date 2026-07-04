package metrics

import (
	"math"
	"sort"
)

func Average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	var sum float64
	for _, value := range values {
		sum += value
	}

	return round(sum/float64(len(values)), 2)
}

func Percentile(values []float64, percentile float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)

	if percentile <= 0 {
		return round(sorted[0], 2)
	}
	if percentile >= 100 {
		return round(sorted[len(sorted)-1], 2)
	}

	rank := (percentile / 100) * float64(len(sorted)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))
	if lower == upper {
		return round(sorted[lower], 2)
	}

	weight := rank - float64(lower)
	value := sorted[lower]*(1-weight) + sorted[upper]*weight
	return round(value, 2)
}

func round(value float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(value*ratio) / ratio
}
