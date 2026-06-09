package apihttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysis"
	"tuvi/internal/board"
)

type fakeAnalyzer struct {
	calls    atomic.Uint64
	wait     <-chan struct{}
	events   []analysis.Event
	mu       sync.Mutex
	requests []analysis.Request
}

func (a *fakeAnalyzer) Analyze(ctx context.Context, req analysis.Request) (<-chan analysis.Event, error) {
	a.calls.Add(1)
	a.mu.Lock()
	a.requests = append(a.requests, req)
	a.mu.Unlock()
	out := make(chan analysis.Event)
	go func() {
		defer close(out)
		if a.wait != nil {
			select {
			case <-a.wait:
			case <-ctx.Done():
				out <- analysis.Event{Type: analysis.EventError, Text: ctx.Err().Error()}
				return
			}
		}
		for _, event := range a.events {
			out <- event
		}
	}()
	return out, nil
}

func postChart(t *testing.T, baseURL string, body []byte) (ChartResponse, int) {
	t.Helper()
	return postChartWithUser(t, baseURL, "", body)
}

func postChartWithUser(t *testing.T, baseURL, userID string, body []byte) (ChartResponse, int) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/charts", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if userID != "" {
		req.Header.Set(internalUserIDHeader, userID)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	var created ChartResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&created))
	return created, res.StatusCode
}

func containsCycleLabel(dto board.DTO, label string) bool {
	for _, cell := range dto.Cells {
		for _, cycle := range cell.Cycles {
			if cycle.Label == label {
				return true
			}
		}
	}
	return false
}

func graphHasNodeLabel(graph board.GraphDTO, label string) bool {
	for _, node := range graph.Nodes {
		if node.Label == label {
			return true
		}
	}
	return false
}

func findPatternNode(t *testing.T, graph board.GraphDTO) board.GraphNodeDTO {
	t.Helper()
	for _, node := range graph.Nodes {
		if node.Kind == "pattern" {
			return node
		}
	}
	t.Fatal("pattern node not found")
	return board.GraphNodeDTO{}
}

func graphHasEdgeLabel(graph board.GraphDTO, label string) bool {
	for _, edge := range graph.Edges {
		if strings.Contains(edge.Label, label) {
			return true
		}
	}
	return false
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
