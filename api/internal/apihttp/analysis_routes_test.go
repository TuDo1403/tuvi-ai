package apihttp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysis"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func TestAnalysisConversationMessageEndpoints(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	chartBody := []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`)
	chartRes, err := http.Post(ts.URL+"/v1/charts", "application/json", bytes.NewReader(chartBody))
	require.NoError(t, err)
	defer chartRes.Body.Close()
	require.Equal(t, http.StatusCreated, chartRes.StatusCode)
	var chart ChartResponse
	require.NoError(t, json.NewDecoder(chartRes.Body).Decode(&chart))

	conversationBody := []byte(`{"title":"Thread Mệnh","entity_addr":"palace:self","target":"palace"}`)
	conversationRes, err := http.Post(ts.URL+"/v1/charts/"+chart.ID+"/analysis-conversations", "application/json", bytes.NewReader(conversationBody))
	require.NoError(t, err)
	defer conversationRes.Body.Close()
	require.Equal(t, http.StatusCreated, conversationRes.StatusCode)
	var conversationPayload analysisConversationResponse
	require.NoError(t, json.NewDecoder(conversationRes.Body).Decode(&conversationPayload))
	require.NotEmpty(t, conversationPayload.Conversation.ID)
	require.Equal(t, "palace:self", conversationPayload.Conversation.EntityAddr)

	userBody := []byte(`{"role":"user","markdown":"Nói kỹ hơn","status":"final"}`)
	userRes, err := http.Post(ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages", "application/json", bytes.NewReader(userBody))
	require.NoError(t, err)
	defer userRes.Body.Close()
	require.Equal(t, http.StatusCreated, userRes.StatusCode)

	assistantBody := []byte(`{"role":"assistant","title":"Nói kỹ hơn","status":"pending"}`)
	assistantRes, err := http.Post(ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages", "application/json", bytes.NewReader(assistantBody))
	require.NoError(t, err)
	defer assistantRes.Body.Close()
	require.Equal(t, http.StatusCreated, assistantRes.StatusCode)
	var assistantPayload analysisMessageResponse
	require.NoError(t, json.NewDecoder(assistantRes.Body).Decode(&assistantPayload))
	require.Equal(t, int64(2), assistantPayload.Message.Seq)

	patchBody := []byte(`{"run_id":"run-a","markdown":"Đã trả lời","status":"final"}`)
	patchReq, err := http.NewRequest(http.MethodPatch, ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages/"+assistantPayload.Message.ID, bytes.NewReader(patchBody))
	require.NoError(t, err)
	patchReq.Header.Set("Content-Type", "application/json")
	patchRes, err := http.DefaultClient.Do(patchReq)
	require.NoError(t, err)
	defer patchRes.Body.Close()
	require.Equal(t, http.StatusOK, patchRes.StatusCode)

	messagesRes, err := http.Get(ts.URL + "/v1/analysis-conversations/" + conversationPayload.Conversation.ID + "/messages")
	require.NoError(t, err)
	defer messagesRes.Body.Close()
	require.Equal(t, http.StatusOK, messagesRes.StatusCode)
	var messagesPayload analysisMessagesResponse
	require.NoError(t, json.NewDecoder(messagesRes.Body).Decode(&messagesPayload))
	require.Len(t, messagesPayload.Messages, 2)
	require.Equal(t, "user", messagesPayload.Messages[0].Role)
	require.Equal(t, "assistant", messagesPayload.Messages[1].Role)
	require.Equal(t, "Đã trả lời", messagesPayload.Messages[1].Markdown)
}

func TestAnalysisConversationsAreScopedByUser(t *testing.T) {
	srv := NewServer(convention.CohocVNReference())
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	chart, status := postChartWithUser(t, ts.URL, "user-a", []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	conversationReq, err := http.NewRequest(
		http.MethodPost,
		ts.URL+"/v1/charts/"+chart.ID+"/analysis-conversations",
		bytes.NewReader([]byte(`{"title":"Thread riêng","entity_addr":"chart","target":"chart"}`)),
	)
	require.NoError(t, err)
	conversationReq.Header.Set("Content-Type", "application/json")
	conversationReq.Header.Set(internalUserIDHeader, "user-a")
	conversationRes, err := http.DefaultClient.Do(conversationReq)
	require.NoError(t, err)
	defer conversationRes.Body.Close()
	require.Equal(t, http.StatusCreated, conversationRes.StatusCode)
	var conversationPayload analysisConversationResponse
	require.NoError(t, json.NewDecoder(conversationRes.Body).Decode(&conversationPayload))
	require.Equal(t, "user-a", conversationPayload.Conversation.UserID)

	userListReq, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/analysis-conversations?chart_id="+chart.ID, nil)
	require.NoError(t, err)
	userListReq.Header.Set(internalUserIDHeader, "user-a")
	userListRes, err := http.DefaultClient.Do(userListReq)
	require.NoError(t, err)
	defer userListRes.Body.Close()
	require.Equal(t, http.StatusOK, userListRes.StatusCode)
	var userList analysisConversationsResponse
	require.NoError(t, json.NewDecoder(userListRes.Body).Decode(&userList))
	require.Len(t, userList.Conversations, 1)

	otherListReq, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/analysis-conversations?chart_id="+chart.ID, nil)
	require.NoError(t, err)
	otherListReq.Header.Set(internalUserIDHeader, "user-b")
	otherListRes, err := http.DefaultClient.Do(otherListReq)
	require.NoError(t, err)
	defer otherListRes.Body.Close()
	require.Equal(t, http.StatusOK, otherListRes.StatusCode)
	var otherList analysisConversationsResponse
	require.NoError(t, json.NewDecoder(otherListRes.Body).Decode(&otherList))
	require.Empty(t, otherList.Conversations)

	otherMessagesReq, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/analysis-conversations/"+conversationPayload.Conversation.ID+"/messages", nil)
	require.NoError(t, err)
	otherMessagesReq.Header.Set(internalUserIDHeader, "user-b")
	otherMessagesRes, err := http.DefaultClient.Do(otherMessagesReq)
	require.NoError(t, err)
	defer otherMessagesRes.Body.Close()
	require.Equal(t, http.StatusNotFound, otherMessagesRes.StatusCode)
}

func TestAnalysisRouteReturnsPersistedSections(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	_, err := analysisRepo.UpsertAnalysis(context.Background(), store.AnalysisInput{
		Signature:  "sig-a",
		ChartID:    created.ID,
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026},
		Title:      "Cung Mệnh",
		Markdown:   "Persisted analysis.",
		Status:     store.AnalysisStatusFinal,
	})
	require.NoError(t, err)

	res, err := http.Get(ts.URL + "/v1/charts/" + created.ID + "/analysis?scope=palace&entity=palace:self&year=2026")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var payload AnalysisResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
	require.Equal(t, created.ID, payload.ID)
	require.Len(t, payload.Sections, 1)
	require.Equal(t, "Cung Mệnh", payload.Sections[0].Title)
	require.Equal(t, "Persisted analysis.", payload.Sections[0].Markdown)
}

func TestAnalyzeRouteStreamsPersistsAndReplaysCachedSection(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	fake := &fakeAnalyzer{events: []analysis.Event{
		{Type: analysis.EventThinking, Text: "checking graph"},
		{Type: analysis.EventDelta, Text: "drafting"},
		{Type: analysis.EventSection, Section: &store.AnalysisInput{
			Title:    "Cung Mệnh",
			Markdown: "Generated analysis.",
			Refs:     []store.AnalysisRef{{Kind: "palace", ID: "self"}},
			Status:   store.AnalysisStatusFinal,
		}},
	}}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=palace&entity=palace:self&year=2026"
	first, err := http.Get(url)
	require.NoError(t, err)
	defer first.Body.Close()
	require.Equal(t, http.StatusOK, first.StatusCode)
	require.Contains(t, first.Header.Get("Content-Type"), "text/event-stream")
	firstBody, err := io.ReadAll(first.Body)
	require.NoError(t, err)
	firstText := string(firstBody)
	require.Contains(t, firstText, "event: thinking")
	require.Contains(t, firstText, "event: section")
	require.Contains(t, firstText, "Generated analysis.")
	require.Equal(t, uint64(1), fake.calls.Load())

	sections, err := analysisRepo.GetAnalysis(context.Background(), store.AnalysisQuery{
		ChartID:    created.ID,
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026},
	})
	require.NoError(t, err)
	require.Len(t, sections, 1)
	require.Equal(t, "Generated analysis.", sections[0].Markdown)

	second, err := http.Get(url)
	require.NoError(t, err)
	defer second.Body.Close()
	require.Equal(t, http.StatusOK, second.StatusCode)
	secondBody, err := io.ReadAll(second.Body)
	require.NoError(t, err)
	require.Contains(t, string(secondBody), "event: section")
	require.Contains(t, string(secondBody), "Generated analysis.")
	require.Equal(t, uint64(1), fake.calls.Load(), "cached final section should not call analyzer again")
}

func TestAnalyzeRouteSingleFlightsIdenticalMisses(t *testing.T) {
	repo := store.NewMemoryChartRepository()
	analysisRepo := store.NewMemoryAnalysisRepository()
	release := make(chan struct{})
	fake := &fakeAnalyzer{
		wait: release,
		events: []analysis.Event{{Type: analysis.EventSection, Section: &store.AnalysisInput{
			Title:    "Cung Mệnh",
			Markdown: "Single flight analysis.",
			Status:   store.AnalysisStatusFinal,
		}}},
	}
	srv := NewServerWithAnalysis(convention.CohocVNReference(), repo, store.NewNatalCache(2), analysisRepo, fake)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	created, status := postChart(t, ts.URL, []byte(`{"calendar":"lunar","day":15,"month":6,"year":1990,"hour":12,"minute":0,"male":true}`))
	require.Equal(t, http.StatusCreated, status)

	url := ts.URL + "/v1/charts/" + created.ID + "/analyze?scope=palace&entity=palace:self&year=2026"
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := http.Get(url)
			require.NoError(t, err)
			defer res.Body.Close()
			_, err = io.ReadAll(res.Body)
			require.NoError(t, err)
			statuses <- res.StatusCode
		}()
	}
	for fake.calls.Load() == 0 {
	}
	close(release)
	wg.Wait()
	close(statuses)
	for status := range statuses {
		require.Equal(t, http.StatusOK, status)
	}
	require.Equal(t, uint64(1), fake.calls.Load())
}
