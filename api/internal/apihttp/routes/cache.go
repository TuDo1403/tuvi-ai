package routes

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func (s *Server) writeCacheableJSON(w http.ResponseWriter, r *http.Request, key string, v any) {
	etag := etagFor(key)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=300")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func cacheKey(kind string, record store.ChartRecord, t project.TimeCoord, extra string) string {
	return strings.Join([]string{
		kind,
		record.BuildHash,
		string(record.Convention),
		strconv.Itoa(t.Year),
		strconv.Itoa(int(t.Month)),
		strconv.Itoa(int(t.Day)),
		strconv.Itoa(int(t.Hour)),
		extra,
	}, "|")
}

func analysisSignature(record store.ChartRecord, scope, entity string, t project.TimeCoord, model string, question string) string {
	extra := map[string]string{}
	if strings.TrimSpace(question) != "" {
		questionHash := sha256.Sum256([]byte(strings.TrimSpace(question)))
		extra["question"] = hex.EncodeToString(questionHash[:8])
	}
	if len(extra) == 0 {
		extra = nil
	}
	return store.AnalysisSignature(store.AnalysisSignatureInput{
		ChartID:       record.ID,
		EntityAddr:    entity,
		Scope:         scope,
		Time:          t,
		Locale:        "vi",
		ConventionRev: string(record.Convention),
		EngineVersion: "m4",
		PromptVersion: analysis.SystemPromptVersion,
		Model:         model,
		GraphHash:     record.BuildHash,
		Extra:         extra,
	})
}

func etagFor(key string) string {
	sum := sha256.Sum256([]byte(key))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}
