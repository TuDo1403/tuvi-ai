package apihttp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/board"
	"tuvi/internal/core/convention"
	"tuvi/internal/store"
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

func TestOptionsAllowsFrontendNoCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	req, err := http.NewRequest(http.MethodOptions, ts.URL+"/v1/charts", nil)
	require.NoError(t, err)
	req.Header.Set("Origin", "http://localhost:3939")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "content-type,cache-control,pragma")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	require.Equal(t, http.StatusNoContent, res.StatusCode)
	allowed := strings.ToLower(res.Header.Get("Access-Control-Allow-Headers"))
	require.Contains(t, allowed, "content-type")
	require.Contains(t, allowed, "cache-control")
	require.Contains(t, allowed, "pragma")
}

func TestHandlerRequiresInternalTokenWhenConfigured(t *testing.T) {
	t.Setenv("TUVI_INTERNAL_API_TOKEN", "secret-token")
	srv := NewServer(convention.CohocVNReference())

	unauthorized := httptest.NewRecorder()
	srv.Handler().ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/v1/charts", nil))
	require.Equal(t, http.StatusUnauthorized, unauthorized.Code)

	health := httptest.NewRecorder()
	srv.Handler().ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.Equal(t, http.StatusOK, health.Code)

	authorized := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/charts", nil)
	req.Header.Set(internalAPITokenHeader, "secret-token")
	srv.Handler().ServeHTTP(authorized, req)
	require.Equal(t, http.StatusOK, authorized.Code)
}

func TestCreateChartPersistsInputsAndDedupes(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	cache := store.NewNatalCache(2)
	srv := NewServerWithStore(convention.CohocVNReference(), repo, cache)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	created, status := postChart(t, ts.URL, body)
	require.Equal(t, http.StatusCreated, status)
	duplicate, status := postChart(t, ts.URL, body)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, created.ID, duplicate.ID)

	record, ok, err := repo.GetChart(context.Background(), created.ID, "")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, created.ID, record.BuildHash)
	require.Equal(t, 1990, record.Subject.Year)
	require.Equal(t, uint8(6), record.Subject.LunarMonth)
	require.Equal(t, "cohoc_vn_reference", string(record.Convention))

	cached, ok := cache.Get(created.ID)
	require.True(t, ok)
	require.Equal(t, record.Subject, cached.Subject)
}

func TestGetAndListRecomputeFromStoredInputsAfterServerRestart(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	first := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	firstTS := httptest.NewServer(first.Handler())
	body := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	created, status := postChart(t, firstTS.URL, body)
	require.Equal(t, http.StatusCreated, status)
	firstTS.Close()

	second := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	secondTS := httptest.NewServer(second.Handler())
	t.Cleanup(secondTS.Close)

	get, err := http.Get(secondTS.URL + "/v1/charts/" + created.ID)
	require.NoError(t, err)
	defer get.Body.Close()
	require.Equal(t, http.StatusOK, get.StatusCode)
	var fetched ChartResponse
	require.NoError(t, json.NewDecoder(get.Body).Decode(&fetched))
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, created.Board.Center.BuildHash, fetched.Board.Center.BuildHash)

	list, err := http.Get(secondTS.URL + "/v1/charts")
	require.NoError(t, err)
	defer list.Body.Close()
	require.Equal(t, http.StatusOK, list.StatusCode)
	var listed ListChartsResponse
	require.NoError(t, json.NewDecoder(list.Body).Decode(&listed))
	require.Len(t, listed.Charts, 1)
	require.Empty(t, listed.NextCursor)
	require.Equal(t, created.ID, listed.Charts[0].ID)
	require.Equal(t, "Canh", listed.Charts[0].Center.YearStem)
}

func TestChartRoutesScopeRecordsByUser(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	srv := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	userAChart, status := postChartWithUser(t, ts.URL, "user-a", []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)
	userBChart, status := postChartWithUser(t, ts.URL, "user-b", []byte(`{"calendar":"solar","day":22,"month":5,"year":1985,"hour":3,"minute":0,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	listReq, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/charts", nil)
	require.NoError(t, err)
	listReq.Header.Set(internalUserIDHeader, "user-a")
	listRes, err := http.DefaultClient.Do(listReq)
	require.NoError(t, err)
	defer listRes.Body.Close()
	require.Equal(t, http.StatusOK, listRes.StatusCode)
	var listed ListChartsResponse
	require.NoError(t, json.NewDecoder(listRes.Body).Decode(&listed))
	require.Len(t, listed.Charts, 1)
	require.Equal(t, userAChart.ID, listed.Charts[0].ID)

	getReq, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/charts/"+userAChart.ID, nil)
	require.NoError(t, err)
	getReq.Header.Set(internalUserIDHeader, "user-b")
	getRes, err := http.DefaultClient.Do(getReq)
	require.NoError(t, err)
	defer getRes.Body.Close()
	require.Equal(t, http.StatusNotFound, getRes.StatusCode)
	require.NotEqual(t, userAChart.ID, userBChart.ID)
}

func TestListChartsPaginatesWithCursor(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	srv := NewServerWithStore(convention.CohocVNReference(), repo, store.NewNatalCache(2))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	first, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)
	second, status := postChart(t, ts.URL, []byte(`{"calendar":"solar","day":22,"month":5,"year":1985,"hour":3,"minute":0,"male":false}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts?limit=1")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var firstPage ListChartsResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&firstPage))
	require.Len(t, firstPage.Charts, 1)
	require.Equal(t, first.ID, firstPage.Charts[0].ID)
	require.NotEmpty(t, firstPage.NextCursor)

	res, err = http.Get(ts.URL + "/v1/charts?limit=1&cursor=" + firstPage.NextCursor)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var secondPage ListChartsResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&secondPage))
	require.Len(t, secondPage.Charts, 1)
	require.Equal(t, second.ID, secondPage.Charts[0].ID)
	require.Empty(t, secondPage.NextCursor)
}

func TestProjectedViewRouteReturnsBoardWithCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	first, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026&month=4")
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	require.NotEmpty(t, first.Header.Get("ETag"))
	require.Contains(t, first.Header.Get("Cache-Control"), "max-age")
	var projected ChartResponse
	require.NoError(t, json.NewDecoder(first.Body).Decode(&projected))
	require.Equal(t, created.ID, projected.ID)
	require.True(t, containsCycleLabel(projected.Board, "Lưu niên"))
	require.True(t, containsCycleLabel(projected.Board, "Nguyệt hạn"))

	second, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/view?year=2026&month=4")
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	require.Equal(t, first.Header.Get("ETag"), second.Header.Get("ETag"))
}

func TestPalaceRouteReturnsRoleFocusedCell(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/palace/self?year=2026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotEmpty(t, res.Header.Get("ETag"))
	var payload struct {
		ID     string        `json:"id"`
		Palace board.CellDTO `json:"palace"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.Equal(t, "Mệnh", payload.Palace.Role)
	require.NotEmpty(t, payload.Palace.Stars)

	bad, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/palace/not-a-role")
	require.NoError(t, err)
	defer bad.Body.Close()
	require.Equal(t, http.StatusBadRequest, bad.StatusCode)
}

func TestGraphRouteReturnsLocalizedGraphWithCacheHeaders(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/graph?year=2026&month=4")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotEmpty(t, res.Header.Get("ETag"))
	var payload struct {
		ID    string         `json:"id"`
		Graph board.GraphDTO `json:"graph"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.NotEmpty(t, payload.Graph.Nodes)
	require.NotEmpty(t, payload.Graph.Edges)
	require.True(t, graphHasNodeLabel(payload.Graph, "Lá số"))
	require.True(t, graphHasEdgeLabel(payload.Graph, "xung chiếu"))
}

func TestGraphRouteReturnsPatternContract(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	graphURL := ts.URL + "/v1/charts/" + created.ID + "/graph?year=2026&month=4"
	first, err := http.Get(graphURL)
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	firstETag := first.Header.Get("ETag")
	require.NotEmpty(t, firstETag)
	firstBody, err := io.ReadAll(first.Body)
	require.NoError(t, err)
	var payload GraphResponse
	require.NoError(t, json.Unmarshal(firstBody, &payload))
	require.Equal(t, created.ID, payload.ID)

	patternNode := findPatternNode(t, payload.Graph)
	require.NotEmpty(t, patternNode.PatternID)
	require.NotEmpty(t, patternNode.PatternMatchID)
	require.NotEqual(t, patternNode.PatternID, patternNode.PatternMatchID)
	require.Equal(t, patternNode.PatternMatchID, patternNode.ID)
	require.NotEmpty(t, patternNode.Pattern)
	require.NotEmpty(t, patternNode.PatternRelation)
	require.NotEmpty(t, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternNarrative)
	require.Contains(t, patternNode.PatternNarrative, patternNode.Pattern)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternRelation)
	require.Contains(t, patternNode.PatternNarrative, patternNode.PatternFocus)
	require.NotEmpty(t, patternNode.PatternExplanation)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Text)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Kind)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches)
	require.NotEmpty(t, patternNode.PatternExplanation[0].Branches[0].Name)
	require.Contains(t, patternNode.PatternExplanation[0].Text, patternNode.PatternExplanation[0].Branches[0].Name)

	second, err := http.Get(graphURL)
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	require.Equal(t, firstETag, second.Header.Get("ETag"))
	secondBody, err := io.ReadAll(second.Body)
	require.NoError(t, err)
	require.Equal(t, firstBody, secondBody)
	var repeated GraphResponse
	require.NoError(t, json.Unmarshal(secondBody, &repeated))
	repeatedPatternNode := findPatternNode(t, repeated.Graph)
	require.Equal(t, patternNode.PatternMatchID, repeatedPatternNode.PatternMatchID)
	require.Equal(t, patternNode.PatternNarrative, repeatedPatternNode.PatternNarrative)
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
