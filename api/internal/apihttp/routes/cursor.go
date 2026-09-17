package routes

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"tuvi/internal/store"
)

type chartListCursorPayload struct {
	CreatedAt     string `json:"created_at"`
	RepositoryKey string `json:"repository_key"`
}

func chartListCursorFromRequest(r *http.Request) (store.ChartListCursor, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("cursor"))
	if raw == "" {
		return store.ChartListCursor{}, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return store.ChartListCursor{}, fmt.Errorf("cursor is not valid base64url")
	}
	var payload chartListCursorPayload
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return store.ChartListCursor{}, fmt.Errorf("cursor payload is not valid JSON")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(payload.CreatedAt))
	if err != nil {
		return store.ChartListCursor{}, fmt.Errorf("cursor created_at is invalid")
	}
	repositoryKey := strings.TrimSpace(payload.RepositoryKey)
	if repositoryKey == "" {
		return store.ChartListCursor{}, fmt.Errorf("cursor repository_key is required")
	}
	return store.ChartListCursor{CreatedAt: createdAt, RepositoryKey: repositoryKey}, nil
}

func encodeChartListCursor(cursor store.ChartListCursor) string {
	payload, err := json.Marshal(chartListCursorPayload{
		CreatedAt:     cursor.CreatedAt.UTC().Format(time.RFC3339Nano),
		RepositoryKey: cursor.RepositoryKey,
	})
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(payload)
}
