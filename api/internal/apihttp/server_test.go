package apihttp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/board"
	"tuvi/internal/core/convention"
)

func TestCreateAndGetChart(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	res, err := http.Post(ts.URL+"/v1/charts", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	require.Equal(t, "*", res.Header.Get("Access-Control-Allow-Origin"))

	var created ChartResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&created))
	require.NotEmpty(t, created.ID)
	require.Equal(t, created.ID, created.Board.Center.BuildHash)
	require.Equal(t, "Canh", created.Board.Center.YearStem)
	require.Equal(t, "Ngọ", created.Board.Center.YearBranch)

	self := findRole(t, created.Board.Cells[:], "Mệnh")
	require.Equal(t, "Sửu", self.Branch)
	require.NotEmpty(t, self.Stars)

	get, err := http.Get(ts.URL + "/v1/charts/" + created.ID)
	require.NoError(t, err)
	defer get.Body.Close()
	require.Equal(t, http.StatusOK, get.StatusCode)

	var fetched ChartResponse
	require.NoError(t, json.NewDecoder(get.Body).Decode(&fetched))
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, created.Board.Center.BuildHash, fetched.Board.Center.BuildHash)
}

func TestCreateChartRejectsInvalidInput(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/charts", bytes.NewReader([]byte(`{"calendar":"lunar","day":31,"month":6,"year":1990,"hour":12,"male":true}`)))

	srv.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var got ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, "bad_request", got.Error.Code)
	require.Contains(t, got.Error.Message, "lunar day")
}

func TestCORSPreflight(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/v1/charts", nil)

	srv.Handler().ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	require.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "POST")
}

func findRole(t *testing.T, cells []board.CellDTO, role string) board.CellDTO {
	t.Helper()
	for _, cell := range cells {
		if cell.Role == role {
			return cell
		}
	}
	t.Fatalf("role %q not found", role)
	return board.CellDTO{}
}
