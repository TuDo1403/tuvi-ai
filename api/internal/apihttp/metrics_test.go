package apihttp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/convention"
)

func TestMetricsRouteExposesCounters(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)
	_, _ = http.Get(ts.URL + "/v1/charts/" + created.ID)
	_, _ = http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026")

	res, err := http.Get(ts.URL + "/metrics")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, res.Header.Get("Content-Type"), "text/plain")
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	text := string(body)
	require.Contains(t, text, "tuvi_chart_create_total")
	require.Contains(t, text, "tuvi_chart_read_total")
	require.Contains(t, text, "tuvi_chart_view_total")
}
