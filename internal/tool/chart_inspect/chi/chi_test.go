package chi_test

import (
	"testing"
	"tuvi/internal/tool/chart_inspect/chi"
)

func TestGetChiFromHourAndMinute(t *testing.T) {
	hour, minute := 7, 30
	expectedIndex := 8
	expectedChi := chi.Thin

	index, chi := chi.GetChiFromHourAndMinute(hour, minute)

	if index != expectedIndex {
		t.Errorf("Expected index %d, got %d", expectedIndex, index)
	}

	if chi != expectedChi {
		t.Errorf("Expected Chi %s, got %s", expectedChi, chi)
	}
}
