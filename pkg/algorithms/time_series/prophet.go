package timeseries

import (
	"math"
)

// Prophet implements Facebook Prophet time series forecasting
type Prophet struct {
	Growth      string  // "linear" or "logistic"
	Seasonality struct {
		Yearly  bool
		Weekly  bool
		Daily   bool
		Periods map[string]int
	}
	Changepoints     []int
	ChangepointPrior float64
	SeasonalityPrior float64
	HolidaysPrior    float64
}

// ProphetResult represents forecasting result
type ProphetResult struct {
	Forecast      []float64
	LowerBound    []float64
	UpperBound    []float64
	Trend         []float64
	Seasonal      []float64
	Holiday       []float64
	Residual      []float64
	RMSE          float64
	MAPE          float64
}

// NewProphet creates a new Prophet model
func NewProphet() *Prophet {
	return &Prophet{
		Growth: "linear",
		Seasonality: struct {
			Yearly  bool
			Weekly  bool
			Daily   bool
			Periods map[string]int
		}{
			Yearly:  true,
			Weekly:  true,
			Daily:   false,
			Periods: map[string]int{"yearly": 365, "weekly": 7},
		},
		ChangepointPrior:    0.05,
		SeasonalityPrior:    10.0,
		HolidaysPrior:       10.0,
	}
}

// Fit trains the Prophet model
func (p *Prophet) Fit(y []float64, periods int) *ProphetResult {
	if len(y) == 0 {
		return &ProphetResult{}
	}

	n := len(y)
	forecast := make([]float64, periods)

	// Decompose time series
	trend := p.extractTrend(y)
	seasonal := p.extractSeasonal(y, trend)
	holiday := make([]float64, n)
	residual := make([]float64, n)

	// Calculate residual
	for i := 0; i < n; i++ {
		residual[i] = y[i] - trend[i] - seasonal[i] - holiday[i]
	}

	// Forecast
	for i := 0; i < periods; i++ {
		// Extend trend
		trendVal := p.forecastTrend(trend, i)
		
		// Extend seasonal
		seasonalVal := p.forecastSeasonal(seasonal, n, i)
		
		// Forecast value
		forecast[i] = trendVal + seasonalVal
	}

	// Calculate confidence intervals
	lowerBound, upperBound := p.calculateConfidenceIntervals(forecast, residual)

	// Calculate metrics
	rmse := p.calculateRMSE(y, trend, seasonal, holiday)
	mape := p.calculateMAPE(y, trend, seasonal, holiday)

	return &ProphetResult{
		Forecast:   forecast,
		LowerBound: lowerBound,
		UpperBound: upperBound,
		Trend:      trend,
		Seasonal:   seasonal,
		Holiday:    holiday,
		Residual:   residual,
		RMSE:       rmse,
		MAPE:       mape,
	}
}

// extractTrend extracts trend component
func (p *Prophet) extractTrend(y []float64) []float64 {
	n := len(y)
	trend := make([]float64, n)

	// Simple moving average for trend
	window := int(math.Min(7, float64(n/4)))
	if window < 1 {
		window = 1
	}

	for i := 0; i < n; i++ {
		start := int(math.Max(0, float64(i-window/2)))
		end := int(math.Min(float64(n), float64(i+window/2+1)))
		
		sum := 0.0
		count := 0
		for j := start; j < end; j++ {
			sum += y[j]
			count++
		}
		if count > 0 {
			trend[i] = sum / float64(count)
		} else {
			trend[i] = y[i]
		}
	}

	return trend
}

// extractSeasonal extracts seasonal component
func (p *Prophet) extractSeasonal(y, trend []float64) []float64 {
	n := len(y)
	seasonal := make([]float64, n)

	// Detrend
	detrended := make([]float64, n)
	for i := 0; i < n; i++ {
		detrended[i] = y[i] - trend[i]
	}

	// Extract weekly seasonality
	if p.Seasonality.Weekly {
		weeklyPattern := make([]float64, 7)
		weeklyCount := make([]int, 7)

		for i := 0; i < n; i++ {
			dayOfWeek := i % 7
			weeklyPattern[dayOfWeek] += detrended[i]
			weeklyCount[dayOfWeek]++
		}

		// Average
		avg := 0.0
		for i := 0; i < 7; i++ {
			if weeklyCount[i] > 0 {
				weeklyPattern[i] /= float64(weeklyCount[i])
				avg += weeklyPattern[i]
			}
		}
		avg /= 7.0

		// Center
		for i := 0; i < 7; i++ {
			weeklyPattern[i] -= avg
		}

		// Apply to seasonal
		for i := 0; i < n; i++ {
			seasonal[i] = weeklyPattern[i%7]
		}
	}

	return seasonal
}

// forecastTrend forecasts trend component
func (p *Prophet) forecastTrend(trend []float64, periodsAhead int) float64 {
	if len(trend) < 2 {
		return trend[0]
	}

	// Linear extrapolation
	recent := trend[len(trend)-10:]
	if len(recent) < 2 {
		recent = trend
	}

	// Calculate slope
	slope := 0.0
	for i := 1; i < len(recent); i++ {
		slope += (recent[i] - recent[i-1])
	}
	slope /= float64(len(recent) - 1)

	lastValue := trend[len(trend)-1]
	return lastValue + slope*float64(periodsAhead+1)
}

// forecastSeasonal forecasts seasonal component
func (p *Prophet) forecastSeasonal(seasonal []float64, n, periodsAhead int) float64 {
	if len(seasonal) == 0 {
		return 0.0
	}

	// Use periodic pattern
	if p.Seasonality.Weekly && len(seasonal) >= 7 {
		idx := (n + periodsAhead) % 7
		return seasonal[idx]
	}

	// Default to last value
	return seasonal[len(seasonal)-1]
}

// calculateConfidenceIntervals calculates prediction intervals
func (p *Prophet) calculateConfidenceIntervals(forecast []float64, residual []float64) ([]float64, []float64) {
	// Calculate residual standard deviation
	residualStd := 0.0
	if len(residual) > 0 {
		mean := 0.0
		for _, r := range residual {
			mean += r
		}
		mean /= float64(len(residual))

		sumSq := 0.0
		for _, r := range residual {
			diff := r - mean
			sumSq += diff * diff
		}
		residualStd = math.Sqrt(sumSq / float64(len(residual)))
	}

	// Calculate bounds (95% confidence)
	zScore := 1.96
	lowerBound := make([]float64, len(forecast))
	upperBound := make([]float64, len(forecast))

	for i := 0; i < len(forecast); i++ {
		margin := zScore * residualStd * math.Sqrt(float64(i+1))
		lowerBound[i] = forecast[i] - margin
		upperBound[i] = forecast[i] + margin
	}

	return lowerBound, upperBound
}

// calculateRMSE calculates Root Mean Squared Error
func (p *Prophet) calculateRMSE(y, trend, seasonal, holiday []float64) float64 {
	sumSq := 0.0
	for i := 0; i < len(y); i++ {
		pred := trend[i] + seasonal[i] + holiday[i]
		diff := y[i] - pred
		sumSq += diff * diff
	}
	return math.Sqrt(sumSq / float64(len(y)))
}

// calculateMAPE calculates Mean Absolute Percentage Error
func (p *Prophet) calculateMAPE(y, trend, seasonal, holiday []float64) float64 {
	sum := 0.0
	count := 0
	for i := 0; i < len(y); i++ {
		if y[i] != 0 {
			pred := trend[i] + seasonal[i] + holiday[i]
			sum += math.Abs((y[i] - pred) / y[i])
			count++
		}
	}
	if count > 0 {
		return (sum / float64(count)) * 100.0
	}
	return 0.0
}


