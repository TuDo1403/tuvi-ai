package chart

import (
	"context"
	"encoding/json"
	"fmt"
)

// service.go - Clean service layer for chart operations
// Coordinates between client, calculator, and analysis components

// Service provides high-level chart operations
type Service struct {
	client     *APIClient
	calculator *ChartCalculator
}

// NewService creates a new chart service instance
func NewService() *Service {
	return &Service{
		client:     NewAPIClient(),
		calculator: NewChartCalculator(),
	}
}

// GenerateChart creates a complete TuVi chart from user information
func (s *Service) GenerateChart(ctx context.Context, userInfo UserInfo) (*Chart, error) {
	// Convert UserInfo to ChartRequest format
	req := ChartRequest{
		Name:          "Chart Analysis",
		Solar:         userInfo.Solar,
		Male:          userInfo.Male,
		EarthlyBranch: userInfo.EarthlyBranch,
		Day:           userInfo.Day,
		Month:         userInfo.Month,
		Year:          userInfo.Year,
		Hour:          userInfo.Hour,
		Minute:        userInfo.Minute,
		TargetYear:    userInfo.TargetYear,
	}

	// Fetch raw chart data from API
	rawData, err := s.client.FetchChart(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chart data: %w", err)
	}

	// Process the raw data into a structured chart
	chart := s.calculator.transformRawData(rawData)
	chart.UserInfo = userInfo

	return chart, nil
}

// AnalyzeChart performs comprehensive analysis of a chart
func (s *Service) AnalyzeChart(chart *Chart) (*ChartDetails, error) {
	if chart == nil {
		return nil, fmt.Errorf("chart cannot be nil")
	}

	// Use calculator to generate detailed analysis
	details, err := s.calculator.CalculateChartDetails(chart,
		chart.UserInfo.Day,
		chart.UserInfo.Month,
		chart.UserInfo.TargetYear)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate chart details: %w", err)
	}

	return &details, nil
}

// FindStarCombinations identifies significant star patterns in the chart
func (s *Service) FindStarCombinations(chart *Chart) []StarCombination {
	if chart == nil || len(chart.Palaces) == 0 {
		return nil
	}

	var allCombinations []StarCombination

	// Analyze each palace for star combinations
	for _, palace := range chart.Palaces {
		mainStars := palace.GetMainStars()
		goodStars := palace.GetGoodStars()
		badStars := palace.GetBadStars()

		// Find combinations using the consolidated logic
		combinations := FindCombinations([]any{chart.Info.SelfElement}, mainStars, badStars, goodStars)
		allCombinations = append(allCombinations, combinations...)
	}

	return allCombinations
}

// GetDestinyPalace returns the main destiny palace
func (s *Service) GetDestinyPalace(chart *Chart) *Palace {
	if chart == nil || len(chart.Palaces) == 0 {
		return nil
	}

	// Find the palace marked as Than (body palace)
	for i := range chart.Palaces {
		if chart.Palaces[i].IsBodyPalace() {
			return &chart.Palaces[i]
		}
	}

	// Fallback to first palace
	return &chart.Palaces[0]
}

// GetPalaceByName finds a palace by its Vietnamese name
func (s *Service) GetPalaceByName(chart *Chart, name string) *Palace {
	if chart == nil {
		return nil
	}

	for i := range chart.Palaces {
		if chart.Palaces[i].GetName() == name {
			return &chart.Palaces[i]
		}
	}
	return nil
}

// Legacy compatibility function for existing handlers
func GetChart(info UserInfo) (string, error) {
	service := NewService()
	chart, err := service.GenerateChart(context.Background(), info)
	if err != nil {
		return "", err
	}

	// Convert to JSON for backward compatibility
	data, err := json.Marshal(chart)
	if err != nil {
		return "", fmt.Errorf("failed to marshal chart: %w", err)
	}

	return string(data), nil
}
